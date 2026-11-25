install-requirements:
	curl -fsSL https://deno.land/install.sh | sh

make-server:
	go build -ldflags="-s -w" -trimpath -o bin/server ./cmd/server

.PHONY: build-web generate-static
build-web:
	@for archive in static/vendor/*.zip; do \
		[ -f "$$archive" ] || continue; \
		unzip -o "$$archive" -d static/vendor || exit $$?; \
	done
	tsc -p tsconfig.json
	go run ./cmd/static-generator

generate-static: build-web
