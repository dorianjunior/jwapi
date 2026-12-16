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

android:
	./dist/android/build-apk.sh

# Legacy cross-platform packaging targets. Not used by Docker.

linux-lorca:
	goprod -combo="linux/amd64;linux/arm;linux/arm64;linux/386" -binname="jwstudy-lorca" -tags="guilorca" -version="${VERSION}"

linux-browser:
	goprod -combo="linux/amd64;linux/arm;linux/arm64;linux/386" -binname="jwstudy-browser" -tags="guibrowser" -version="${VERSION}"

windows-lorca:
	goprod -combo="windows/amd64;windows/386" -binname="jwstudy-lorca" -tags="guilorca" -version="${VERSION}"

windows-browser:
	goprod -combo="windows/amd64;windows/386" -binname="jwstudy-browser" -tags="guibrowser" -version="${VERSION}"
