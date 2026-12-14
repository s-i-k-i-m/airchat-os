#!/bin/sh
set -e

TARGET="${1:-airchatos}"
SRC="${AIRCHAT_APKOVL:?AIRCHAT_APKOVL must point to compiled airchat.apkovl.tar.gz}"

if [ -d "$TARGET" ]; then
	cp -f "$SRC" "$TARGET/airchatos.apkovl.tar.gz"
else
	cp -f "$SRC" "./${TARGET}.apkovl.tar.gz"
fi
