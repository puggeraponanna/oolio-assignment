deps.mockgen:
	go install github.com/matryer/moq@latest


mocks.generate: deps.mockgen
	rm -rf mocks/mock_*.go
	go generate ./mocks

coupons.get:
	./scripts/download_coupons.sh
	
devstack.up:
	docker-compose up -d

devstack.down:
	docker-compose down

test.unit:
	go test -v ./... -coverprofile=coverage.out

test.blackbox:
	go test -v ./test/blackbox/...

