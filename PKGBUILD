# Maintainer: Your Name <you@example.com>
pkgname=radiogo
pkgver=1.0.0
pkgrel=1
pkgdesc='World radio player: browse thousands of stations by country (Go + web UI)'
arch=('x86_64' 'aarch64')
url='https://github.com/helwan-apps/radiogo'
license=('MIT')
depends=('glibc')
makedepends=('go')
optdepends=('chromium: open the player as a standalone app window'
            'xdg-utils: open the player in your default browser')
# Create the tarball with `make dist` (it is written next to this file).
source=("$pkgname-$pkgver.tar.gz")
sha256sums=('SKIP')

build() {
  cd "$pkgname-$pkgver"

  export CGO_CPPFLAGS="${CPPFLAGS}"
  export CGO_CFLAGS="${CFLAGS}"
  export CGO_CXXFLAGS="${CXXFLAGS}"
  export CGO_LDFLAGS="${LDFLAGS}"
  export GOFLAGS="-buildmode=pie -trimpath -mod=readonly -modcacherw"

  go build \
    -ldflags "-linkmode external -extldflags \"${LDFLAGS}\" -X radiogo/internal/config.Version=${pkgver}" \
    -o radiogo ./cmd/radiogo
}

check() {
  cd "$pkgname-$pkgver"
  go test ./...
}

package() {
  cd "$pkgname-$pkgver"

  install -Dm755 radiogo "$pkgdir/usr/bin/radiogo"
  install -Dm644 packaging/radiogo.desktop "$pkgdir/usr/share/applications/radiogo.desktop"
  install -Dm644 web/static/favicon.svg "$pkgdir/usr/share/icons/hicolor/scalable/apps/radiogo.svg"
  install -Dm644 LICENSE "$pkgdir/usr/share/licenses/$pkgname/LICENSE"
  install -Dm644 README.md "$pkgdir/usr/share/doc/$pkgname/README.md"
}
