.PHONY: generate

generate:
	mkdir -p internal/api
	go tool oapi-codegen -config api/codegen.yaml api/openapi.yaml
