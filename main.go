// File: main.go
package main

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"log"
	"net/http"
	"time"
)

// Item represents a scanned item
type Item struct {
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Quantity  int       `json:"quantity"`
	Timestamp time.Time `json:"timestamp"`
}

// Simulated item catalog for barcode lookup
var itemCatalog = map[string]Item{
	"1234567890123": {Code: "1234567890123", Name: "Banana", Quantity: 1},
	"9876543210987": {Code: "9876543210987", Name: "Orange", Quantity: 1},
	"1112223334445": {Code: "1112223334445", Name: "Apple", Quantity: 1},
}

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/items/{barcode}", handleGetItemByBarcode)
	r.Post("/checkout", handleCheckout)

	log.Println("Server listening on :8080")
	http.ListenAndServe(":8080", r)
}

// GET /items/{barcode}
func handleGetItemByBarcode(w http.ResponseWriter, r *http.Request) {
	barcode := chi.URLParam(r, "barcode")
	item, ok := itemCatalog[barcode]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Item not found"})
		return
	}
	item.Timestamp = time.Now()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
}

// POST /checkout
func handleCheckout(w http.ResponseWriter, r *http.Request) {
	var items []Item
	if err := json.NewDecoder(r.Body).Decode(&items); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		return
	}
	log.Printf("Received checkout with %d items\n", len(items))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Items received successfully",
		"count":   len(items),
	})
}
