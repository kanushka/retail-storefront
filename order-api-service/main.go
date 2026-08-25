package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type orderRequest struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

type order struct {
	ID        int     `json:"id"`
	SKU       string  `json:"sku"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
	Total     float64 `json:"total"`
	CreatedAt string  `json:"createdAt"`
}

type priceQuote struct {
	SKU      string  `json:"sku"`
	Price    float64 `json:"price"`
	Currency string  `json:"currency"`
	InStock  bool    `json:"inStock"`
}

var (
	mu     sync.Mutex
	orders = []order{
		{ID: 1, SKU: "SKU-100", Quantity: 2, UnitPrice: 19.99, Total: 39.98, CreatedAt: "2026-08-20T10:00:00Z"},
	}
	nextID = 2
)

var pricingServiceURL string
var httpClient = &http.Client{Timeout: 3 * time.Second}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}
	pricingServiceURL = os.Getenv("PRICING_SERVICE_URL")
	if pricingServiceURL == "" {
		pricingServiceURL = "http://localhost:8082"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		writeJSON(w, http.StatusOK, orders)
	})

	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		var req orderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SKU == "" || req.Quantity <= 0 {
			http.Error(w, `{"error":"invalid order request"}`, http.StatusBadRequest)
			return
		}

		quote, err := fetchPrice(req.SKU)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"pricing-service unavailable: %s"}`, err), http.StatusBadGateway)
			return
		}
		if !quote.InStock {
			http.Error(w, `{"error":"item out of stock"}`, http.StatusConflict)
			return
		}

		mu.Lock()
		o := order{
			ID:        nextID,
			SKU:       req.SKU,
			Quantity:  req.Quantity,
			UnitPrice: quote.Price,
			Total:     quote.Price * float64(req.Quantity),
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		}
		nextID++
		orders = append(orders, o)
		mu.Unlock()

		writeJSON(w, http.StatusCreated, o)
	})

	log.Printf("order-api-service listening on :%s (pricing-service: %s)", port, pricingServiceURL)
	log.Fatal(http.ListenAndServe(":"+port, withCORS(mux)))
}

// fetchPrice calls the pricing-service in the Catalog Platform project —
// this is the cross-project dependency being exercised.
func fetchPrice(sku string) (*priceQuote, error) {
	resp, err := httpClient.Get(pricingServiceURL + "/pricing/" + sku)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var q priceQuote
	if err := json.NewDecoder(resp.Body).Decode(&q); err != nil {
		return nil, err
	}
	return &q, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func withCORS(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		h.ServeHTTP(w, r)
	})
}
