FROM alpine:3.21

RUN apk add --no-cache \
    alpine-sdk \
    alpine-conf \
    apk-tools \
    busybox \
    dosfstools \
    e2fsprogs \
    git \
    go \
    grub \
    grub-efi \
    mtools \
    squashfs-tools \
    syslinux \
    xorriso

WORKDIR /src
ENTRYPOINT ["/bin/sh", "/src/os/alpine/build-iso.sh"]
CMD ["all"]
