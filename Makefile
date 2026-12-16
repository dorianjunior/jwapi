VERSION=2026.12.0
PREFIX ?= $(HOME)/.local
.PHONY: build test install up down android linux-lorca linux-browser windows-lorca windows-browser

build:
	mkdir -p build/bin
	go build -trimpath -tags sqlite_omit_load_extension -o build/bin/jwstudy .

test:
	go test -tags sqlite_omit_load_extension ./...
	go vet ./...

install:
	mkdir -p "$(PREFIX)/bin"
	go build -trimpath -tags guibrowser,sqlite_omit_load_extension -o "$(PREFIX)/bin/jwstudy" .

up:
	docker compose up -d --build --wait

down:
	docker compose down

# Legacy cross-platform packaging targets. Not used by Docker.
android:
	goprod -combo="android/386;android/amd64;android/arm;android/arm64;android/all" -tags="nogui" -shouldpkg=true -binname="jwstudy" -version="${VERSION}" -appurl="http://127.0.0.1:4365/"  -ldflags="-X main.dataDir=/data/data/x.x.jwstudy/ -X github.com/dorianjunior/jwapi/webui.SPort=4365"

linux-lorca:
	goprod -combo="linux/amd64;linux/arm;linux/arm64;linux/386" -binname="jwstudy-lorca" -tags="guilorca" -version="${VERSION}"

linux-browser:
	goprod -combo="linux/amd64;linux/arm;linux/arm64;linux/386" -binname="jwstudy-browser" -tags="guibrowser" -version="${VERSION}"

windows-lorca:
	goprod -combo="windows/amd64;windows/386" -binname="jwstudy-lorca" -tags="guilorca" -version="${VERSION}"

windows-browser:
	goprod -combo="windows/amd64;windows/386" -binname="jwstudy-browser" -tags="guibrowser" -version="${VERSION}"
