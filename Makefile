install-requirements:
	curl -fsSL https://deno.land/install.sh | sh

make-server:
	go build -ldflags="-s -w" -trimpath -o bin/server ./cmd/server
