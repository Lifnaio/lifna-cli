#!/bin/sh
# Install the lifna CLI from GitHub Releases.
#   curl -fsSL https://raw.githubusercontent.com/Lifnaio/lifna-cli/main/install.sh | sh
# Options (environment): LIFNA_VERSION=v0.1.0  LIFNA_INSTALL_DIR=/usr/local/bin
set -eu

repo="Lifnaio/lifna-cli"
version="${LIFNA_VERSION:-latest}"

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  darwin|linux) ;;
  *) echo "lifna: unsupported OS '$os'. On Windows, download the zip from https://github.com/$repo/releases" >&2; exit 1 ;;
esac

arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "lifna: unsupported architecture '$arch'" >&2; exit 1 ;;
esac

if [ "$version" = "latest" ]; then
  base="https://github.com/$repo/releases/latest/download"
else
  base="https://github.com/$repo/releases/download/$version"
fi
archive="lifna_${os}_${arch}.tar.gz"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Downloading $archive ($version)..."
curl -fsSL "$base/$archive" -o "$tmp/$archive"
curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt"

expected=$(grep " $archive\$" "$tmp/checksums.txt" | cut -d' ' -f1)
if command -v sha256sum >/dev/null 2>&1; then
  actual=$(sha256sum "$tmp/$archive" | cut -d' ' -f1)
else
  actual=$(shasum -a 256 "$tmp/$archive" | cut -d' ' -f1)
fi
if [ -z "$expected" ] || [ "$expected" != "$actual" ]; then
  echo "lifna: checksum mismatch for $archive; not installing." >&2
  exit 1
fi

tar -xzf "$tmp/$archive" -C "$tmp" lifna

dir="${LIFNA_INSTALL_DIR:-}"
if [ -z "$dir" ]; then
  if [ -w /usr/local/bin ]; then dir=/usr/local/bin; else dir="$HOME/.local/bin"; fi
fi
mkdir -p "$dir"
install -m 0755 "$tmp/lifna" "$dir/lifna"

echo "Installed lifna to $dir/lifna"
case ":$PATH:" in
  *":$dir:"*) ;;
  *) echo "Add $dir to your PATH, e.g.: echo 'export PATH=\"$dir:\$PATH\"' >> ~/.profile" ;;
esac
echo "Next: lifna login"
