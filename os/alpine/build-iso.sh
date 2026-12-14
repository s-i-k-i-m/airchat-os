#!/bin/sh
# Builds bootable AirChatOS ISO images (x86_64 and/or x86) on an Alpine Linux host/container.
set -eu

ROOT_DIR="$(cd "$(dirname "$0")/../.." && pwd)"
DIST_DIR="${DIST_DIR:-$ROOT_DIR/dist}"
if [ -z "${ALPINE_VER:-}" ]; then
    if [ -r /etc/alpine-release ]; then
        ALPINE_VER="v$(cut -d. -f1,2 /etc/alpine-release)"
    else
        ALPINE_VER="v3.24"
    fi
fi
TARGET_ARCH="${1:-all}"
WORK_DIR="${WORK_DIR:-/tmp/airchat-iso-build}"

mkdir -p "$DIST_DIR" "$WORK_DIR"

RUN_AS_USER=""
KEY_HOME="${HOME:-/root}"
if [ "$(id -u)" -eq 0 ]; then
    if ! id builder >/dev/null 2>&1; then
        adduser -D builder
    fi
    addgroup builder abuild 2>/dev/null || true
    RUN_AS_USER="builder"
    KEY_HOME="/home/builder"
fi

# Ensure abuild signing keys exist for mkimage.sh modloop & APKINDEX signing
if [ -z "${PACKAGER_PRIVKEY:-}" ]; then
    KEY_DIR="$KEY_HOME/.abuild"
    EXISTING_KEY=$(ls "$KEY_DIR"/*.rsa 2>/dev/null | head -n1 || true)
    if [ -z "$EXISTING_KEY" ]; then
        mkdir -p "$KEY_DIR"
        if [ -n "$RUN_AS_USER" ]; then
            chown -R "$RUN_AS_USER:$RUN_AS_USER" "$KEY_DIR"
            su -s /bin/sh "$RUN_AS_USER" -c "HOME='$KEY_HOME' abuild-keygen -a -n"
        else
            abuild-keygen -a -n
        fi
        EXISTING_KEY=$(ls "$KEY_DIR"/*.rsa 2>/dev/null | head -n1)
    fi
    cp -f "$KEY_DIR"/*.rsa.pub /etc/apk/keys/ 2>/dev/null || true
    export PACKAGER_PRIVKEY="$EXISTING_KEY"
    export PACKAGER_PUBKEY="${EXISTING_KEY}.pub"
fi

build_arch() {
    local alpine_arch="$1"
    local go_arch="$2"

    echo "==> Cross-compiling AirChatOS binaries for linux/$go_arch..."
    cd "$ROOT_DIR"
    local go386=""
    if [ "$go_arch" = "386" ]; then
        go386="softfloat"
    fi
    CGO_ENABLED=0 GOOS=linux GOARCH="$go_arch" GO386="$go386" go build -trimpath -ldflags="-s -w" -o "$WORK_DIR/airchatd-$alpine_arch" ./cmd/airchatd
    CGO_ENABLED=0 GOOS=linux GOARCH="$go_arch" GO386="$go386" go build -trimpath -ldflags="-s -w" -o "$WORK_DIR/airchat-tui-$alpine_arch" ./cmd/airchat-tui

    local apkovl_file="$WORK_DIR/airchat-$alpine_arch.apkovl.tar.gz"
    echo "==> Packaging overlay $apkovl_file..."
    go run ./cmd/mkapkovl \
        -overlay "$ROOT_DIR/os/alpine/overlay" \
        -airchatd "$WORK_DIR/airchatd-$alpine_arch" \
        -tui "$WORK_DIR/airchat-tui-$alpine_arch" \
        -out "$apkovl_file"

    if [ ! -d "$WORK_DIR/aports" ]; then
        echo "==> Cloning Alpine aports ($ALPINE_VER)..."
        git clone --depth=1 --branch "${ALPINE_VER#v}-stable" \
            https://gitlab.alpinelinux.org/alpine/aports.git "$WORK_DIR/aports" || \
        git clone --depth=1 \
            https://gitlab.alpinelinux.org/alpine/aports.git "$WORK_DIR/aports"
    fi

    cp -f "$ROOT_DIR/os/alpine/mkimg.airchat.sh" "$WORK_DIR/aports/scripts/mkimg.airchat.sh"
    cp -f "$ROOT_DIR/os/alpine/genapkovl-airchat.sh" "$WORK_DIR/aports/scripts/genapkovl-airchat.sh"
    chmod +x "$WORK_DIR/aports/scripts/genapkovl-airchat.sh"

    local out_stage="$WORK_DIR/out-$alpine_arch"
    # Clean stale partial apkroot if an earlier aborted run left it without a db
    if [ -d "$WORK_DIR/work-$alpine_arch/apkroot-$alpine_arch" ] && \
       [ ! -e "$WORK_DIR/work-$alpine_arch/apkroot-$alpine_arch/lib/apk/db/installed" ] && \
       [ ! -e "$WORK_DIR/work-$alpine_arch/apkroot-$alpine_arch/var/lib/apk/installed" ]; then
        rm -rf "$WORK_DIR/work-$alpine_arch/apkroot-$alpine_arch"
    fi
    mkdir -p "$out_stage" "$WORK_DIR/work-$alpine_arch"
    if [ -n "$RUN_AS_USER" ]; then
        chown -R "$RUN_AS_USER:$RUN_AS_USER" "$WORK_DIR"
    fi

    echo "==> Building bootable ISO for $alpine_arch (Alpine $ALPINE_VER)..."
    local mk_cmd="cd '$WORK_DIR/aports/scripts' && \
        AIRCHAT_APKOVL='$apkovl_file' \
        PACKAGER_PRIVKEY='$PACKAGER_PRIVKEY' \
        PACKAGER_PUBKEY='$PACKAGER_PUBKEY' \
        sh mkimage.sh \
            --tag '1.0' \
            --outdir '$out_stage' \
            --workdir '$WORK_DIR/work-$alpine_arch' \
            --arch '$alpine_arch' \
            --hostkeys \
            --repository 'https://dl-cdn.alpinelinux.org/alpine/${ALPINE_VER}/main' \
            --repository 'https://dl-cdn.alpinelinux.org/alpine/${ALPINE_VER}/community' \
            --profile airchat"

    if [ -n "$RUN_AS_USER" ]; then
        su -s /bin/sh "$RUN_AS_USER" -c "HOME='$KEY_HOME' $mk_cmd"
    else
        sh -c "$mk_cmd"
    fi

    cp -f "$out_stage"/*.iso "$DIST_DIR/"
    rm -rf "$out_stage" "$WORK_DIR/work-$alpine_arch" "$WORK_DIR/airchatd-$alpine_arch" "$WORK_DIR/airchat-tui-$alpine_arch" "$apkovl_file"
    echo "==> Done! Built ISO(s) in $DIST_DIR:"
    ls -lh "$DIST_DIR"/*.iso
}

case "$TARGET_ARCH" in
    x86_64|amd64)
        build_arch x86_64 amd64
        ;;
    x86|386|i686)
        build_arch x86 386
        ;;
    all)
        build_arch x86_64 amd64
        build_arch x86 386
        ;;
    *)
        echo "Usage: $0 [x86_64|x86|all]"
        exit 1
        ;;
esac
