#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:-0.1.0}"
ARCH="${2:-amd64}"

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="${ROOT_DIR}/dist"
STAGE_DIR="${DIST_DIR}/pkgroot/workstation-agent_${VERSION}_${ARCH}"
PACKAGE_PATH="${DIST_DIR}/workstation-agent_${VERSION}_${ARCH}.deb"

case "${ARCH}" in
  amd64) GO_ARCH="amd64" ;;
  arm64) GO_ARCH="arm64" ;;
  *)
    echo "unsupported architecture: ${ARCH}" >&2
    exit 1
    ;;
esac

command -v go >/dev/null 2>&1 || { echo "go is required" >&2; exit 1; }
command -v dpkg-deb >/dev/null 2>&1 || { echo "dpkg-deb is required" >&2; exit 1; }
command -v install >/dev/null 2>&1 || { echo "install is required" >&2; exit 1; }

rm -rf "${STAGE_DIR}" "${PACKAGE_PATH}"

install -d "${STAGE_DIR}/DEBIAN"
install -d "${STAGE_DIR}/usr/bin"
install -d "${STAGE_DIR}/usr/lib/systemd/system"
install -d "${STAGE_DIR}/etc/workstation-agent"
install -d "${STAGE_DIR}/usr/share/doc/workstation-agent"

sed \
  -e "s/__VERSION__/${VERSION}/g" \
  -e "s/__ARCH__/${ARCH}/g" \
  "${ROOT_DIR}/packaging/debian/DEBIAN/control.tmpl" > "${STAGE_DIR}/DEBIAN/control"

install -m 0644 "${ROOT_DIR}/packaging/debian/DEBIAN/conffiles" "${STAGE_DIR}/DEBIAN/conffiles"
install -m 0755 "${ROOT_DIR}/packaging/debian/DEBIAN/postinst" "${STAGE_DIR}/DEBIAN/postinst"
install -m 0755 "${ROOT_DIR}/packaging/debian/DEBIAN/prerm" "${STAGE_DIR}/DEBIAN/prerm"
install -m 0755 "${ROOT_DIR}/packaging/debian/DEBIAN/postrm" "${STAGE_DIR}/DEBIAN/postrm"

GOOS=linux GOARCH="${GO_ARCH}" go build -trimpath -ldflags="-s -w" -o "${STAGE_DIR}/usr/bin/workstation-agent" "${ROOT_DIR}/cmd/agent"

install -m 0644 "${ROOT_DIR}/configs/config.example.yaml" "${STAGE_DIR}/etc/workstation-agent/config.yaml"
install -m 0644 "${ROOT_DIR}/packaging/workstation-agent.service" "${STAGE_DIR}/usr/lib/systemd/system/workstation-agent.service"
install -m 0644 "${ROOT_DIR}/README.md" "${STAGE_DIR}/usr/share/doc/workstation-agent/README.md"

dpkg-deb --root-owner-group --build "${STAGE_DIR}" "${PACKAGE_PATH}"

echo "Built package: ${PACKAGE_PATH}"
