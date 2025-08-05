// File: main.go
package main

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"log"
	"net/http"
)

// Item represents a scanned item
type Item struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

// create a String() method for Item struct to return json representation of the struct
func (i Item) String() string {
	return "{ID:" + string(i.ID) + ", Name:" + i.Name + ", SKU:" + i.SKU + ", Quantity:" + string(i.Quantity) + "}"
}

// Simulated item catalog for barcode lookup
var itemCatalog = map[string]Item{
	"X00338CU2X": {
		ID:       "68753A44-4D6F-1226-9C60-0050E4C00067",
		SKU:      "X00338CU2X",
		Name:     "XLR Cable 25ft",
		Quantity: 1,
	},
	"X0038P676V": {
		ID:       "68753A44-4D6F-1226-9C60-0050E4C00068",
		SKU:      "X0038P676V",
		Name:     "EV QRX 112/75",
		Quantity: 1,
	},
	"0851562007019": {
		ID:       "68753A44-4D6F-1226-9C60-0050E4C00069",
		SKU:      "0851562007019",
		Name:     "Phillips Color Kinetics ColorBlast TR RGB LED Light",
		Quantity: 1,
	},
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
		log.Printf("Item: %s not found at /items", barcode)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
	log.Printf("Item: %s found at /items", barcode)
}

// POST /checkout
func handleCheckout(w http.ResponseWriter, r *http.Request) {
	var items []Item
	err := json.NewDecoder(r.Body).Decode(&items)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
		log.Println("Invalid JSON at /checkout")
		return
	}
	log.Printf("Received checkout with %d items. Contents: %s", len(items), items)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Items received successfully",
		"count":   len(items),
	})
}
