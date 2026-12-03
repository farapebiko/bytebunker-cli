#!/bin/sh
# Install the bytebunker CLI.
#
#   curl -fsSL https://raw.githubusercontent.com/farapebiko/bytebunker-cli/main/install.sh | sh
#
# Override with VERSION=v1.2.3 and INSTALL_DIR=/path.
set -eu

REPO="farapebiko/bytebunker-cli"
VERSION="${VERSION:-latest}"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  linux|darwin) ;;
  *) echo "install.sh: unsupported OS: $os" >&2; exit 1 ;;
esac

case $(uname -m) in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "install.sh: unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

if [ "$VERSION" = "latest" ]; then
  base="https://github.com/$REPO/releases/latest/download"
else
  base="https://github.com/$REPO/releases/download/$VERSION"
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The archive name carries the version, which "latest" does not give us, so
# resolve the tag from the redirect before downloading.
if [ "$VERSION" = "latest" ]; then
  VERSION=$(curl -fsSLI -o /dev/null -w '%{url_effective}' \
    "https://github.com/$REPO/releases/latest" | sed 's#.*/tag/##')
  base="https://github.com/$REPO/releases/download/$VERSION"
fi
number=${VERSION#v}

archive="bytebunker_${number}_${os}_${arch}.tar.gz"
echo "Downloading $archive"
curl -fsSL "$base/$archive" -o "$work/$archive"
curl -fsSL "$base/checksums.txt" -o "$work/checksums.txt"

echo "Verifying checksum"
if command -v sha256sum >/dev/null 2>&1; then
  (cd "$work" && sha256sum -c checksums.txt --ignore-missing)
elif command -v shasum >/dev/null 2>&1; then
  expected=$(grep " $archive\$" "$work/checksums.txt" | cut -d' ' -f1)
  actual=$(shasum -a 256 "$work/$archive" | cut -d' ' -f1)
  [ "$expected" = "$actual" ] || { echo "install.sh: checksum mismatch" >&2; exit 1; }
else
  echo "install.sh: no sha256 tool found; refusing to install unverified" >&2
  exit 1
fi

tar -xzf "$work/$archive" -C "$work"

if [ -w "$INSTALL_DIR" ]; then
  install -m 0755 "$work/bytebunker" "$INSTALL_DIR/bytebunker"
else
  sudo install -m 0755 "$work/bytebunker" "$INSTALL_DIR/bytebunker"
fi

echo "Installed $("$INSTALL_DIR/bytebunker" version) to $INSTALL_DIR/bytebunker"
