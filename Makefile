.PHONY: dev web build test lint docker image-archive

VERSION ?= 0.1.0
IMAGE ?= ssak:v$(VERSION)

web:
	cd web && npm ci && npm run build

build: web
	mkdir -p bin
	go build -trimpath -ldflags "-s -w -X github.com/hkjang/ssak/internal/version.Value=$(VERSION)" -o bin/ssak ./cmd/ssak

test:
	go test ./...
	cd web && npm test -- --run

lint:
	go vet ./...
	cd web && npm run lint

docker:
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE) .

image-archive: docker
	docker save $(IMAGE) | gzip -9 > ssak-v$(VERSION).tar.gz
