package cache

import (
	"order-service/internal/models"
	"sync"
)

// Cache represents in-memory cache with thread-safe operations
type Cache struct {
	mu     sync.RWMutex
	orders map[string]*models.Order
}

// NewCache creates a new cache instance
func NewCache() *Cache {
	return &Cache{
		orders: make(map[string]*models.Order),
	}
}

// Set adds or updates an order in cache
func (c *Cache) Set(orderUID string, order *models.Order) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.orders[orderUID] = order
}

// Get retrieves an order from cache
func (c *Cache) Get(orderUID string) (*models.Order, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	order, exists := c.orders[orderUID]
	return order, exists
}

// GetAll returns all orders from cache
func (c *Cache) GetAll() map[string]*models.Order {
	c.mu.RLock()
	defer c.mu.RUnlock()

	orders := make(map[string]*models.Order, len(c.orders))
	for k, v := range c.orders {
		orders[k] = v
	}
	return orders
}

// Size returns the number of orders in cache
func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.orders)
}

// LoadFromMap loads multiple orders into cache
func (c *Cache) LoadFromMap(orders map[string]*models.Order) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range orders {
		c.orders[k] = v
	}
}
