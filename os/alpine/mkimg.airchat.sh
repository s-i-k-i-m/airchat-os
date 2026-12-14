profile_airchat() {
	profile_standard
	profile_abbrev="airchat"
	title="AirChatOS"
	desc="Turn any old laptop into a standalone Wi-Fi Access Point & Local Chat appliance."
	image_ext="iso"
	arch="x86 x86_64"
	hostname="airchatos"
	apkovl="genapkovl-airchat.sh"
	initfs_cmdline="modules=loop,squashfs,sd-mod,usb-storage"
	kernel_flavors="lts"
	apks="$apks
		acpid
		blkid
		busybox-openrc
		dnsmasq
		dosfstools
		e2fsprogs
		hostapd
		iptables
		iw
		util-linux-misc
	"

	# Keep section directory names short (<255 chars) while bundling Wi-Fi/NIC firmware
	# in compressed modloop-lts (so /lib/firmware mounts directly without filling tmpfs RAM).
	build_kernel() {
		local _flavor="$2" _modloopsign= _add
		shift 3
		local _pkgs="$@ linux-firmware-ath10k linux-firmware-ath9k_htc linux-firmware-brcm linux-firmware-intel linux-firmware-mediatek linux-firmware-other linux-firmware-rtlwifi linux-firmware-rtw88"
		if [ "$modloop_sign" = "yes" ]; then
			_modloopsign="--modloopsign --apk-pubkey $_abuild_pubkey"
		fi
		update-kernel \
			$_hostkeys \
			$_modloopsign \
			--media \
			--cache-dir "$APKROOT/etc/apk/cache" \
			--keys-dir "$APKROOT/etc/apk/keys" \
			--flavor "$_flavor" \
			--arch "$ARCH" \
			--package "$_pkgs" \
			--feature "$initfs_features" \
			--modloopfw "$modloopfw" \
			--repositories-file "$APKROOT/etc/apk/repositories" \
			"$DESTDIR"
		for _add in $boot_addons; do
			apk fetch --root "$APKROOT" --quiet --stdout $_add | tar -C "${DESTDIR}" -zx boot/
		done
	}

	section_kernels() {
		local _f _a _pkgs
		for _f in $kernel_flavors; do
			_pkgs="linux-$_f linux-firmware-none wireless-regdb $modloop_addons"
			for _a in $kernel_addons; do
				_pkgs="$_pkgs $_a-$_f"
			done
			local id=$( (echo "$initfs_features::$_hostkeys::wifi-fw-v2" ; apk fetch --root "$APKROOT" --simulate alpine-base $_pkgs | sort) | checksum)
			build_section kernel $ARCH $_f $id $_pkgs
		done
	}
}
