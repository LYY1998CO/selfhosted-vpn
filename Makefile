APP := vpnctl
VERSION ?= 0.1.0
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: test vet build clean release

test:
	go test -v ./...

vet:
	go vet ./...

build:
	mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(APP) ./cmd/vpnctl

release:
	rm -rf dist && mkdir -p dist
	GOOS=linux   GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/$(APP)-$(VERSION)-linux-amd64 ./cmd/vpnctl
	GOOS=linux   GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/$(APP)-$(VERSION)-linux-arm64 ./cmd/vpnctl
	GOOS=darwin  GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/$(APP)-$(VERSION)-darwin-amd64 ./cmd/vpnctl
	GOOS=darwin  GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/$(APP)-$(VERSION)-darwin-arm64 ./cmd/vpnctl
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/$(APP)-$(VERSION)-windows-amd64.exe ./cmd/vpnctl
	cd dist && sha256sum * > checksums.txt

clean:
	rm -rf bin dist
