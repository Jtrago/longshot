#!/bin/sh
# Install Longshot Shell (public preview) into ${PREFIX:-$HOME/.local/bin}/longshot-shell.
# Uses a prebuilt binary from ./bin when one exists for this CPU, otherwise
# builds from source with Go (standard library only, works offline).
set -eu

NAME=longshot-shell
PREFIX="${PREFIX:-$HOME/.local/bin}"
HERE="$(cd "$(dirname "$0")" && pwd)"

case "$(uname -m)" in
  x86_64|amd64)  ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "install.sh: unsupported CPU '$(uname -m)' (need x86_64 or aarch64)" >&2; exit 1 ;;
esac
if [ "$(uname -s)" != "Linux" ]; then
  echo "install.sh: prebuilt binaries are Linux-only; will try building from source" >&2
  PREBUILT=""
else
  PREBUILT="$HERE/bin/$NAME-linux-$ARCH"
fi

SRC=""
if [ -n "$PREBUILT" ] && [ -x "$PREBUILT" ]; then
  SRC="$PREBUILT"
  echo "Using prebuilt binary: bin/$NAME-linux-$ARCH"
elif command -v go >/dev/null 2>&1 && [ -f "$HERE/go.mod" ]; then
  echo "No prebuilt binary for linux/$ARCH; building from source with $(go version | cut -d' ' -f3)..."
  mkdir -p "$HERE/bin"
  SRC="$HERE/bin/$NAME"
  (cd "$HERE" && CGO_ENABLED=0 go build -trimpath -buildvcs=false \
      -ldflags "-s -w" -o "$SRC" ./cmd/$NAME)
else
  echo "install.sh: no prebuilt binary for linux/$ARCH and Go is not installed." >&2
  echo "            Install Go (https://go.dev/dl) or run 'make build-all' elsewhere." >&2
  exit 1
fi

mkdir -p "$PREFIX"
DEST="$PREFIX/$NAME"
cp "$SRC" "$DEST.tmp.$$"
chmod 0755 "$DEST.tmp.$$"
mv -f "$DEST.tmp.$$" "$DEST"

echo "Installed: $DEST"
if ! "$DEST" --version; then
  echo "install.sh: installed binary failed to run" >&2
  exit 1
fi

case ":$PATH:" in
  *":$PREFIX:"*) ;;
  *) echo "Note: $PREFIX is not on your PATH. Add it, e.g.:  export PATH=\"$PREFIX:\$PATH\"" ;;
esac
echo "Try it:  $NAME --demo --once"
