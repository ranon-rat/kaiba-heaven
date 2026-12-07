install-requirements:
	curl -fsSL https://deno.land/install.sh | sh
	pnpm install --frozen-lockfile

make-server:
	go build -ldflags="-s -w" -trimpath -o bin/server ./cmd/server

.PHONY: build-web generate-static vendor-noble
# Copies the ES modules of @noble/post-quantum (and the @noble packages it
# imports) to static/vendor/noble. layout.html maps them with an import map.
vendor-noble:
	@pq=$$(readlink -f node_modules/@noble/post-quantum) || exit 1; \
	rm -rf static/vendor/noble; \
	for pkg in post-quantum hashes curves; do \
		src=$$(readlink -f "$$pq/../$$pkg") || exit 1; \
		(cd "$$src" && find . -name '*.js' -not -path './src/*' -exec install -D -m 644 {} "$(CURDIR)/static/vendor/noble/$$pkg/{}" \;) || exit 1; \
	done

build-web: vendor-noble
	@for archive in static/vendor/*.zip; do \
		[ -f "$$archive" ] || continue; \
		unzip -o "$$archive" -d static/vendor || exit $$?; \
	done
	tsc -p tsconfig.json
	go run ./cmd/static-generator

generate-static: build-web
