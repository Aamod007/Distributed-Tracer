.PHONY: build run test clean proto load docker-up docker-down kind-up kind-down

SERVICE ?= order
RPS ?= 10
DURATION ?= 60
ERROR_RATE ?= 0.05

build:
	go build -o bin/gateway ./services/gateway
	go build -o bin/user-service ./services/user
	go build -o bin/order-service ./services/order
	go build -o bin/payment-service ./services/payment
	go build -o bin/load-generator ./load

run: build
	./bin/gateway &
	./bin/user-service &
	./bin/order-service &
	./bin/payment-service &

test:
	go test -v ./tests/...

clean:
	rm -rf bin/
	go clean

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/user/user.proto proto/order/order.proto proto/payment/payment.proto

load: build
	./bin/load-generator -rps $(RPS) -duration $(DURATION) -error-rate $(ERROR_RATE)

docker-up:
	cd deploy && docker compose up -d --build

docker-down:
	cd deploy && docker compose down

docker-logs:
	cd deploy && docker compose logs -f

kind-up:
	kind create cluster --config deploy/kind-config.yaml --name distributed-tracer

kind-down:
	kind delete cluster --name distributed-tracer

kind-load:
	kind load docker-image distributed-tracer-gateway:latest \
		distributed-tracer-user:latest \
		distributed-tracer-order:latest \
		distributed-tracer-payment:latest \
		--name distributed-tracer

k8s-deploy:
	kubectl apply -f deploy/k8s/

k8s-delete:
	kubectl delete -f deploy/k8s/

tidy:
	go mod tidy
