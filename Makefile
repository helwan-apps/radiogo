# Developer shortcuts. The real packaging recipe lives in PKGBUILD.
NAME    := radiogo
VERSION := $(shell sed -n 's/^pkgver=//p' PKGBUILD)
LDFLAGS := -X radiogo/internal/config.Version=$(VERSION)

.PHONY: build run test vet fmt dist pkg clean

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(NAME) ./cmd/$(NAME)

run:
	go run ./cmd/$(NAME)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

# Source tarball for makepkg (written next to PKGBUILD).
dist:
	tar -czf $(NAME)-$(VERSION).tar.gz \
		--transform 's,^,$(NAME)-$(VERSION)/,' \
		cmd internal web packaging go.mod LICENSE README.md

# Build an installable Arch package: pacman -U radiogo-*.pkg.tar.zst
pkg: dist
	makepkg -f

clean:
	rm -rf bin pkg src $(NAME)-*.tar.gz *.pkg.tar.*
