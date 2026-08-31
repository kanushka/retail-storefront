# Retail Storefront (Choreo Project 1)

Sample project for testing Choreo. Not a full implementation — components are stubs.

## Components

- **storefront-webapp** — Web Application. Customer-facing UI.
- **order-api-service** — Service (REST API). Handles orders. Depends on the
  `pricing-service` component from the **Catalog Platform** project (Project 2),
  consumed via the Choreo Marketplace / managed API connection.

## Cross-project dependency

`order-api-service` → `pricing-service` (in `catalog-platform` repo)

## Running locally

Each component is a standalone Go module (Go 1.22+). Start the `catalog-platform`
services first (`pricing-service` on :8082), then:

```bash
cd order-api-service  && PORT=8083 PRICING_SERVICE_URL=http://localhost:8082 go run .
cd storefront-webapp   && PORT=9090 ORDER_API_URL=http://localhost:8083 go run .
```

Then open http://localhost:9090.

Endpoints:
- `GET /orders`, `POST /orders` `{"sku":"SKU-100","quantity":2}` (order-api-service)


## Architecture

```mermaid

flowchart TB
    subgraph P1["Project: retail-storefront"]
        SW["storefront-webapp\n(Go + htmx, :9090)"]
        OA["order-api-service\n(Go REST, :8083)"]
        SW -->|"① intra-project\nHTTP call"| OA
    end

    subgraph P2["Project: catalog-platform"]
        CW["catalog-webapp\n(Go + htmx, :9091)"]
        PS["pricing-service\n(Go REST, :8082)"]
        IS["inventory-service\n(Go REST, :8081)"]
        CW -->|"② intra-project"| PS
        CW -->|"③ intra-project"| IS
        PS -->|"④ intra-project"| IS
    end

    OA -->|"⑤ CROSS-PROJECT\nvia Choreo connection"| PS

    style P1 fill:#eef,stroke:#446
    style P2 fill:#efe,stroke:#464
    
```
