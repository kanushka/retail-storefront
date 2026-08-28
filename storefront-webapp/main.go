package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"golang.org/x/oauth2/clientcredentials"
)

type order struct {
	ID        int     `json:"id"`
	SKU       string  `json:"sku"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
	Total     float64 `json:"total"`
	CreatedAt string  `json:"createdAt"`
}

type orderRequest struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

var orderAPIURL string
var httpClient *http.Client

// choreoAPIKeyTransport adds the Choreo-API-Key header required when calling
// a component through a Choreo connection.
type choreoAPIKeyTransport struct {
	base   http.RoundTripper
	apiKey string
}

func (t *choreoAPIKeyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.apiKey != "" {
		req.Header.Set("Choreo-API-Key", t.apiKey)
	}
	return t.base.RoundTrip(req)
}

// newOrderAPIClient wires up the order-api-service-con connection declared in
// .choreo/component.yaml when its env vars are present (i.e. running in Choreo),
// otherwise falls back to a plain client hitting ORDER_API_URL for local dev.
func newOrderAPIClient() (*http.Client, string) {
	serviceURL := os.Getenv("CHOREO_ORDER_API_SERVICE_CON_SERVICEURL")
	if serviceURL == "" {
		url := os.Getenv("ORDER_API_URL")
		if url == "" {
			url = "http://localhost:8083"
		}
		return &http.Client{Timeout: 5 * time.Second}, url
	}

	consumerKey := os.Getenv("CHOREO_ORDER_API_SERVICE_CON_CONSUMERKEY")
	consumerSecret := os.Getenv("CHOREO_ORDER_API_SERVICE_CON_CONSUMERSECRET")
	tokenURL := os.Getenv("CHOREO_ORDER_API_SERVICE_CON_TOKENURL")
	apiKey := os.Getenv("CHOREO_ORDER_API_SERVICE_CON_CHOREOAPIKEY")

	oauthConfig := clientcredentials.Config{
		ClientID:     consumerKey,
		ClientSecret: consumerSecret,
		TokenURL:     tokenURL,
	}
	client := oauthConfig.Client(context.Background())
	client.Timeout = 5 * time.Second
	client.Transport = &choreoAPIKeyTransport{base: client.Transport, apiKey: apiKey}

	return client, serviceURL
}

const pageTmpl = `<!DOCTYPE html>
<html>
<head>
	<title>Retail Storefront</title>
	<script src="https://unpkg.com/htmx.org@1.9.12"></script>
	<style>
		body { font-family: sans-serif; max-width: 720px; margin: 40px auto; }
		table { width: 100%; border-collapse: collapse; margin-top: 16px; }
		th, td { text-align: left; padding: 8px; border-bottom: 1px solid #ddd; }
		form { display: flex; gap: 8px; align-items: center; }
		input { padding: 6px; }
		button { padding: 6px 14px; cursor: pointer; }
		#error { color: #b00; }
	</style>
</head>
<body>
	<h1>Retail Storefront</h1>
	<p>storefront-webapp → order-api-service → (cross-project) pricing-service</p>

	<form hx-post="/place-order" hx-target="#orders" hx-swap="innerHTML">
		<label>SKU <input type="text" name="sku" value="SKU-100" required></label>
		<label>Qty <input type="number" name="quantity" value="1" min="1" required></label>
		<button type="submit">Place order</button>
	</form>
	<div id="error"></div>

	<div id="orders">{{ template "rows" . }}</div>
</body>
</html>`

const rowsTmpl = `{{ define "rows" }}
<table>
	<tr><th>ID</th><th>SKU</th><th>Qty</th><th>Unit Price</th><th>Total</th><th>Created</th></tr>
	{{ range . }}
	<tr>
		<td>{{ .ID }}</td>
		<td>{{ .SKU }}</td>
		<td>{{ .Quantity }}</td>
		<td>{{ printf "%.2f" .UnitPrice }}</td>
		<td>{{ printf "%.2f" .Total }}</td>
		<td>{{ .CreatedAt }}</td>
	</tr>
	{{ end }}
</table>
{{ end }}`

var tmpl = template.Must(template.New("page").Parse(pageTmpl + rowsTmpl))

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9090"
	}
	httpClient, orderAPIURL = newOrderAPIClient()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		orders, err := loadOrders()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		tmpl.ExecuteTemplate(w, "page", orders)
	})

	mux.HandleFunc("POST /place-order", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		req := orderRequest{SKU: r.FormValue("sku")}
		if q, err := parsePositiveInt(r.FormValue("quantity")); err == nil {
			req.Quantity = q
		}

		body, _ := json.Marshal(req)
		resp, err := httpClient.Post(orderAPIURL+"/orders", "application/json", bytes.NewReader(body))
		if err != nil {
			http.Error(w, "order-api-service unavailable: "+err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			http.Error(w, "order failed (status "+resp.Status+")", resp.StatusCode)
			return
		}

		orders, err := loadOrders()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		tmpl.ExecuteTemplate(w, "rows", orders)
	})

	log.Printf("storefront-webapp listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func loadOrders() ([]order, error) {
	resp, err := httpClient.Get(orderAPIURL + "/orders")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var orders []order
	if err := json.NewDecoder(resp.Body).Decode(&orders); err != nil {
		return nil, err
	}
	return orders, nil
}

func parsePositiveInt(s string) (int, error) {
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil || n <= 0 {
		return 1, err
	}
	return n, nil
}
