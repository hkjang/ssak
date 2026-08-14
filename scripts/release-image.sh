#!/usr/bin/env sh
set -eu

VERSION="${1:-}"
if [ -z "$VERSION" ]; then
  echo "usage: scripts/release-image.sh <version without v>" >&2
  exit 2
fi
case "$VERSION" in
  *[!0-9A-Za-z.-]*) echo "invalid version: $VERSION" >&2; exit 2 ;;
esac

IMAGE="ssak:v${VERSION}"
ARCHIVE="ssak-v${VERSION}.tar.gz"
docker build --build-arg "VERSION=${VERSION}" --tag "$IMAGE" .
docker save "$IMAGE" | gzip -9 > "$ARCHIVE"
echo "$ARCHIVE"
