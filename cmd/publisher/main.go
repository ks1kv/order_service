package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"

	"order-service/internal/models"

	stan "github.com/nats-io/stan.go"
)

func main() {
	// ============================================
	// Параметры командной строки
	// ============================================
	clusterID := flag.String("cluster", "test-cluster", "NATS Streaming cluster ID")
	clientID := flag.String("client", "order-publisher", "NATS Streaming client ID")
	url := flag.String("url", "nats://localhost:4222", "NATS Streaming server URL")
	channel := flag.String("channel", "orders", "Channel to publish to")
	count := flag.Int("count", 1, "Number of orders to publish")
	flag.Parse()

	log.Println("=== Order Publisher ===")
	log.Printf("Cluster ID: %s", *clusterID)
	log.Printf("Client ID: %s", *clientID)
	log.Printf("URL: %s", *url)
	log.Printf("Channel: %s", *channel)
	log.Printf("Count: %d", *count)
	log.Println("")

	// ============================================
	// Подключение к NATS Streaming
	// ============================================
	conn, err := stan.Connect(*clusterID, *clientID, stan.NatsURL(*url))
	if err != nil {
		log.Fatalf("❌ Failed to connect to NATS Streaming: %v", err)
	}
	defer conn.Close()

	log.Printf("✓ Connected to NATS Streaming at %s", *url)
	log.Println("")

	// ============================================
	// Публикация заказов
	// ============================================
	successCount := 0
	for i := 0; i < *count; i++ {
		order := generateTestOrder(i)

		// Преобразуем в JSON
		data, err := json.Marshal(order)
		if err != nil {
			log.Printf("❌ Failed to marshal order %d: %v", i+1, err)
			continue
		}

		// Отправляем в NATS
		err = conn.Publish(*channel, data)
		if err != nil {
			log.Printf("❌ Failed to publish order %d: %v", i+1, err)
			continue
		}

		successCount++
		log.Printf("✓ Published order %d/%d: %s", i+1, *count, order.OrderUID)

		// Небольшая задержка между сообщениями
		time.Sleep(100 * time.Millisecond)
	}

	log.Println("")
	log.Printf("=== Summary ===")
	log.Printf("✓ Successfully published: %d/%d orders", successCount, *count)
	log.Println("=== Publisher finished ===")
}

// generateTestOrder генерирует тестовый заказ
func generateTestOrder(index int) models.Order {
	uid := fmt.Sprintf("b563feb7b2b84b6test%d", index)
	trackNumber := fmt.Sprintf("WBILMTESTTRACK%d", index)

	return models.Order{
		OrderUID:    uid,
		TrackNumber: trackNumber,
		Entry:       "WBIL",
		Delivery: models.Delivery{
			Name:    "Test Testov",
			Phone:   "+9720000000",
			Zip:     "2639809",
			City:    "Kiryat Mozkin",
			Address: "Ploshad Mira 15",
			Region:  "Kraiot",
			Email:   "test@gmail.com",
		},
		Payment: models.Payment{
			Transaction:  uid,
			RequestID:    "",
			Currency:     "USD",
			Provider:     "wbpay",
			Amount:       1817,
			PaymentDt:    1637907727,
			Bank:         "alpha",
			DeliveryCost: 1500,
			GoodsTotal:   317,
			CustomFee:    0,
		},
		Items: []models.Item{
			{
				ChrtID:      9934930,
				TrackNumber: trackNumber,
				Price:       453,
				Rid:         "ab4219087a764ae0btest",
				Name:        "Mascaras",
				Sale:        30,
				Size:        "0",
				TotalPrice:  317,
				NmID:        2389212,
				Brand:       "Vivienne Sabo",
				Status:      202,
			},
		},
		Locale:            "en",
		InternalSignature: "",
		CustomerID:        "test",
		DeliveryService:   "meest",
		Shardkey:          "9",
		SmID:              99,
		DateCreated:       time.Now(),
		OofShard:          "1",
	}
}
