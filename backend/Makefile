# Путь к файлу линтера
LINT_CONFIG := .golangci.yaml

lint:
	golangci-lint run --config=$(LINT_CONFIG)

run:
	go run ./cmd/rek-procurement/main.go ./cmd/rek-procurement/setup_flag.go --config ./configs/config.yaml --env .env

# Пути
LOCAL_BIN := $(CURDIR)/bin
VENDOR_DIR         := $(CURDIR)/vendor-proto
PROTO_TMPL_DIR     := $(VENDOR_DIR)/protobuf
TYPE_TMPL_DIR      := $(VENDOR_DIR)/googleapis
OPENAPI_TMPL_DIR   := $(VENDOR_DIR)/grpc-gateway
VALIDATE_TMP       := $(OPENAPI_TMPL_DIR)/protoc-gen-validate-temp

.PHONY: .bin-deps fetch-protobuf fetch-google-type fetch-openapiv2-options fetch-google-api fetch-validate .vendor-proto

.bin-deps: export GOBIN := $(LOCAL_BIN)
.bin-deps: export PROTOC_VERSION := protoc-31.1-osx-aarch_64
.bin-deps:
	$(info Installing binary dependencies...)
	rm -f $(LOCAL_BIN)/protoc
	rm -rf $(LOCAL_BIN)/include
	rm -f $(PROTOC_VERSION).zip
	curl -LO https://github.com/protocolbuffers/protobuf/releases/download/v31.1/$(PROTOC_VERSION).zip && \
	unzip -o $(PROTOC_VERSION).zip -d $(LOCAL_BIN) && \
	rm $(PROTOC_VERSION).zip
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest && \
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest && \
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest && \
	go install github.com/envoyproxy/protoc-gen-validate@latest

fetch-protobuf:
	rm -rf $(PROTO_TMPL_DIR)
	git clone -b main --single-branch -n --depth=1 --filter=tree:0 \
		https://github.com/protocolbuffers/protobuf $(PROTO_TMPL_DIR) && \
	cd $(PROTO_TMPL_DIR) && \
	git sparse-checkout set --no-cone src/google/protobuf && \
	git checkout
	rm -rf $(VENDOR_DIR)/google/protobuf && \
	mkdir -p $(VENDOR_DIR)/google && \
	mv $(PROTO_TMPL_DIR)/src/google/protobuf $(VENDOR_DIR)/google && \
	rm -rf $(PROTO_TMPL_DIR)

fetch-google-type:
	rm -rf $(TYPE_TMPL_DIR)
	git clone -b master --single-branch -n --depth=1 --filter=tree:0 \
		https://github.com/googleapis/googleapis $(TYPE_TMPL_DIR) && \
	cd $(TYPE_TMPL_DIR) && \
	git sparse-checkout init --cone && \
	git sparse-checkout set google/type && \
	git checkout
	rm -rf $(VENDOR_DIR)/google/type && mkdir -p $(VENDOR_DIR)/google && \
	mv $(TYPE_TMPL_DIR)/google/type $(VENDOR_DIR)/google && \
	rm -rf $(TYPE_TMPL_DIR)

fetch-openapiv2-options:
	rm -rf $(OPENAPI_TMPL_DIR)
	git clone -b main --single-branch -n --depth=1 --filter=tree:0 \
		https://github.com/grpc-ecosystem/grpc-gateway $(OPENAPI_TMPL_DIR) && \
	cd $(OPENAPI_TMPL_DIR) && \
	git sparse-checkout init --cone && \
	git sparse-checkout set protoc-gen-openapiv2/options && \
	git checkout
	rm -rf $(VENDOR_DIR)/protoc-gen-openapiv2 && mkdir -p $(VENDOR_DIR)/protoc-gen-openapiv2 && \
	mv $(OPENAPI_TMPL_DIR)/protoc-gen-openapiv2/options $(VENDOR_DIR)/protoc-gen-openapiv2/ && \
	rm -rf $(OPENAPI_TMPL_DIR)

fetch-google-api:
	rm -rf $(VENDOR_DIR)/google/api
	git clone -b master --single-branch -n --depth=1 --filter=tree:0 \
		https://github.com/googleapis/googleapis fetch-googleapi-temp && \
	cd fetch-googleapi-temp && \
	git sparse-checkout init --cone && \
	git sparse-checkout set google/api && \
	git checkout && \
	rm -rf $(VENDOR_DIR)/google/api && mkdir -p $(VENDOR_DIR)/google && \
	mv google/api $(VENDOR_DIR)/google/ && cd .. && rm -rf fetch-googleapi-temp

