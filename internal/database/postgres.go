package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"order-service/internal/models"

	_ "github.com/lib/pq"
)

// Database represents PostgreSQL database connection
type Database struct {
	db *sql.DB
}

// Config holds database configuration
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

// NewDatabase creates a new database connection
func NewDatabase(cfg Config) (*Database, error) {
	// Формируем строку подключения
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName,
	)

	// Открываем подключение
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Проверяем что БД доступна
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Successfully connected to PostgreSQL")
	return &Database{db: db}, nil
}

// SaveOrder saves an order to the database
func (d *Database) SaveOrder(order *models.Order) error {
	// Преобразуем Order в JSON
	data, err := json.Marshal(order)
	if err != nil {
		return fmt.Errorf("failed to marshal order: %w", err)
	}

	// SQL запрос: вставляем или обновляем при конфликте
	query := `
		INSERT INTO orders (order_uid, data)
		VALUES ($1, $2)
		ON CONFLICT (order_uid) DO UPDATE
		SET data = EXCLUDED.data
	`

	_, err = d.db.Exec(query, order.OrderUID, data)
	if err != nil {
		return fmt.Errorf("failed to save order: %w", err)
	}

	return nil
}

// GetOrder retrieves an order by ID
func (d *Database) GetOrder(orderUID string) (*models.Order, error) {
	query := "SELECT data FROM orders WHERE order_uid = $1"

	var data []byte
	err := d.db.QueryRow(query, orderUID).Scan(&data)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("order not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	// Преобразуем JSON обратно в Order
	var order models.Order
	if err := json.Unmarshal(data, &order); err != nil {
		return nil, fmt.Errorf("failed to unmarshal order: %w", err)
	}

	return &order, nil
}

// GetAllOrders retrieves all orders from the database
func (d *Database) GetAllOrders() (map[string]*models.Order, error) {
	query := "SELECT order_uid, data FROM orders"

	rows, err := d.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query orders: %w", err)
	}
	defer rows.Close()

	orders := make(map[string]*models.Order)
	for rows.Next() {
		var orderUID string
		var data []byte

		if err := rows.Scan(&orderUID, &data); err != nil {
			log.Printf("Failed to scan row: %v", err)
			continue
		}

		var order models.Order
		if err := json.Unmarshal(data, &order); err != nil {
			log.Printf("Failed to unmarshal order %s: %v", orderUID, err)
			continue
		}

		orders[orderUID] = &order
	}

	return orders, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.db.Close()
}
