TEST_DATABASE_DSN ?= host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable

.PHONY: test test-race

test:
	cd backend && TEST_DATABASE_DSN='$(TEST_DATABASE_DSN)' go test ./...

test-race:
	cd backend && TEST_DATABASE_DSN='$(TEST_DATABASE_DSN)' go test -race ./internal/service/orders -run TestAddOrder_ConcurrentOrdersNeverOversell -count=1
