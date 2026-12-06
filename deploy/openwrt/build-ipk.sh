#!/bin/sh
set -eu

# 无 SDK 构建 OpenWrt 标准 .ipk 安装包（兼容 GNU tar 与 macOS BSD tar）
# 用法:
#   构建主程序包: ./deploy/openwrt/build-ipk.sh --version 2.26 --bin ./ange-panel --arch x86_64 --out ./release-dist
#   构建 LuCI 包: ./deploy/openwrt/build-ipk.sh --luci --version 2.26 --out ./release-dist

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
MODE="app"
VERSION=""
BIN_PATH=""
ARCH=""
OUT_DIR="."

usage() {
	cat <<'EOF'
Usage:
  build-ipk.sh --version <ver> --bin <binary> --arch <openwrt_arch> --out <dir>
  build-ipk.sh --luci --version <ver> --out <dir>
EOF
	exit 1
}

while [ $# -gt 0 ]; do
	case "$1" in
		--luci) MODE="luci"; shift ;;
		--version) VERSION="${2:-}"; shift 2 ;;
		--bin) BIN_PATH="${2:-}"; shift 2 ;;
		--arch) ARCH="${2:-}"; shift 2 ;;
		--out) OUT_DIR="${2:-}"; shift 2 ;;
		-h|--help) usage ;;
		*) echo "Unknown argument: $1" >&2; usage ;;
	esac
done

[ -n "$VERSION" ] || { echo "Error: --version is required" >&2; usage; }
VERSION="${VERSION#v}"
mkdir -p "$OUT_DIR"
OUT_DIR="$(CDPATH= cd -- "$OUT_DIR" && pwd)"

make_tar_gz() {
	src_dir="$1"
	out_file="$2"
	if tar --version 2>/dev/null | grep -qi "GNU tar"; then
		(cd "$src_dir" && tar --numeric-owner --owner=0 --group=0 -czf "$out_file" .)
	else
		(cd "$src_dir" && COPYFILE_DISABLE=1 tar --uid 0 --gid 0 -czf "$out_file" .)
	fi
}

make_outer_ipk() {
	stage_dir="$1"
	out_file="$2"
	if tar --version 2>/dev/null | grep -qi "GNU tar"; then
		(cd "$stage_dir" && tar --numeric-owner --owner=0 --group=0 -czf "$out_file" ./debian-binary ./data.tar.gz ./control.tar.gz)
	else
		(cd "$stage_dir" && COPYFILE_DISABLE=1 tar --uid 0 --gid 0 -czf "$out_file" ./debian-binary ./data.tar.gz ./control.tar.gz)
	fi
}

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/ange-ipk.XXXXXX")"
cleanup() {
	[ -n "${TMP_DIR:-}" ] && [ -d "$TMP_DIR" ] && find "$TMP_DIR" -depth -exec rm -f {} + 2>/dev/null || true
	[ -n "${TMP_DIR:-}" ] && [ -d "$TMP_DIR" ] && find "$TMP_DIR" -depth -type d -exec rmdir {} + 2>/dev/null || true
}
trap cleanup EXIT INT TERM

CTRL_DIR="${TMP_DIR}/control"
DATA_DIR="${TMP_DIR}/data"
STAGE_DIR="${TMP_DIR}/stage"
mkdir -p "$CTRL_DIR" "$DATA_DIR" "$STAGE_DIR"

printf '2.0\n' > "${STAGE_DIR}/debian-binary"

if [ "$MODE" = "app" ]; then
	[ -n "$BIN_PATH" ] && [ -f "$BIN_PATH" ] || { echo "Error: --bin file not found: ${BIN_PATH}" >&2; exit 1; }
	[ -n "$ARCH" ] || { echo "Error: --arch is required" >&2; exit 1; }

	mkdir -p "${DATA_DIR}/usr/bin" "${DATA_DIR}/etc/init.d" "${DATA_DIR}/etc/config"
	cp "$BIN_PATH" "${DATA_DIR}/usr/bin/ange-panel"
	chmod 0755 "${DATA_DIR}/usr/bin/ange-panel"

	cp "${SCRIPT_DIR}/ange-panel.init" "${DATA_DIR}/etc/init.d/ange-panel"
	chmod 0755 "${DATA_DIR}/etc/init.d/ange-panel"

	cp "${SCRIPT_DIR}/ange-panel.config" "${DATA_DIR}/etc/config/ange-panel"
	chmod 0644 "${DATA_DIR}/etc/config/ange-panel"

	INSTALLED_KB="$(du -sk "$DATA_DIR" | awk '{print $1}')"

	cat > "${CTRL_DIR}/control" <<EOF
Package: ange-panel
Version: ${VERSION}-1
Section: net
Architecture: ${ARCH}
Installed-Size: ${INSTALLED_KB}
Maintainer: AnGe-Panel <https://github.com/liandu2024/AnGe-Panel>
Description: Modern, lightweight website navigation & webpage bookmarks panel.
 Supports custom port, custom data directory, procd service management and UCI configuration.
