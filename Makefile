CLI := vpnctl
DESKTOP := vpn-desktop
VERSION ?= 0.2.0
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: test vet build build-desktop clean release

test:
	go test -v ./...

vet:
	go vet ./...

build:
	mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(CLI) ./cmd/vpnctl
	go build -ldflags "$(LDFLAGS)" -o bin/$(DESKTOP) ./cmd/vpn-desktop

build-desktop:
	mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(DESKTOP) ./cmd/vpn-desktop

release:
	rm -rf dist && mkdir -p dist
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/$(DESKTOP)-$(VERSION)-windows-amd64.exe ./cmd/vpn-desktop
	GOOS=linux   GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/$(DESKTOP)-$(VERSION)-linux-amd64 ./cmd/vpn-desktop
	GOOS=linux   GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/$(DESKTOP)-$(VERSION)-linux-arm64 ./cmd/vpn-desktop
	GOOS=darwin  GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/$(DESKTOP)-$(VERSION)-darwin-amd64 ./cmd/vpn-desktop
	GOOS=darwin  GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/$(DESKTOP)-$(VERSION)-darwin-arm64 ./cmd/vpn-desktop
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/$(CLI)-$(VERSION)-windows-amd64.exe ./cmd/vpnctl
	GOOS=linux   GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/$(CLI)-$(VERSION)-linux-amd64 ./cmd/vpnctl
	GOOS=linux   GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/$(CLI)-$(VERSION)-linux-arm64 ./cmd/vpnctl
	GOOS=darwin  GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/$(CLI)-$(VERSION)-darwin-amd64 ./cmd/vpnctl
	GOOS=darwin  GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/$(CLI)-$(VERSION)-darwin-arm64 ./cmd/vpnctl
	cd dist && sha256sum * > checksums.txt

clean:
	rm -rf bin dist
