
mock:
	mockgen -destination=mocks/mock_ports.go -package=mocks -source=internal/core/ports/ports.go

# Jalankan unit test biasa
test: mock
	go test -v ./...

# Jalankan test dengan coverage report
test-cover: mock
	go test -v -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
	@echo "Untuk melihat tampilan HTML: go tool cover -html=coverage.out"