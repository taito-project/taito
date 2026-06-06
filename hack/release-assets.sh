#!/usr/bin/env bash
# Build taito release binaries and optional Linux packages.
# Usage: hack/release-assets.sh <version> [dist-dir]
set -euo pipefail

VERSION="${1:?version required (e.g. 0.34.1)}"
DIST="${2:-dist}"
VERSION="${VERSION#v}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
mkdir -p "${ROOT}/${DIST}"

LDFLAGS="-s -w -X github.com/taito-project/taito/cmd.Version=v${VERSION}"

build() {
  local os=$1 arch=$2 name=$3
  CGO_ENABLED=0 GOOS="${os}" GOARCH="${arch}" \
    go build -ldflags="${LDFLAGS}" -o "${ROOT}/${DIST}/${name}" "${ROOT}"
  chmod +x "${ROOT}/${DIST}/${name}"
}

build darwin arm64 taito-darwin-arm64
build darwin amd64 taito-darwin-amd64
build linux amd64 taito-linux-amd64
build linux arm64 taito-linux-arm64

if command -v nfpm >/dev/null 2>&1; then
  export VERSION
  for arch in amd64 arm64; do
    export NFPM_ARCH="${arch}"
    envsubst < "${ROOT}/packaging/nfpm.yaml" > "${ROOT}/packaging/nfpm-rendered.yaml"
    nfpm pkg --packager deb -f "${ROOT}/packaging/nfpm-rendered.yaml" --target "${ROOT}/${DIST}/"
    nfpm pkg --packager rpm -f "${ROOT}/packaging/nfpm-rendered.yaml" --target "${ROOT}/${DIST}/"
    nfpm pkg --packager apk -f "${ROOT}/packaging/nfpm-rendered.yaml" --target "${ROOT}/${DIST}/"
  done
  rm -f "${ROOT}/packaging/nfpm-rendered.yaml"
fi

(
  cd "${ROOT}/${DIST}"
  shopt -s nullglob
  sha256sum taito-* *.deb *.rpm *.apk 2>/dev/null | sort -k2 > checksums.txt
)

echo "release assets in ${ROOT}/${DIST}/"