fetch-validate:
	rm -rf $(VALIDATE_TMP)
	git clone -b v0.6.0 --single-branch -n --depth=1 --filter=tree:0 \
		https://github.com/envoyproxy/protoc-gen-validate.git $(VALIDATE_TMP) && \
	cd $(VALIDATE_TMP) && \
	git sparse-checkout init --cone && \
	git sparse-checkout set validate && \
	git checkout
	rm -rf $(VENDOR_DIR)/validate && mkdir -p $(VENDOR_DIR) && \
	mv $(VALIDATE_TMP)/validate $(VENDOR_DIR)/ && rm -rf $(VALIDATE_TMP)

.vendor-proto: fetch-protobuf fetch-google-type fetch-openapiv2-options fetch-google-api fetch-validate
	@echo "✅ All vendor protos are up to date"

PROTO_PATH := $(CURDIR)/api/proto
API_OUT_PATH := $(CURDIR)/internal/pb/rek_procurement
SWAGGER_OUT_PATH := $(CURDIR)/api/swagger

PROTO_FILES        := $(shell find $(PROTO_PATH) -type f -name "*.proto" | sed 's|$(PROTO_PATH)/||')
SERVICE_PROTO_FILES := $(shell find $(PROTO_PATH) -type f -name "*_service.proto" | sed 's|$(PROTO_PATH)/||')
OPENAPI_ROOT_PROTO := $(PROTO_PATH)/_openapi/openapi_root.proto

.PHONY: .protoc-generate gen
# protoc из .bin-deps лежит в bin/bin/
export PATH := $(LOCAL_BIN)/bin:$(LOCAL_BIN):$(PATH)

.protoc-generate: .bin-deps .vendor-proto
	mkdir -p $(API_OUT_PATH) $(SWAGGER_OUT_PATH)
	protoc -I $(VENDOR_DIR) -I $(PROTO_PATH) \
	  --plugin=protoc-gen-go=$(LOCAL_BIN)/protoc-gen-go \
	  --go_out=$(API_OUT_PATH) --go_opt=paths=source_relative $(PROTO_FILES)
	protoc -I $(VENDOR_DIR) -I $(PROTO_PATH) \
	  --plugin=protoc-gen-go-grpc=$(LOCAL_BIN)/protoc-gen-go-grpc \
	  --go-grpc_out=$(API_OUT_PATH) --go-grpc_opt=paths=source_relative $(SERVICE_PROTO_FILES)
	protoc -I $(VENDOR_DIR) -I $(PROTO_PATH) \
	  --plugin=protoc-gen-grpc-gateway=$(LOCAL_BIN)/protoc-gen-grpc-gateway \
	  --grpc-gateway_out=$(API_OUT_PATH) --grpc-gateway_opt paths=source_relative \
	  --grpc-gateway_opt logtostderr=true --grpc-gateway_opt generate_unbound_methods=true \
	  $(SERVICE_PROTO_FILES)
	protoc -I $(VENDOR_DIR) -I $(PROTO_PATH) \
	  --plugin=protoc-gen-openapiv2=$(LOCAL_BIN)/protoc-gen-openapiv2 \
	  --openapiv2_out=$(SWAGGER_OUT_PATH) \
	  --openapiv2_opt logtostderr=true --openapiv2_opt allow_merge=true \
	  --openapiv2_opt merge_file_name=apidocs --openapiv2_opt json_names_for_fields=true \
	  --openapiv2_opt generate_unbound_methods=true \
	  $(OPENAPI_ROOT_PROTO) $(SERVICE_PROTO_FILES)
	protoc -I $(VENDOR_DIR) -I $(PROTO_PATH) \
	  --plugin=protoc-gen-validate=$(LOCAL_BIN)/protoc-gen-validate \
	  --validate_out="lang=go,paths=source_relative:$(API_OUT_PATH)" \
	  $(PROTO_FILES) $(SERVICE_PROTO_FILES)
	go mod tidy

