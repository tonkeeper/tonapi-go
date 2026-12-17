OGEN := go run github.com/ogen-go/ogen/cmd/ogen
SPEC := api/openapi.yml
SPEC_URL := https://tonapi.io/v2/openapi.yml

.PHONY: fetch-openapi patch-openapi generate-client verify-generated test

# Replaces the spec with the one tonapi.io serves; run generate-client after.
fetch-openapi:
	curl -sSfL -o $(SPEC).tmp $(SPEC_URL) && mv $(SPEC).tmp $(SPEC) || { rm -f $(SPEC).tmp; exit 1; }

patch-openapi:
	./scripts/patch-openapi.sh $(SPEC)

generate-client: patch-openapi
	$(OGEN) -clean -config .ogen.yml -package tonapi -target . $(SPEC)

# CI guard, regenerates in place so run it on a clean tree.
verify-generated: generate-client
	git diff --exit-code -- $(SPEC) '*_gen.go'

test:
	go test ./...