EOF

	cat > "${CTRL_DIR}/conffiles" <<'EOF'
/etc/config/ange-panel
EOF

	cat > "${CTRL_DIR}/postinst" <<'EOF'
#!/bin/sh
[ -n "${IPKG_INSTROOT:-}" ] && exit 0
chmod 0755 /usr/bin/ange-panel /etc/init.d/ange-panel 2>/dev/null || true
/etc/init.d/ange-panel enable 2>/dev/null || true
/etc/init.d/ange-panel restart 2>/dev/null || true
exit 0
EOF
	chmod 0755 "${CTRL_DIR}/postinst"

	cat > "${CTRL_DIR}/prerm" <<'EOF'
#!/bin/sh
[ -n "${IPKG_INSTROOT:-}" ] && exit 0
/etc/init.d/ange-panel stop 2>/dev/null || true
/etc/init.d/ange-panel disable 2>/dev/null || true
exit 0
EOF
	chmod 0755 "${CTRL_DIR}/prerm"

	make_tar_gz "$DATA_DIR" "${STAGE_DIR}/data.tar.gz"
	make_tar_gz "$CTRL_DIR" "${STAGE_DIR}/control.tar.gz"

	OUT_FILE="${OUT_DIR}/ange-panel_${VERSION}_${ARCH}.ipk"
	make_outer_ipk "$STAGE_DIR" "$OUT_FILE"
	echo "Built: ${OUT_FILE}"
else
	LUCI_SRC="${SCRIPT_DIR}/luci"
	mkdir -p "${DATA_DIR}/www/luci-static/resources/view" \
		"${DATA_DIR}/usr/share/luci/menu.d" \
		"${DATA_DIR}/usr/share/rpcd/acl.d"

	cp "${LUCI_SRC}/htdocs/luci-static/resources/view/ange-panel.js" \
		"${DATA_DIR}/www/luci-static/resources/view/ange-panel.js"
	chmod 0644 "${DATA_DIR}/www/luci-static/resources/view/ange-panel.js"

	cp "${LUCI_SRC}/root/usr/share/luci/menu.d/luci-app-ange-panel.json" \
		"${DATA_DIR}/usr/share/luci/menu.d/luci-app-ange-panel.json"
	chmod 0644 "${DATA_DIR}/usr/share/luci/menu.d/luci-app-ange-panel.json"

	cp "${LUCI_SRC}/root/usr/share/rpcd/acl.d/luci-app-ange-panel.json" \
		"${DATA_DIR}/usr/share/rpcd/acl.d/luci-app-ange-panel.json"
	chmod 0644 "${DATA_DIR}/usr/share/rpcd/acl.d/luci-app-ange-panel.json"

	INSTALLED_KB="$(du -sk "$DATA_DIR" | awk '{print $1}')"

	cat > "${CTRL_DIR}/control" <<EOF
Package: luci-app-ange-panel
Version: ${VERSION}-1
Depends: luci-base
Section: luci
Architecture: all
Installed-Size: ${INSTALLED_KB}
Maintainer: AnGe-Panel <https://github.com/liandu2024/AnGe-Panel>
Description: LuCI web interface for AnGe-Panel (custom port, data dir & service control).
EOF

	cat > "${CTRL_DIR}/postinst" <<'EOF'
#!/bin/sh
[ -n "${IPKG_INSTROOT:-}" ] && exit 0
rm -f /tmp/luci-indexcache /tmp/luci-indexcache.*.json 2>/dev/null || true
if [ -d /tmp/luci-modulecache ]; then
	find /tmp/luci-modulecache -type f -exec rm -f {} + 2>/dev/null || true
fi
/etc/init.d/rpcd reload 2>/dev/null || true
exit 0
EOF
	chmod 0755 "${CTRL_DIR}/postinst"

	cat > "${CTRL_DIR}/postrm" <<'EOF'
#!/bin/sh
[ -n "${IPKG_INSTROOT:-}" ] && exit 0
rm -f /tmp/luci-indexcache /tmp/luci-indexcache.*.json 2>/dev/null || true
if [ -d /tmp/luci-modulecache ]; then
	find /tmp/luci-modulecache -type f -exec rm -f {} + 2>/dev/null || true
fi
/etc/init.d/rpcd reload 2>/dev/null || true
exit 0
EOF
	chmod 0755 "${CTRL_DIR}/postrm"

	make_tar_gz "$DATA_DIR" "${STAGE_DIR}/data.tar.gz"
	make_tar_gz "$CTRL_DIR" "${STAGE_DIR}/control.tar.gz"

	OUT_FILE="${OUT_DIR}/luci-app-ange-panel_${VERSION}_all.ipk"
	make_outer_ipk "$STAGE_DIR" "$OUT_FILE"
	echo "Built: ${OUT_FILE}"
fi
