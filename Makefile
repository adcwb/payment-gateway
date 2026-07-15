.PHONY: all backend web embed checkout-widget test lint run docker clean proto

all: web embed backend         ## build console + embed + server binary

backend:                       ## build the Go server (backend/server)
	cd backend && go build -o server ./cmd/server

web:                            ## build the web console (frontend/dist)
	cd frontend && npm install && npm run build

embed:                          ## copy console build into the Go embed dir
	rm -rf backend/internal/console/dist
	cp -r frontend/dist backend/internal/console/dist

checkout-widget:                 ## build the embeddable checkout widget
	cd checkout-widget && npm install && npm run build

proto:                           ## regenerate gRPC/HTTP/OpenAPI code from api/payment/v1/*.proto
	cd backend/api && protoc --proto_path=. --proto_path=../third_party \
		--go_out=paths=source_relative:. \
		--go-grpc_out=paths=source_relative:. \
		--go-http_out=paths=source_relative:. \
		payment/v1/*.proto
	cd backend/api && protoc --proto_path=. --proto_path=../third_party \
		--openapi_out=fq_schema_naming=true,default_response=false:. \
		payment/v1/*.proto

test:                            ## run backend tests
	cd backend && go test ./...

lint:                            ## run backend linters
	cd backend && go vet ./... && golangci-lint run ./... || true

run: backend                    ## run the server with the sample config
	cd backend && ./server -conf configs/config.yaml

docker:                          ## build the all-in-one image
	docker build -t payment-gateway:latest .

clean:
	rm -f backend/server backend/server.exe
	rm -rf frontend/dist checkout-widget/dist out