gen:
	mkdir -p $(API_OUT_PATH) $(SWAGGER_OUT_PATH)
	protoc -I $(VENDOR_DIR) -I $(PROTO_PATH) \
	  --plugin=protoc-gen-go=$(LOCAL_BIN)/protoc-gen-go \
	  --go_out=$(API_OUT_PATH) --go_opt=paths=source_relative $(PROTO_FILES)
	protoc -I $(VENDOR_DIR) -I $(PROTO_PATH) \
	  --plugin=protoc-gen-go-grpc=$(LOCAL_BIN)/protoc-gen-go-grpc \
	  --go-grpc_out=$(API_OUT_PATH) --go-grpc_opt=paths=source_relative $(SERVICE_PROTO_FILES)
	protoc -I $(VENDOR_DIR) -I $(PROTO_PATH) \
	  --plugin=protoc-gen-grpc-gateway=$(LOCAL_BIN)/protoc-gen-grpc-gateway \
	  --grpc-gateway_out=$(API_OUT_PATH) --grpc-gateway_opt paths=source_relative \
	  --grpc-gateway_opt logtostderr=true --grpc-gateway_opt generate_unbound_methods=true \
	  $(SERVICE_PROTO_FILES)
	protoc -I $(VENDOR_DIR) -I $(PROTO_PATH) \
	  --plugin=protoc-gen-openapiv2=$(LOCAL_BIN)/protoc-gen-openapiv2 \
	  --openapiv2_out=$(SWAGGER_OUT_PATH) \
	  --openapiv2_opt logtostderr=true --openapiv2_opt allow_merge=true \
	  --openapiv2_opt merge_file_name=apidocs --openapiv2_opt json_names_for_fields=true \
	  --openapiv2_opt generate_unbound_methods=true \
	  $(OPENAPI_ROOT_PROTO) $(SERVICE_PROTO_FILES)
	protoc -I $(VENDOR_DIR) -I $(PROTO_PATH) \
	  --plugin=protoc-gen-validate=$(LOCAL_BIN)/protoc-gen-validate \
	  --validate_out="lang=go,paths=source_relative:$(API_OUT_PATH)" \
	  $(PROTO_FILES) $(SERVICE_PROTO_FILES)
	go mod tidy

# БД: скопируйте .env.example в .env и при необходимости задайте PG_*
-include .env
PG_USER ?= rek
PG_PASSWORD ?= rek
PG_HOST ?= localhost
PG_PORT ?= 5432
PG_DATABASE ?= rek_procurement

DATABASE_DSN ?= postgres://$(PG_USER):$(PG_PASSWORD)@$(PG_HOST):$(PG_PORT)/$(PG_DATABASE)?sslmode=disable
GOOSE_BIN := $(shell go env GOPATH)/bin/goose

.PHONY: install-goose up down reset status create
install-goose:
	go install github.com/pressly/goose/v3/cmd/goose@latest

up:
	$(GOOSE_BIN) -dir migrations postgres "$(DATABASE_DSN)" up

down:
	$(GOOSE_BIN) -dir migrations postgres "$(DATABASE_DSN)" down

reset:
	$(GOOSE_BIN) -dir migrations postgres "$(DATABASE_DSN)" reset

status:
	$(GOOSE_BIN) -dir migrations postgres "$(DATABASE_DSN)" status

create:
	$(GOOSE_BIN) -dir migrations create $(NAME) sql

.PHONY: docker-up docker-down wait-db docker-migrations start-app
docker-up:
	docker compose up -d

docker-down:
	docker compose down -v

wait-db:
	@echo "Ожидание PostgreSQL на $(PG_HOST):$(PG_PORT)..."
	@until pg_isready -h $(PG_HOST) -p $(PG_PORT) -U $(PG_USER) >/dev/null 2>&1; do \
	    printf "."; sleep 1; \
	done
	@echo ""
	@echo "БД готова."

docker-migrations: docker-up wait-db
	$(GOOSE_BIN) -dir migrations postgres "$(DATABASE_DSN)" up

start-app: docker-migrations
	go run ./cmd/rek-procurement/main.go ./cmd/rek-procurement/setup_flag.go --config ./configs/config.yaml --env .env

.PHONY: seed-admin
seed-admin:
	go run ./cmd/seed-admin/main.go --config ./configs --env .env

.PHONY: tests
tests:
	go test -v -count=1 ./...

.PHONY: mocks
mocks:
	PATH="$$(go env GOPATH)/bin:$$PATH" go generate ./internal/usecase/auth/mocks/... ./internal/usecase/adminuser/mocks/... ./internal/usecase/catalog/mocks/... ./internal/usecase/audit/mocks/... ./internal/pkg/jwt/mocks/... ./internal/pkg/password/mocks/... ./internal/pkg/txmanager/mocks/...
