#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
arch=${1:-armhf}
version=${2:-0.1.0}
case "$version" in
  0.1.0) ;;
  *) echo "Update the version in the source and build script together." >&2; exit 1 ;;
esac
export CGO_ENABLED=0 GOOS=linux
case "$arch" in
  armhf) export GOARCH=arm GOARM=6 ;;
  arm64) export GOARCH=arm64 ;;
  amd64) export GOARCH=amd64 ;;
  *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
esac
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT HUP INT TERM
install -d "$root/DEBIAN" "$root/usr/bin" "$root/lib/systemd/system" "$root/etc/default" "$root/usr/share/doc/in.to-rpi-probe" dist
go build -mod=mod -trimpath -ldflags="-s -w" -o "$root/usr/bin/in.to-rpi-probe" .
install -m 0644 packaging/in.to-rpi-probe.service "$root/lib/systemd/system/"
install -m 0644 packaging/in.to-rpi-probe.default "$root/etc/default/in.to-rpi-probe"
install -m 0644 LICENSE "$root/usr/share/doc/in.to-rpi-probe/copyright"
cat > "$root/DEBIAN/control" <<CONTROL
Package: in.to-rpi-probe
Version: $version
Architecture: $arch
Maintainer: in.to contributors
Section: electronics
Priority: optional
Depends: systemd
Description: in.to MCP analog measurement probe
 Lightweight PCF8591 analog input MCP server.
CONTROL
printf '%s\n' /etc/default/in.to-rpi-probe > "$root/DEBIAN/conffiles"
cat > "$root/DEBIAN/postinst" <<'POSTINST'
#!/bin/sh
set -e
if [ -d /run/systemd/system ]; then
    systemctl daemon-reload
fi
# Installation never enables or starts the service.
POSTINST
cat > "$root/DEBIAN/prerm" <<'PRERM'
#!/bin/sh
set -e
if [ "$1" = remove ] && [ -d /run/systemd/system ]; then
    systemctl stop in.to-rpi-probe.service
    systemctl disable in.to-rpi-probe.service
fi
PRERM
cat > "$root/DEBIAN/postrm" <<'POSTRM'
#!/bin/sh
set -e
if [ -d /run/systemd/system ]; then
    systemctl daemon-reload
fi
POSTRM
chmod 0755 "$root/DEBIAN/postinst" "$root/DEBIAN/prerm" "$root/DEBIAN/postrm"
dpkg-deb --build --root-owner-group "$root" "dist/in.to-rpi-probe_${version}_${arch}.deb"
