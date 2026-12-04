# iQuartz-test

Set these values before running the examples:

```sh
export BASE_URL=http://localhost:8080/api
export PRODUCT_ID=1
export ORDER_ID=1
```

## Products

### List products

```sh
curl -sS "$BASE_URL/products"
```

### Create product

```sh
curl -sS -X POST "$BASE_URL/products" \
  -H 'Content-Type: application/json' \
  -d '{
    "sku": "SKU-001",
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
curl -sS -X POST "$BASE_URL/products/$PRODUCT_ID/movements"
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
        "sku": "SKU-001",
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
