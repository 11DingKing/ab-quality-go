# AB Quality Governance

AB Quality Governance is a production-oriented Go backend for declaring product versions, recording supplier batches, coordinating blind inspections, and handling evidence-backed quality complaints. It deliberately does not implement shopping carts, orders, or inventory operations.

Run locally:

```text
GOTOOLCHAIN=local go run ./cmd/server
```

Health endpoints: `/healthz` and `/readyz`.
