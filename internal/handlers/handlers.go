package handlers

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"order-service/internal/cache"

	"github.com/gorilla/mux"
)

// Handler handles HTTP requests
type Handler struct {
	cache *cache.Cache
}

// NewHandler creates a new handler
func NewHandler(cache *cache.Cache) *Handler {
	return &Handler{cache: cache}
}

// GetOrder returns an order by ID
func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	// Получаем ID из URL
	vars := mux.Vars(r)
	orderUID := vars["id"]

	// Ищем в кэше
	order, exists := h.cache.Get(orderUID)
	if !exists {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	// Возвращаем JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

// GetAllOrders returns all cached orders
func (h *Handler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	orders := h.cache.GetAll()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

// HealthCheck returns service health status
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"status":     "ok",
		"cache_size": h.cache.Size(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// ServeHomePage serves the main HTML page
func (h *Handler) ServeHomePage(w http.ResponseWriter, r *http.Request) {
	// Парсим HTML шаблон
	tmpl, err := template.ParseFiles("static/index.html")
	if err != nil {
		log.Printf("Failed to parse template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Передаем данные в шаблон
	data := struct {
		CacheSize int
	}{
		CacheSize: h.cache.Size(),
	}

	tmpl.Execute(w, data)
}
