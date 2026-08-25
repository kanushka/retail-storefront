# Retail Storefront (Choreo Project 1)

Sample project for testing Choreo. Not a full implementation — components are stubs.

## Components

- **storefront-webapp** — Web Application. Customer-facing UI.
- **order-api-service** — Service (REST API). Handles orders. Depends on the
  `pricing-service` component from the **Catalog Platform** project (Project 2),
  consumed via the Choreo Marketplace / managed API connection.

## Cross-project dependency

`order-api-service` → `pricing-service` (in `catalog-platform` repo)
