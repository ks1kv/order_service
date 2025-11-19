package nats

import (
	"encoding/json"
	"fmt"
	"log"
	"order-service/internal/cache"
	"order-service/internal/database"
	"order-service/internal/models"

	stan "github.com/nats-io/stan.go"
)

// Subscriber handles NATS Streaming subscriptions
type Subscriber struct {
	conn  stan.Conn
	cache *cache.Cache
	db    *database.Database
}

// Config holds NATS configuration
type Config struct {
	ClusterID string
	ClientID  string
	URL       string
}

// NewSubscriber creates a new NATS subscriber
func NewSubscriber(cfg Config, cache *cache.Cache, db *database.Database) (*Subscriber, error) {
	// Подключаемся к NATS Streaming
	conn, err := stan.Connect(cfg.ClusterID, cfg.ClientID, stan.NatsURL(cfg.URL))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS Streaming: %w", err)
	}

	log.Println("Successfully connected to NATS Streaming")
	return &Subscriber{
		conn:  conn,
		cache: cache,
		db:    db,
	}, nil
}

// Subscribe subscribes to a channel and processes messages
func (s *Subscriber) Subscribe(channel string) (stan.Subscription, error) {
	// Подписываемся с Durable subscription (не потеряем сообщения при перезапуске)
	sub, err := s.conn.Subscribe(channel, s.handleMessage, stan.DurableName("orders-durable"))
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe to channel: %w", err)
	}

	log.Printf("Subscribed to channel: %s", channel)
	return sub, nil
}

// handleMessage processes incoming messages
func (s *Subscriber) handleMessage(msg *stan.Msg) {
	log.Printf("Received message: %d bytes", len(msg.Data))

	// Парсим JSON в структуру Order
	var order models.Order
	if err := json.Unmarshal(msg.Data, &order); err != nil {
		log.Printf("Failed to unmarshal message: %v", err)
		return // Игнорируем некорректное сообщение
	}

	// Валидируем заказ
	if err := order.Validate(); err != nil {
		log.Printf("Invalid order data: %v", err)
		return // Игнорируем невалидный заказ
	}

	// Сохраняем в базу данных
	if err := s.db.SaveOrder(&order); err != nil {
		log.Printf("Failed to save order to database: %v", err)
		return // Не обновляем кэш если БД недоступна
	}

	// Обновляем кэш
	s.cache.Set(order.OrderUID, &order)
	log.Printf("Successfully processed order: %s", order.OrderUID)
}

// Close closes the NATS connection
func (s *Subscriber) Close() error {
	return s.conn.Close()
}
