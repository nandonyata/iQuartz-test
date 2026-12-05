# iQuartz-test

## Notes

- Seed data runs automatically when backend starts. It does not create duplicates.
- To test order detail and cancellation: create order, open order detail, then cancel order. Cancellation restores stock.

## Quickstart

Docker Desktop or Docker Engine with Compose is required.

```sh
test -f backend/.env || cp backend/.env.example backend/.env
docker compose up --build -d
```

Open frontend at `http://localhost:5173`.

Backend API runs at `http://localhost:8080/api`.

Startup seeds 12 products and two sample orders. Seed data is safe to run repeatedly.

## What would I improve
maybe the frontend, because this is pretty rough :D, but so far this is my firstime with frontend after years so I would say not bad lol.

## honest hour spent
so far 5hrs ish for backend, and 6hrs is for frontend

## Curl Examples

Set these values before running the examples:

```sh
export BASE_URL=http://localhost:8080/api
export PRODUCT_ID=1 # Replace with a product ID from list response.
export ORDER_ID=1   # Replace with an order ID from create-order response.
```

## Products

### List products

```sh
curl -sS "$BASE_URL/products?search=&page=1&limit=20"
```

### Create product

```sh
curl -sS -X POST "$BASE_URL/products" \
  -H 'Content-Type: application/json' \
  -d '{
    "sku": "NEW-SKU-001",
    "name": "Example product",
    "price": 15000,
    "stock": 100
  }'
```

### Update product

```sh
curl -sS -X PUT "$BASE_URL/products/$PRODUCT_ID" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Updated product",
    "price": 17500
  }'
```

### Delete product

```sh
curl -sS -X DELETE "$BASE_URL/products/$PRODUCT_ID"
```

### Add stock

```sh
curl -sS -X POST "$BASE_URL/products/$PRODUCT_ID/stock" \
  -H 'Content-Type: application/json' \
  -d '{
    "type": "in",
    "qty": 20,
    "note": "restock"
  }'
```

### Remove stock

```sh
curl -sS -X POST "$BASE_URL/products/$PRODUCT_ID/stock" \
  -H 'Content-Type: application/json' \
  -d '{
    "type": "out",
    "qty": 2,
    "note": "damaged stock"
  }'
```

### Get stock movement history

```sh
curl -sS "$BASE_URL/products/$PRODUCT_ID/movements"
```

## Orders

### Create order

`unit_price` is taken from the product. Do not send it in the request.

```sh
curl -sS -X POST "$BASE_URL/orders" \
  -H 'Content-Type: application/json' \
  -d '{
    "customer": "Example customer",
    "items": [
      {
        "sku": "WMS-001",
        "qty": 2
      }
    ]
  }'
```

### Get order detail

```sh
curl -sS "$BASE_URL/orders/$ORDER_ID"
```

### Cancel order

```sh
curl -sS -X POST "$BASE_URL/orders/$ORDER_ID/cancel"
```
