package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"order-service/internal/cache"
	"order-service/internal/handlers"
	"order-service/internal/models"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

// TestCacheBasicOperations - базовые операции с кэшем
func TestCacheBasicOperations(t *testing.T) {
	c := cache.NewCache()

	order := &models.Order{
		OrderUID:    "test123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Items: []models.Item{
			{ChrtID: 123, Name: "Test Item"},
		},
	}

	// Test Set
	c.Set("test123", order)

	// Test Get
	retrieved, exists := c.Get("test123")
	if !exists {
		t.Fatal("Order should exist in cache")
	}

	if retrieved.OrderUID != "test123" {
		t.Errorf("Expected OrderUID test123, got %s", retrieved.OrderUID)
	}

	// Test Size
	if c.Size() != 1 {
		t.Errorf("Expected cache size 1, got %d", c.Size())
	}

	// Test non-existent key
	_, exists = c.Get("nonexistent")
	if exists {
		t.Error("Non-existent key should not exist")
	}
}

// TestCacheConcurrency - проверка thread-safety
func TestCacheConcurrency(t *testing.T) {
	c := cache.NewCache()
	done := make(chan bool)
	iterations := 100

	// Concurrent writes
	for i := 0; i < iterations; i++ {
		go func(id int) {
			order := &models.Order{
				OrderUID:    fmt.Sprintf("order%d", id),
				TrackNumber: fmt.Sprintf("TRACK%d", id),
				Entry:       "WBIL",
				Items:       []models.Item{{ChrtID: id}},
			}
			c.Set(order.OrderUID, order)
			done <- true
		}(i)
	}

	// Wait for all writes
	for i := 0; i < iterations; i++ {
		<-done
	}

	if c.Size() != iterations {
		t.Errorf("Expected %d orders in cache, got %d", iterations, c.Size())
	}

	// Concurrent reads
	for i := 0; i < iterations; i++ {
		go func(id int) {
			_, exists := c.Get(fmt.Sprintf("order%d", id))
			if !exists {
				t.Errorf("Order%d should exist", id)
			}
			done <- true
		}(i)
	}

	for i := 0; i < iterations; i++ {
		<-done
	}
}

// TestCacheGetAll - проверка получения всех заказов
func TestCacheGetAll(t *testing.T) {
	c := cache.NewCache()

	// Add test orders
	for i := 0; i < 5; i++ {
		order := &models.Order{
			OrderUID:    fmt.Sprintf("order%d", i),
			TrackNumber: fmt.Sprintf("TRACK%d", i),
			Entry:       "WBIL",
			Items:       []models.Item{{ChrtID: i}},
		}
		c.Set(order.OrderUID, order)
	}

	// Get all orders
	orders := c.GetAll()

	if len(orders) != 5 {
		t.Errorf("Expected 5 orders, got %d", len(orders))
	}

	// Verify order exists
	if _, exists := orders["order0"]; !exists {
		t.Error("order0 should exist in GetAll result")
	}
}

// TestOrderValidation - валидация заказов
func TestOrderValidation(t *testing.T) {
	tests := []struct {
		name    string
		order   models.Order
		wantErr bool
	}{
		{
			name: "Valid order",
			order: models.Order{
				OrderUID:    "test123",
				TrackNumber: "TRACK123",
				Entry:       "WBIL",
				Items: []models.Item{
					{ChrtID: 123, Name: "Test Item"},
				},
			},
			wantErr: false,
		},
		{
			name: "Missing OrderUID",
			order: models.Order{
				TrackNumber: "TRACK123",
				Entry:       "WBIL",
				Items:       []models.Item{{ChrtID: 123}},
			},
			wantErr: true,
		},
		{
			name: "Missing TrackNumber",
			order: models.Order{
				OrderUID: "test123",
				Entry:    "WBIL",
				Items:    []models.Item{{ChrtID: 123}},
			},
			wantErr: true,
		},
		{
			name: "No items",
			order: models.Order{
				OrderUID:    "test123",
				TrackNumber: "TRACK123",
				Entry:       "WBIL",
				Items:       []models.Item{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.order.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestHTTPHandlers - тестирование HTTP обработчиков
func TestHTTPHandlers(t *testing.T) {
	// Setup
	c := cache.NewCache()
	h := handlers.NewHandler(c)

	// Add test order to cache
	testOrder := &models.Order{
		OrderUID:    "test123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Items: []models.Item{
			{ChrtID: 123, Name: "Test Item", Price: 100},
		},
		DateCreated: time.Now(),
		Delivery: models.Delivery{
			Name:  "Test User",
			City:  "Test City",
			Phone: "+1234567890",
		},
		Payment: models.Payment{
			Transaction: "test123",
			Amount:      1000,
			Currency:    "USD",
		},
	}
	c.Set("test123", testOrder)

	// Setup router
	router := mux.NewRouter()
	router.HandleFunc("/api/orders/{id}", h.GetOrder).Methods("GET")
	router.HandleFunc("/api/orders", h.GetAllOrders).Methods("GET")
	router.HandleFunc("/health", h.HealthCheck).Methods("GET")

	// Test GetOrder - existing order
	t.Run("GetOrder - exists", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/orders/test123", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var order models.Order
		if err := json.NewDecoder(w.Body).Decode(&order); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if order.OrderUID != "test123" {
			t.Errorf("Expected OrderUID test123, got %s", order.OrderUID)
		}
	})

	// Test GetOrder - non-existing order
	t.Run("GetOrder - not found", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/orders/nonexistent", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", w.Code)
		}
	})

	// Test GetAllOrders
	t.Run("GetAllOrders", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/orders", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var orders map[string]*models.Order
		if err := json.NewDecoder(w.Body).Decode(&orders); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if len(orders) != 1 {
			t.Errorf("Expected 1 order, got %d", len(orders))
		}
	})

	// Test HealthCheck
	t.Run("HealthCheck", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var health map[string]interface{}
		if err := json.NewDecoder(w.Body).Decode(&health); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}

		if health["status"] != "ok" {
			t.Errorf("Expected status ok, got %v", health["status"])
		}

		if health["cache_size"] != float64(1) {
			t.Errorf("Expected cache_size 1, got %v", health["cache_size"])
		}
	})
}

// BenchmarkCacheSet - бенчмарк для Set операции
func BenchmarkCacheSet(b *testing.B) {
	c := cache.NewCache()
	order := &models.Order{
		OrderUID:    "bench123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Items:       []models.Item{{ChrtID: 1}},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Set(fmt.Sprintf("order%d", i), order)
	}
}

// BenchmarkCacheGet - бенчмарк для Get операции
func BenchmarkCacheGet(b *testing.B) {
	c := cache.NewCache()
	order := &models.Order{
		OrderUID:    "bench123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Items:       []models.Item{{ChrtID: 1}},
	}

	// Populate cache
	for i := 0; i < 1000; i++ {
		c.Set(fmt.Sprintf("order%d", i), order)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Get(fmt.Sprintf("order%d", i%1000))
	}
}

// BenchmarkCacheGetAll - бенчмарк для GetAll операции
func BenchmarkCacheGetAll(b *testing.B) {
	c := cache.NewCache()
	order := &models.Order{
		OrderUID:    "bench123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Items:       []models.Item{{ChrtID: 1}},
	}

	// Populate cache
	for i := 0; i < 100; i++ {
		c.Set(fmt.Sprintf("order%d", i), order)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.GetAll()
	}
}
