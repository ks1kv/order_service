package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"order-service/internal/cache"
	"order-service/internal/database"
	"order-service/internal/handlers"
	natsClient "order-service/internal/nats"

	"github.com/gorilla/mux"
)

func main() {
	log.Println("=== Starting Order Service ===")

	// ============================================
	// 1. Инициализация кэша
	// ============================================
	cacheInstance := cache.NewCache()
	log.Println("✓ Cache initialized")

	// ============================================
	// 2. Подключение к PostgreSQL
	// ============================================
	dbConfig := database.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     5432,
		User:     getEnv("DB_USER", "orders_user"),
		Password: getEnv("DB_PASSWORD", "orders_pass"),
		DBName:   getEnv("DB_NAME", "orders_db"),
	}

	db, err := database.NewDatabase(dbConfig)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("✓ Connected to PostgreSQL")

	// ============================================
	// 3. Восстановление кэша из БД
	// ============================================
	log.Println("⏳ Restoring cache from database...")
	orders, err := db.GetAllOrders()
	if err != nil {
		log.Printf("⚠️  Warning: Failed to restore cache: %v", err)
	} else {
		cacheInstance.LoadFromMap(orders)
		log.Printf("✓ Cache restored: %d orders loaded", len(orders))
	}

	// ============================================
	// 4. Подключение к NATS Streaming
	// ============================================
	natsConfig := natsClient.Config{
		ClusterID: getEnv("NATS_CLUSTER_ID", "test-cluster"),
		ClientID:  getEnv("NATS_CLIENT_ID", "order-service"),
		URL:       getEnv("NATS_URL", "nats://localhost:4222"),
	}

	subscriber, err := natsClient.NewSubscriber(natsConfig, cacheInstance, db)
	if err != nil {
		log.Fatalf("❌ Failed to create NATS subscriber: %v", err)
	}
	defer subscriber.Close()
	log.Println("✓ Connected to NATS Streaming")

	// ============================================
	// 5. Подписка на канал orders
	// ============================================
	channel := getEnv("NATS_CHANNEL", "orders")
	_, err = subscriber.Subscribe(channel)
	if err != nil {
		log.Fatalf("❌ Failed to subscribe to channel: %v", err)
	}
	log.Printf("✓ Subscribed to channel: %s", channel)

	// ============================================
	// 6. Настройка HTTP сервера
	// ============================================
	handler := handlers.NewHandler(cacheInstance)

	// Создаем роутер
	router := mux.NewRouter()

	// Регистрируем endpoints
	router.HandleFunc("/", handler.ServeHomePage).Methods("GET")
	router.HandleFunc("/health", handler.HealthCheck).Methods("GET")
	router.HandleFunc("/api/orders", handler.GetAllOrders).Methods("GET")
	router.HandleFunc("/api/orders/{id}", handler.GetOrder).Methods("GET")

	// Настройки HTTP сервера
	port := getEnv("PORT", "8080")
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ============================================
	// 7. Запуск HTTP сервера в отдельной горутине
	// ============================================
	go func() {
		log.Printf("🚀 Server starting on http://localhost:%s", port)
		log.Println("📊 Endpoints:")
		log.Println("   - http://localhost:" + port + "/")
		log.Println("   - http://localhost:" + port + "/health")
		log.Println("   - http://localhost:" + port + "/api/orders")
		log.Println("   - http://localhost:" + port + "/api/orders/{id}")
		log.Println("")
		log.Println("✨ Service is ready! Press Ctrl+C to stop")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Failed to start server: %v", err)
		}
	}()

	// ============================================
	// 8. Graceful Shutdown (ожидание сигнала остановки)
	// ============================================
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("")
	log.Println("⏳ Server shutting down gracefully...")

	// Даем 30 секунд на завершение текущих запросов
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v", err)
	}

	log.Println("✓ Server stopped")
	log.Println("=== Order Service terminated ===")
}

// getEnv получает переменную окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
