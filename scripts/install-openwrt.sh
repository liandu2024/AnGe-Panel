#!/bin/sh
set -eu

# AnGe-Panel OpenWrt 一键安装 / 升级 / 修改端口 / 卸载脚本
# 兼容 OpenWrt 21.02–24.10+ / Snapshot (opkg & apk) / ImmortalWrt / iStoreOS
# 严格 POSIX sh，适配 BusyBox ash，默认使用内存系统日志 (logread) 避免磨损路由器 Flash
# 用法示例:
#   sh install-openwrt.sh
#   curl -fsSL https://panel.angeworld.cc/dl/install-openwrt.sh | sh   # 国内直连 GitHub 不畅时的官方备用入口
#   sh install-openwrt.sh --port 8080 --data-dir /etc/ange-panel
#   sh install-openwrt.sh --set-port 8888
#   sh install-openwrt.sh --upgrade
#   sh install-openwrt.sh --upgrade --pro-key <Pro授权码>
#   sh install-openwrt.sh --uninstall

REPO="${ANGE_REPO:-liandu2024/AnGe-Panel}"
GH_PROXY="${GH_PROXY:-}"
MIRROR_BASE="${ANGE_MIRROR_URL-https://panel.angeworld.cc/dl}"
PRO_KEY="${ANGE_PRO_KEY:-}"
BIN_PATH="/usr/bin/ange-panel"
INIT_SCRIPT="/etc/init.d/ange-panel"
UCI_CONFIG="/etc/config/ange-panel"

ACTION="install"
PORT=""
HOST=""
DATA_DIR=""
LOG_FILE=""
VERSION="latest"
RESOLVED_VER=""
USE_MIRROR=0
LOCAL_BIN=""
INSTALL_LUCI="auto"
INSTALL_SEED="auto"
NON_INTERACTIVE=0
PURGE=0
ALLOW_UNVERIFIED=0
PORT_EXPLICIT=0
DATA_DIR_EXPLICIT=0
ACTIVE_TMP_DIR=""
ACTIVE_SEED_STAGE=""
ACTIVE_BIN_DIR=""

cleanup_dir_safe() {
	d="${1:-}"
	[ -n "$d" ] && [ -d "$d" ] || return 0
	find "$d" -depth -exec rm -f {} + 2>/dev/null || true
	find "$d" -depth -type d -exec rmdir {} + 2>/dev/null || true
}

cleanup_on_exit() {
	cleanup_dir_safe "$ACTIVE_TMP_DIR"
	cleanup_dir_safe "$ACTIVE_SEED_STAGE"
	if [ -n "$ACTIVE_BIN_DIR" ]; then
		if [ -f "$ACTIVE_BIN_DIR/previous" ]; then
			if [ ! -e "$BIN_PATH" ]; then
				mv -f "$ACTIVE_BIN_DIR/previous" "$BIN_PATH" || return 1
				# 安装文件未落地，配置也尚未写入。只恢复安装前正在运行的服务。
				[ "$was_running" = 0 ] || start_service_if_needed || log_warn "已恢复旧程序，但未能重新启动原服务。"
			else
				log_warn "升级未完成，原程序已保留在 $ACTIVE_BIN_DIR/previous"
				return 0
			fi
		fi
		cleanup_dir_safe "$ACTIVE_BIN_DIR"
	fi
	ACTIVE_TMP_DIR=""
	ACTIVE_SEED_STAGE=""
}

trap cleanup_on_exit EXIT
trap 'exit 1' INT TERM

log_info() { printf '[AnGe-Panel] %s\n' "$*"; }
log_warn() { printf '[AnGe-Panel][WARN] %s\n' "$*" >&2; }
log_err()  { printf '[AnGe-Panel][ERROR] %s\n' "$*" >&2; }

usage() {
	cat <<'EOF'
AnGe-Panel OpenWrt Installer & Manager (procd + UCI + LuCI)

Usage:
  install-openwrt.sh [OPTIONS]

Actions (default: install):
  --upgrade                 Upgrade binary in-place (preserves UCI port & data dir)
  --set-port <port>         Update UCI port (1-65535), restart only if enabled and running
  --uninstall               Remove service, binary and LuCI files (keeps data dir)
  --purge                   With --uninstall, also remove UCI config & data dir

Options:
  --port <port>             Install port (default: 3005). Use --set-port to change it before --upgrade
  --host <addr>             Custom bind address (default: empty, listens on all)
  --data-dir <dir>          Data directory (default: /etc/ange-panel)
  --log-file <0|1>          Write local log file (default: 0, stdout/logread only)
  --with-luci               Force install LuCI web UI (Services -> AnGe-Panel)
  --no-luci                 Skip installing LuCI web UI
  --with-seed               Force install default bookmark/wallpaper seed pack
  --no-seed                 Skip default seed pack (recommended on small-Flash routers)
  --allow-unverified        Allow continuing if sha256sum is unavailable on minimal BusyBox
  --version <ver|latest>    Release version to install (default: latest)
  --gh-proxy <url>          Optional GitHub mirror prefix (or set GH_PROXY env)
  --mirror <url>            Official fallback mirror base URL (default: https://panel.angeworld.cc/dl; empty disables)
  --pro-key <license-key>   Pro license key to enable official mirror fallback during --upgrade (or ANGE_PRO_KEY env)
  --local-bin <path>        Install from a local prebuilt ange-panel binary
  --non-interactive         Disable interactive prompts
  -h, --help                Show this help
EOF
}

is_valid_port() {
	case "${1:-}" in
		''|*[!0-9]*) return 1 ;;
	esac
	[ "$1" -ge 1 ] && [ "$1" -le 65535 ]
}

normalize_proxy() {
	p="${1:-}"
	[ -n "$p" ] || { printf ''; return; }
	case "$p" in
		*/) printf '%s' "$p" ;;
		*)  printf '%s/' "$p" ;;
	esac
}

normalize_mirror_base() {
	p="${1:-}"
	while :; do
		case "$p" in
			*/) p="${p%/}" ;;
			*) break ;;
		esac
	done
	printf '%s' "$p"
}

# 首次安装允许 GitHub 失败后自动回退官方镜像；升级阶段仅 Pro 授权提供官方镜像回退，避免流量过载。
mirror_effective_base() {
	base="$(normalize_mirror_base "$MIRROR_BASE")"
	[ -n "$base" ] || { printf ''; return 0; }
	if [ "$ACTION" = "upgrade" ]; then
		[ -n "$PRO_KEY" ] || { printf ''; return 0; }
		case "$base" in
			*/pro) printf '%s' "$base" ;;
			*)     printf '%s/pro' "$base" ;;
		esac
		return 0
	fi
	if [ -n "$PRO_KEY" ]; then
		case "$base" in
			*/pro) printf '%s' "$base" ;;
			*)     printf '%s/pro' "$base" ;;
		esac
	else
		printf '%s' "$base"
	fi
}

has_cmd() {
	command -v "$1" >/dev/null 2>&1
}

detect_arch() {
	m="$(uname -m)"
	case "$m" in
		x86_64|amd64)   printf 'amd64' ;;
		aarch64|arm64)  printf 'arm64' ;;
		armv7l|armv7*)  printf 'armv7' ;;
		i386|i686)      printf '386' ;;
		riscv64)        printf 'riscv64' ;;
		*)
			log_err "当前路由器架构暂不支持纯 Go SQLite 静态包: ${m}"
			exit 1
			;;
	esac
}

http_get_text() {
	url="$1"
	auth_key="${2:-}"
	if has_cmd curl; then
		if [ -n "$auth_key" ]; then
			# 自定义授权头不能跟随镜像重定向到其他站点。
			printf 'X-AnGe-License-Key: %s\n' "$auth_key" | curl -fsSL --max-redirs 0 --connect-timeout 8 --max-time 15 -H @- "$url"
		else
			curl -fsSL --connect-timeout 8 --max-time 15 "$url"
		fi
	elif has_cmd wget; then
		if [ -n "$auth_key" ]; then
			wget -qO- -T 15 --max-redirect=0 --header="X-AnGe-License-Key: ${auth_key}" "$url"
		else
			wget -qO- -T 15 "$url"
		fi
	elif has_cmd uclient-fetch; then
		if [ -n "$auth_key" ]; then
			log_warn "uclient-fetch 不支持发送 Pro 授权请求头，请先安装 curl 或前往面板「关于 → 检查更新」一键升级。"
			return 1
		fi
		uclient-fetch -qO- -T 15 "$url"
	else
		log_err "未找到 curl / wget / uclient-fetch。"
		exit 1
	fi
}

http_download() {
	url="$1"
	dst="$2"
	auth_key="${3:-}"
	if has_cmd curl; then
		if [ -n "$auth_key" ]; then
			printf 'X-AnGe-License-Key: %s\n' "$auth_key" | curl -fSL --max-redirs 0 --connect-timeout 10 --speed-time 30 --speed-limit 1 --retry 1 -H @- -o "$dst" "$url"
		else
			curl -fSL --connect-timeout 10 --speed-time 30 --speed-limit 1 --retry 1 -o "$dst" "$url"
		fi
	elif has_cmd wget; then
		if [ -n "$auth_key" ]; then
			wget -q -T 20 --max-redirect=0 --header="X-AnGe-License-Key: ${auth_key}" -O "$dst" "$url"
		else
			wget -q -T 20 -O "$dst" "$url"
		fi
	elif has_cmd uclient-fetch; then
		if [ -n "$auth_key" ]; then
			log_warn "uclient-fetch 不支持发送 Pro 授权请求头，请先安装 curl 或前往面板「关于 → 检查更新」一键升级。"
			return 1
		fi
		uclient-fetch -q -T 20 -O "$dst" "$url"
	else
		log_err "未找到 curl / wget / uclient-fetch。"
		exit 1
	fi
}

download_release_asset() {
	ver="$1"
	filename="$2"
	dst="$3"
	proxy_prefix="$(normalize_proxy "$GH_PROXY")"
	gh_url="${proxy_prefix}https://github.com/${REPO}/releases/download/v${ver}/${filename}"
	m_base="$(mirror_effective_base)"

	if [ "$USE_MIRROR" -eq 1 ] && [ -n "$m_base" ]; then
		mirror_url="${m_base}/v${ver}/${filename}"
		if http_download "$mirror_url" "$dst" "$PRO_KEY"; then
			return 0
		fi
		rm -f "$dst"
		log_warn "从官方镜像下载 ${filename} 失败，尝试回退 GitHub..."
		http_download "$gh_url" "$dst"
		return $?
	fi

	if http_download "$gh_url" "$dst"; then
		return 0
	fi
	rm -f "$dst"

	if [ -n "$m_base" ]; then
		mirror_url="${m_base}/v${ver}/${filename}"
		log_warn "从 GitHub 下载 ${filename} 失败，自动切换官方镜像 (${m_base})..."
		if http_download "$mirror_url" "$dst" "$PRO_KEY"; then
			USE_MIRROR=1
			return 0
		fi
		rm -f "$dst"
		return 1
	fi

	if [ "$ACTION" = "upgrade" ] && [ -z "$PRO_KEY" ]; then
		log_warn "升级阶段官方加速镜像仅向 Pro 版开放：Pro 用户请使用面板「关于 → 检查更新」一键升级，或加 --pro-key <授权码>；免费用户请检查网络或设置 --gh-proxy <代理地址>。"
	fi
	return 1
}

sha256_file() {
	f="$1"
	if has_cmd sha256sum; then
		sha256sum "$f" | awk '{print $1}'
	elif has_cmd shasum; then
		shasum -a 256 "$f" | awk '{print $1}'
	else
		printf ''
	fi
}

is_safe_purge_dir() {
	d="${1:-}"
	[ -n "$d" ] || return 1
	case "$d" in
		/*) ;;
		*) return 1 ;;
	esac
	[ -d "$d" ] && [ ! -L "$d" ] || return 1
	resolved="$(CDPATH= cd -P "$d" 2>/dev/null && pwd -P)" || return 1
	[ "$resolved" = "${d%/}" ] || return 1
	case "$resolved" in
		"/"|"/bin"|"/boot"|"/dev"|"/etc"|"/etc/config"|"/etc/init.d"|"/home"|"/lib"|"/lib64"|"/mnt"|"/opt"|"/overlay"|"/proc"|"/rom"|"/root"|"/run"|"/sbin"|"/sys"|"/tmp"|"/usr"|"/usr/bin"|"/usr/lib"|"/usr/libexec"|"/usr/sbin"|"/usr/share"|"/var"|"/www")
			return 1
			;;
	esac
	return 0
}

confirmed_purge_dir() {
	[ -f "$UCI_CONFIG" ] || return 1
	configured_dir="$(uci -q get ange-panel.main.data_dir)" || return 1
	[ "$configured_dir" = "$DATA_DIR" ] && is_safe_purge_dir "$DATA_DIR"
}

read_panel_service() {
	services="$(ubus call service list '{"name":"ange-panel"}')" || return 1
	case "$(printf '%s' "$services" | tr -d ' \t\n\r')" in
		'{}') registered=0 ;;
		'{"ange-panel":{'*'}}') registered=1 ;;
		*) return 1 ;;
	esac
}

stop_for_uninstall() {
	# procd 可能仍在等待进程退出，或准备重新拉起进程。两者都消失后才能删文件。
	read_panel_service || return 1
	if [ "$registered" -eq 1 ]; then
		[ -x "$INIT_SCRIPT" ] && "$INIT_SCRIPT" stop >/dev/null || return 1
	fi
	attempt=0
	while :; do
		read_panel_service || return 1
		rc=0
		pidof ange-panel >/dev/null || rc=$?
		[ "$rc" -eq 1 ] && [ "$registered" -eq 0 ] && break
		[ "$rc" -le 1 ] && [ "$attempt" -lt 16 ] || return 1
		attempt=$((attempt + 1))
		sleep 1
	done
	if [ -x "$INIT_SCRIPT" ]; then
		"$INIT_SCRIPT" disable >/dev/null || return 1
	fi
}

verify_sha256_strict() {
	file_path="$1"
	ver="$2"
	asset_name="$3"
	sums_path="$4"
	label="$5"

	if ! download_release_asset "$ver" "SHA256SUMS.txt" "$sums_path" 2>/dev/null; then
		log_err "${label} SHA256SUMS.txt 下载失败，已拒绝继续安装以防文件篡改或损坏。"
		exit 1
	fi
	expected="$(awk -v f="$asset_name" '$2 == f || $2 == "*"f {print $1; exit}' "$sums_path")"
	if [ -z "$expected" ]; then
		log_err "SHA256SUMS.txt 中未找到 ${asset_name} 的校验值，已中止安装。"
		exit 1
	fi
	actual="$(sha256_file "$file_path")"
	if [ -z "$actual" ]; then
		if [ "$ALLOW_UNVERIFIED" -eq 1 ]; then
			log_warn "当前路由器缺少 sha256sum，已按 --allow-unverified 跳过 ${label} 完整性校验。"
			return 0
		fi
		log_err "当前路由器缺少 sha256sum，无法校验 ${label} 完整性（如确认风险可加 --allow-unverified 跳过）。"
		exit 1
	fi
	if [ "$expected" != "$actual" ]; then
		log_err "${label} SHA256 校验失败！期望 ${expected}，实际 ${actual}"
		exit 1
	fi
	log_info "${label} SHA256 完整性校验通过。"
}

get_available_kb() {
	target_path="$1"
	check_dir="$target_path"
	while [ ! -d "$check_dir" ] && [ "$check_dir" != "/" ]; do
		check_dir="$(dirname "$check_dir")"
	done
	df -k "$check_dir" 2>/dev/null | awk 'NR==2 {print $4}'
}

check_flash_space() {
	target_path="$1"
	avail_kb="$(get_available_kb "$target_path")"
	case "${avail_kb:-}" in
		''|*[!0-9]*) return 0 ;;
	esac
	if [ "$avail_kb" -lt 65536 ]; then
		avail_mb="$((avail_kb / 1024))"
		log_warn "路径 ${target_path} 剩余空间仅约 ${avail_mb}MB（小于 64MB 安全阈值），默认将自动跳过大体积壁纸种子包以防写满 Flash；如需完整壁纸种子请改用外挂存储（--data-dir /mnt/sda1/ange-panel）或显式传 --with-seed。"
	fi
}

# 包括没有 ss/netstat 的精简固件。允许已由当前面板监听的端口。
check_listen_port() (
	if [ -r /proc/net/tcp ]; then
		set -- /proc/net/tcp
		[ ! -r /proc/net/tcp6 ] || set -- "$@" /proc/net/tcp6
		occupied="$(awk -v p="$PORT" '
			$4 == "0A" && toupper($2) ~ (":" sprintf("%04X", p) "$") { print 1; exit }
		' "$@")" || exit 1
	else
		if has_cmd ss; then
			listeners="$(ss -ltn)" || exit 1
		elif has_cmd netstat; then
			listeners="$(netstat -ltn)" || exit 1
		else
			log_err "无法检测端口占用，未修改配置。"
			exit 1
		fi
		occupied="$(printf '%s\n' "$listeners" | awk -v p="$PORT" '$4 ~ ("[:.]" (p+0) "$") { print 1; exit }')"
	fi
	[ -n "$occupied" ] || exit 0
	panel_ready && exit 0
	log_err "端口 ${PORT} 已被占用，未修改配置。"
	exit 1
)

detect_router_ip() {
	if has_cmd uci; then
		ip="$(uci -q get network.lan.ipaddr 2>/dev/null || true)"
		[ -n "$ip" ] && { printf '%s' "${ip%%/*}"; return; }
	fi
	printf '<路由器IP>'
}

load_uci_defaults() {
	if has_cmd uci && [ -f "$UCI_CONFIG" ]; then
		[ -n "$PORT" ]     || PORT="$(uci -q get ange-panel.main.port 2>/dev/null || true)"
		[ -n "$HOST" ]     || HOST="$(uci -q get ange-panel.main.host 2>/dev/null || true)"
		[ -n "$DATA_DIR" ] || DATA_DIR="$(uci -q get ange-panel.main.data_dir 2>/dev/null || true)"
		[ -n "$LOG_FILE" ] || LOG_FILE="$(uci -q get ange-panel.main.log_file 2>/dev/null || true)"
	fi
}

is_release_tag() {
	case "$1" in ''|*[!v0-9.]*) return 1 ;; esac
	printf '%s\n' "$1" | grep -Eq '^v?[0-9]{1,9}(\.[0-9]{1,9}){1,2}$'
}

resolve_version() {
	if [ "$VERSION" != "latest" ]; then
		is_release_tag "$VERSION" || { log_err "版本号格式不正确。"; exit 1; }
		RESOLVED_VER="${VERSION#v}"
		return 0
	fi
	api_url="https://api.github.com/repos/${REPO}/releases/latest"
	tag=""
	if body="$(http_get_text "$api_url" 2>/dev/null)"; then
		tag="$(printf '%s\n' "$body" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
	fi
	if ! is_release_tag "$tag"; then
		tag=""
		m_base="$(mirror_effective_base)"
		if [ -n "$m_base" ]; then
			log_warn "从 GitHub 获取最新版本失败，自动切换官方镜像 (${m_base})..."
			if body="$(http_get_text "${m_base}/latest.json" "$PRO_KEY" 2>/dev/null)"; then
				tag="$(printf '%s\n' "$body" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
				if is_release_tag "$tag"; then
					USE_MIRROR=1
				else
					tag=""
				fi
			fi
		fi
	fi
	if [ -z "$tag" ]; then
		if [ "$ACTION" = "upgrade" ] && [ -z "$PRO_KEY" ]; then
			log_err "无法从 GitHub 获取最新版本号。升级阶段官方加速镜像仅向 Pro 版开放：Pro 用户请使用面板「关于 → 检查更新」一键升级或传入 --pro-key <授权码>；免费用户请使用 --version / --gh-proxy。"
		else
			log_err "无法获取最新版本号，请检查网络或使用 --version <版本号> / --gh-proxy <代理地址>。"
		fi
		exit 1
	fi
	RESOLVED_VER="${tag#v}"
}

is_uploads_dir_empty() {
	dir="$1"
	[ -d "$dir" ] || return 0
	for entry in "$dir"/* "$dir"/.[!.]* "$dir"/..?*; do
		[ -e "$entry" ] || continue
		base="$(basename "$entry")"
		[ "$base" = ".gitkeep" ] && continue
		return 1
	done
	return 0
}

# UCI 禁用时 procd 可能仍注册了服务，但没有任何实例。
read_panel_instances() {
	read_panel_service || return 1
	has_instance=0
	case "$(printf '%s' "$services" | tr -d ' \t\n\r')" in
		*'"instances":{}'*) ;;
		*'"instances":{'*) has_instance=1 ;;
		*'"instances":'*) return 1 ;;
	esac
}

# init 自启、UCI enabled 和当前运行状态相互独立。升级不重写任何启用开关。
prepare_service() {
	read_panel_instances || return 1
	fresh_install=0
	was_running=0
	if [ "$ACTION" = install ] && [ ! -e "$INIT_SCRIPT" ] && [ "$registered" = 0 ]; then
		if [ ! -e "$UCI_CONFIG" ]; then
			fresh_install=1
			return 0
		fi
		# 保留数据卸载会留下 UCI。仅在原开关启用时恢复服务和自启。
		case "$(uci -q get ange-panel.main.enabled)" in
			1|on|yes|true) fresh_install=1 ;;
		esac
	fi
	uci -q get ange-panel.main >/dev/null || return 1
	if [ "$has_instance" = 1 ]; then
		running="$(jsonfilter -s "$services" -e '@["ange-panel"].instances.*.running')" || return 1
		case "$running" in
			true)
				# 禁用后尚未停止的旧进程不能由 procd 正常恢复，不擅自启用或停掉它。
				case "$(uci -q get ange-panel.main.enabled)" in
					1|on|yes|true) was_running=1 ;;
					*) return 1 ;;
				esac ;;
			false) ;;
			*) return 1 ;;
		esac
		[ -x "$INIT_SCRIPT" ] && "$INIT_SCRIPT" stop >/dev/null || return 1
	fi
	attempt=0
	while :; do
		read_panel_instances || return 1
		rc=0
		pidof ange-panel >/dev/null || rc=$?
		[ "$rc" -eq 1 ] && [ "$has_instance" = 0 ] && return 0
		[ "$rc" -le 1 ] && [ "$attempt" -lt 16 ] || return 1
		attempt=$((attempt + 1))
		sleep 1
	done
}

panel_pid() {
	read_panel_service && [ "$registered" = 1 ] || return 1
	[ "$(jsonfilter -s "$services" -e '@["ange-panel"].instances.*.running')" = true ] || return 1
	jsonfilter -s "$services" -e '@["ange-panel"].instances.*.pid'
}

start_service_if_needed() {
	if [ "$fresh_install" = 1 ]; then
		"$INIT_SCRIPT" enable || return 1
	elif [ "$was_running" = 0 ]; then
		return 0
	fi
	"$INIT_SCRIPT" start || return 1
	wait_panel_ready
}

# 先验证候选文件，旧进程确认退出后才替换。保留上一版，启动失败时可手动恢复。
replace_binary() {
	candidate_version="$("$ACTIVE_BIN_DIR/ange-panel" -version)" || return 1
	case "$candidate_version" in
		"AnGe-Panel v"*) ;;
		*) log_err "候选文件未返回有效版本，未替换原程序。"; return 1 ;;
	esac
	if [ -n "$RESOLVED_VER" ]; then
		case "$candidate_version " in
			"AnGe-Panel v$RESOLVED_VER "*) ;;
			*) log_err "候选文件版本与目标版本不符，未替换原程序。"; return 1 ;;
		esac
	fi
	if ! prepare_service; then
		log_err "无法确认原服务状态或停服失败，未替换原程序。"
		return 1
	fi
	if [ -f "$BIN_PATH" ]; then
		if ! mv -f "$BIN_PATH" "$ACTIVE_BIN_DIR/previous"; then
			[ "$was_running" = 0 ] || start_service_if_needed || log_warn "无法备份旧程序，也未能重新启动原服务。"
			return 1
		fi
	fi
	mv -f "$ACTIVE_BIN_DIR/ange-panel" "$BIN_PATH"
}

# 同时检查服务管理器、进程对应的可执行文件和该进程拥有的监听套接字。
panel_ready() {
	pid="$(panel_pid)" || return 1
	case "$pid" in ''|0|*[!0-9]*) return 1 ;; esac
	proc="/proc/$pid"
	[ "$proc/exe" -ef "$BIN_PATH" ] || return 1
	set -- "$proc/net/tcp"
	[ ! -r "$proc/net/tcp6" ] || set -- "$@" "$proc/net/tcp6"
	# 旧内核的 fdinfo 没有 ino，改读文件描述符链接。
	if ! grep -q '^ino:' "$proc"/fdinfo/* 2>/dev/null && has_cmd readlink; then
		for fd in "$proc"/fd/*; do
			[ -S "$fd" ] && readlink "$fd"
		done | sed -n 's/^socket:\[\([0-9]*\)\]$/ino: \1/p'
	else
		cat "$proc"/fdinfo/* 2>/dev/null
	fi | awk -v port="$PORT" '
		$1 == "ino:" { owned[$2] = 1 }
		$4 == "0A" && (!port || $2 ~ (":" sprintf("%04X", port) "$")) { listening[$10] = 1 }
		END { for (i in listening) if (i in owned) exit 0; exit 1 }
	' - "$@" 2>/dev/null
}

wait_panel_ready() {
	attempt=0
	until panel_ready; do
		if [ "$attempt" -ge 20 ]; then
			log_err "未确认新程序监听正常，请检查服务日志。"
			return 1
		fi
		attempt=$((attempt + 1))
		sleep 1
	done
}

install_binary() {
	mkdir -p "$(dirname "$BIN_PATH")"
	ACTIVE_BIN_DIR="$(mktemp -d "${BIN_PATH}.update.XXXXXX")"
	if [ -n "$LOCAL_BIN" ]; then
		[ -f "$LOCAL_BIN" ] || { log_err "本地二进制不存在: ${LOCAL_BIN}"; exit 1; }
		cp "$LOCAL_BIN" "$ACTIVE_BIN_DIR/ange-panel"
		chmod 0755 "$ACTIVE_BIN_DIR/ange-panel"
		replace_binary
		log_info "已从本地文件安装二进制: ${BIN_PATH}"
		return
	fi

	arch="$(detect_arch)"
	resolve_version
	ver="$RESOLVED_VER"
	tarball="ange-panel_${ver}_linux_${arch}.tar.gz"

	tmp_dir="$(mktemp -d /tmp/ange-owrt.XXXXXX)"
	ACTIVE_TMP_DIR="$tmp_dir"

	log_info "正在下载 AnGe-Panel v${ver} (linux/${arch})..."
	if ! download_release_asset "$ver" "$tarball" "${tmp_dir}/${tarball}"; then
		log_err "下载 AnGe-Panel v${ver} 安装包失败。"
		exit 1
	fi
	verify_sha256_strict "${tmp_dir}/${tarball}" "$ver" "$tarball" "${tmp_dir}/SHA256SUMS.txt" "二进制安装包"

	tar -xzf "${tmp_dir}/${tarball}" -C "$tmp_dir"
	[ -f "${tmp_dir}/ange-panel" ] || { log_err "压缩包中未找到 ange-panel 可执行文件。"; exit 1; }

	mv -f "${tmp_dir}/ange-panel" "$ACTIVE_BIN_DIR/ange-panel"
	chmod 0755 "$ACTIVE_BIN_DIR/ange-panel"
	replace_binary
	cleanup_dir_safe "$tmp_dir"
	ACTIVE_TMP_DIR=""
	log_info "已安装 AnGe-Panel v${ver} 至 ${BIN_PATH}"
}

apply_seed_from_dir() {
	src_root="$1"
	need_db="$2"
	need_uploads="$3"
	use_move="$4"

	if [ "$need_db" -eq 1 ] && [ -f "${src_root}/database/database.db" ]; then
		mkdir -p "${DATA_DIR}/database"
		if [ "$use_move" -eq 1 ]; then
			mv -f "${src_root}/database/database.db" "${DATA_DIR}/database/database.db"
		else
			cp "${src_root}/database/database.db" "${DATA_DIR}/database/database.db.tmp"
			mv -f "${DATA_DIR}/database/database.db.tmp" "${DATA_DIR}/database/database.db"
		fi
	fi

	if [ "$need_uploads" -eq 1 ] && [ -d "${src_root}/uploads" ]; then
		if [ "$use_move" -eq 1 ] && is_uploads_dir_empty "${DATA_DIR}/uploads"; then
			# 移入前先清理空的 uploads 目录以同分区原子 mv，避免 tar | tar 在路由器 Flash 上产生 2 倍空间峰值
			[ -d "${DATA_DIR}/uploads" ] && cleanup_dir_safe "${DATA_DIR}/uploads"
			mv "${src_root}/uploads" "${DATA_DIR}/uploads"
		elif [ "$use_move" -eq 1 ] && [ ! -d "${DATA_DIR}/uploads" ]; then
			mv "${src_root}/uploads" "${DATA_DIR}/uploads"
		else
			mkdir -p "${DATA_DIR}/uploads"
			(cd "${src_root}/uploads" && tar -cf - .) | (cd "${DATA_DIR}/uploads" && tar -xf -)
		fi
	fi
}

install_seed_data() {
	if [ "$INSTALL_SEED" = "no" ]; then
		log_info "已按 --no-seed 跳过默认书签与壁纸种子包，将使用内置精简示例启动。"
		return 0
	fi
	if [ "$INSTALL_SEED" = "auto" ]; then
		avail_kb="$(get_available_kb "$DATA_DIR")"
		case "${avail_kb:-}" in
			''|*[!0-9]*) ;;
			*)
				if [ "$avail_kb" -lt 65536 ]; then
					log_warn "检测到 ${DATA_DIR} 剩余空间不足 64MB，已自动跳过大体积默认种子包（将使用内置精简示例启动）。"
					return 0
				fi
				;;
		esac
	fi
	need_db=0
	need_uploads=0
	if [ ! -f "${DATA_DIR}/database/database.db" ]; then
		need_db=1
	fi
	if is_uploads_dir_empty "${DATA_DIR}/uploads"; then
		need_uploads=1
	fi

	if [ "$need_db" -eq 0 ] && [ "$need_uploads" -eq 0 ]; then
		return 0
	fi

	if [ -n "$LOCAL_BIN" ]; then
		local_dir="$(dirname "$LOCAL_BIN")"
		if [ -f "${local_dir}/seed/database/database.db" ] || [ -d "${local_dir}/seed/uploads" ]; then
			log_info "检测到本地默认书签种子目录，正在初始化..."
			apply_seed_from_dir "${local_dir}/seed" "$need_db" "$need_uploads" 0
			log_info "默认书签种子初始化完成。"
			return 0
		fi
		if [ -f "${local_dir}/ange-panel-seed.tar.gz" ]; then
			seed_stage="$(mktemp -d "${DATA_DIR}/.ange-seed-tmp.XXXXXX")"
			ACTIVE_SEED_STAGE="$seed_stage"
			log_info "检测到本地默认书签种子包，正在解压初始化..."
			if tar -xzf "${local_dir}/ange-panel-seed.tar.gz" -C "$seed_stage"; then
				apply_seed_from_dir "$seed_stage" "$need_db" "$need_uploads" 1
				log_info "默认书签种子初始化完成。"
			else
				log_warn "本地种子包解压失败，将使用内置精简示例启动。"
			fi
			cleanup_dir_safe "$seed_stage"
			ACTIVE_SEED_STAGE=""
			return 0
		fi
	fi

	[ -n "$RESOLVED_VER" ] || resolve_version
	ver="$RESOLVED_VER"
	seed_archive="ange-panel-seed.tar.gz"

	tmp_dir="$(mktemp -d /tmp/ange-owrt-seed.XXXXXX)"
	ACTIVE_TMP_DIR="$tmp_dir"
	seed_stage="$(mktemp -d "${DATA_DIR}/.ange-seed-tmp.XXXXXX")"
	ACTIVE_SEED_STAGE="$seed_stage"

	log_info "正在下载默认书签与壁纸种子包 (${seed_archive})..."
	if ! download_release_asset "$ver" "$seed_archive" "${tmp_dir}/${seed_archive}"; then
		log_warn "默认书签种子包下载失败，将使用内置精简示例启动。"
		cleanup_dir_safe "$tmp_dir"
		cleanup_dir_safe "$seed_stage"
		ACTIVE_TMP_DIR=""
		ACTIVE_SEED_STAGE=""
		return 0
	fi

	verify_sha256_strict "${tmp_dir}/${seed_archive}" "$ver" "$seed_archive" "${tmp_dir}/SHA256SUMS.txt" "默认种子包"

	if tar -xzf "${tmp_dir}/${seed_archive}" -C "$seed_stage"; then
		rm -f "${tmp_dir}/${seed_archive}" 2>/dev/null || true
		apply_seed_from_dir "$seed_stage" "$need_db" "$need_uploads" 1
		log_info "已初始化默认书签与壁纸种子数据。"
	else
		log_warn "种子包解压失败，将使用内置精简示例启动。"
	fi

	cleanup_dir_safe "$tmp_dir"
	cleanup_dir_safe "$seed_stage"
	ACTIVE_TMP_DIR=""
	ACTIVE_SEED_STAGE=""
}

# 只修改端口。不能把其他尚未提交的 UCI 更改一并提交或回滚。
change_listen_port() (
	pending="$(uci -q changes ange-panel)" || exit 1
	[ -z "$pending" ] || { log_err "存在未提交的 UCI 更改，未修改端口。"; exit 1; }
	old_port="$(uci -q get ange-panel.main.port || true)"
	saved_config="$(mktemp "${UCI_CONFIG}.port.XXXXXX")"
	cp -p "$UCI_CONFIG" "$saved_config" || { rm -f "$saved_config"; exit 1; }
	restarting=0
	rollback_port() {
		trap - EXIT INT TERM
		if ! mv -f "$saved_config" "$UCI_CONFIG"; then
			log_err "原配置恢复失败，备份保留在 $saved_config"
			return 1
		fi
		# commit 失败会留下暂存值，清理后 procd 才能读到旧端口。
		if [ "$restarting" = 0 ]; then
			uci -q revert ange-panel.main.port || true
		fi
		log_warn "修改端口失败，已恢复原配置。"
		if [ "$restarting" = 1 ]; then
			PORT="${old_port:-3005}"
			"$INIT_SCRIPT" restart && wait_panel_ready || { log_err "原服务未恢复，请检查服务日志。"; return 1; }
		fi
	}
	trap rollback_port EXIT
	trap 'exit 1' INT TERM
	uci set ange-panel.main.port="$PORT"
	uci commit ange-panel
	if [ "$restart" -eq 1 ]; then
		restarting=1
		"$INIT_SCRIPT" restart
		wait_panel_ready
	fi
	trap - EXIT INT TERM
	rm -f "$saved_config"
)

write_uci_config() {
	mkdir -p "$(dirname "$UCI_CONFIG")"
	if [ ! -f "$UCI_CONFIG" ]; then
		cat > "$UCI_CONFIG" <<EOF
config ange_panel 'main'
	option enabled '1'
	option host '${HOST}'
	option port '${PORT}'
	option data_dir '${DATA_DIR}'
	option log_file '${LOG_FILE}'
EOF
		chmod 0644 "$UCI_CONFIG"
		return
	fi

	if has_cmd uci; then
		uci -q get ange-panel.main >/dev/null 2>&1 || uci set ange-panel.main='ange_panel'
		uci set ange-panel.main.host="$HOST"
		uci set ange-panel.main.port="$PORT"
		uci set ange-panel.main.data_dir="$DATA_DIR"
		uci set ange-panel.main.log_file="$LOG_FILE"
		uci commit ange-panel
	else
		cat > "$UCI_CONFIG" <<EOF
config ange_panel 'main'
	option enabled '1'
	option host '${HOST}'
	option port '${PORT}'
	option data_dir '${DATA_DIR}'
	option log_file '${LOG_FILE}'
EOF
		chmod 0644 "$UCI_CONFIG"
	fi
}

write_procd_init() {
	mkdir -p "$(dirname "$INIT_SCRIPT")"
	cat > "$INIT_SCRIPT" <<'EOF'
#!/bin/sh /etc/rc.common

USE_PROCD=1
START=99
STOP=15

PROG="/usr/bin/ange-panel"
CONF="ange-panel"

is_valid_port() {
	case "$1" in
		''|*[!0-9]*) return 1 ;;
	esac
	[ "$1" -ge 1 ] && [ "$1" -le 65535 ]
}

start_service() {
	local enabled host port data_dir log_file

	config_load "$CONF"
	config_get_bool enabled main enabled 0
	[ "$enabled" -eq 1 ] || return 0

	config_get host main host ""
	config_get port main port "3005"
	config_get data_dir main data_dir "/etc/ange-panel"
	config_get_bool log_file main log_file 0

	if ! is_valid_port "$port"; then
		logger -t ange-panel -p daemon.err "Invalid port configured in /etc/config/ange-panel: ${port}"
		return 1
	fi

	[ -n "$data_dir" ] || data_dir="/etc/ange-panel"
	mkdir -p "$data_dir" || {
		logger -t ange-panel -p daemon.err "Failed to create data_dir: ${data_dir}"
		return 1
	}

	procd_open_instance "ange-panel"
	procd_set_param command "$PROG" -data-dir "$data_dir" -port "$port"
	if [ -n "$host" ]; then
		procd_append_param command -host "$host"
	fi
	if [ "$log_file" -eq 1 ]; then
		procd_append_param command -log-file=true
	else
		procd_append_param command -log-file=false
	fi
	procd_set_param respawn 3600 5 5
	procd_set_param stdout 1
	procd_set_param stderr 1
	procd_set_param term_timeout 15
	procd_close_instance
}

service_triggers() {
	procd_add_reload_trigger "$CONF"
}

reload_service() {
	stop
	start
}
EOF
	chmod 0755 "$INIT_SCRIPT"
}

install_luci_ui() {
	should_install=0
	case "$INSTALL_LUCI" in
		yes) should_install=1 ;;
		no)  should_install=0 ;;
		auto)
			[ -d /www/luci-static/resources/view ] && should_install=1
			;;
	esac
	[ "$should_install" -eq 1 ] || return 0

	mkdir -p /www/luci-static/resources/view/ange-panel /usr/share/luci/menu.d /usr/share/rpcd/acl.d /usr/libexec

	cat > /usr/share/rpcd/acl.d/luci-app-ange-panel.json <<'EOF'
{
	"luci-app-ange-panel": {
		"description": "Grant UCI, procd service status and uninstall access for AnGe-Panel",
		"read": {
			"ubus": {
				"service": [ "list" ]
			},
			"uci": [ "ange-panel" ]
		},
		"write": {
			"ubus": {
				"file": [ "exec" ]
			},
			"file": {
				"/usr/libexec/ange-panel-uninstall --keep-data": [ "exec" ],
				"/usr/libexec/ange-panel-uninstall --purge /*": [ "exec" ]
			},
			"uci": [ "ange-panel" ]
		}
	}
}
EOF

	cat > /usr/libexec/ange-panel-uninstall <<'EOF'
#!/bin/sh
set -eu

# AnGe-Panel OpenWrt LuCI 安全卸载助手
# 仅允许 --keep-data 或 --purge 加弹窗确认的绝对路径，同时核对 rpcd ACL 与实际参数。
# 兼容 opkg、apk 及 install-openwrt.sh 脚本安装方式。

BIN_PATH="/usr/bin/ange-panel"
INIT_SCRIPT="/etc/init.d/ange-panel"
UCI_CONFIG="/etc/config/ange-panel"
SELF_PATH="/usr/libexec/ange-panel-uninstall"

PURGE=0
DATA_DIR=""
if [ "$#" -eq 1 ] && [ "$1" = "--keep-data" ]; then
	DATA_DIR="$(uci -q get ange-panel.main.data_dir 2>/dev/null || true)"
elif [ "$#" -eq 2 ] && [ "$1" = "--purge" ]; then
	PURGE=1
	DATA_DIR="$2"
else
	printf 'Expected --keep-data or --purge <confirmed-data-dir>\n' >&2
	exit 2
fi

if [ "$(id -u)" -ne 0 ]; then
	printf 'Root privileges are required\n' >&2
	exit 1
fi

is_safe_purge_dir() {
	d="${1:-}"
	[ -n "$d" ] || return 1
	case "$d" in
		/*) ;;
		*) return 1 ;;
	esac
	[ -d "$d" ] && [ ! -L "$d" ] || return 1
	resolved="$(CDPATH= cd -P "$d" 2>/dev/null && pwd -P)" || return 1
	[ "$resolved" = "${d%/}" ] || return 1
	case "$resolved" in
		"/"|"/bin"|"/boot"|"/dev"|"/etc"|"/etc/config"|"/etc/init.d"|"/home"|"/lib"|"/lib64"|"/mnt"|"/opt"|"/overlay"|"/proc"|"/rom"|"/root"|"/run"|"/sbin"|"/sys"|"/tmp"|"/usr"|"/usr/bin"|"/usr/lib"|"/usr/libexec"|"/usr/sbin"|"/usr/share"|"/var"|"/www")
			return 1
			;;
	esac
	return 0
}

confirmed_purge_dir() {
	[ -f "$UCI_CONFIG" ] || return 1
	configured_dir="$(uci -q get ange-panel.main.data_dir)" || return 1
	[ "$configured_dir" = "$DATA_DIR" ] && is_safe_purge_dir "$DATA_DIR"
}

read_panel_service() {
	services="$(ubus call service list '{"name":"ange-panel"}')" || return 1
	case "$(printf '%s' "$services" | tr -d ' \t\n\r')" in
		'{}') registered=0 ;;
		'{"ange-panel":{'*'}}') registered=1 ;;
		*) return 1 ;;
	esac
}

stop_for_uninstall() {
	# procd 可能仍在等待进程退出，或准备重新拉起进程。两者都消失后才能删文件。
	read_panel_service || return 1
	if [ "$registered" -eq 1 ]; then
		[ -x "$INIT_SCRIPT" ] && "$INIT_SCRIPT" stop >/dev/null || return 1
	fi
	attempt=0
	while :; do
		read_panel_service || return 1
		rc=0
		pidof ange-panel >/dev/null || rc=$?
		[ "$rc" -eq 1 ] && [ "$registered" -eq 0 ] && break
		[ "$rc" -le 1 ] && [ "$attempt" -lt 16 ] || return 1
		attempt=$((attempt + 1))
		sleep 1
	done
	if [ -x "$INIT_SCRIPT" ]; then
		"$INIT_SCRIPT" disable >/dev/null || return 1
	fi
}

# 先校验数据目录。无法安全清除时，保留服务、配置及数据，允许用户改选保留数据。
if [ "$PURGE" -eq 1 ] && ! confirmed_purge_dir; then
	printf 'ERROR skipped_unsafe_dir %s\n' "$DATA_DIR"
	exit 2
fi

# 1. 停止并禁用 procd 服务
if ! stop_for_uninstall; then
	printf 'ERROR stop_failed\n'
	exit 1
fi
if [ "$PURGE" -eq 1 ] && ! confirmed_purge_dir; then
	printf 'ERROR skipped_unsafe_dir %s\n' "$DATA_DIR"
	exit 2
fi

# 2. 如勾选彻底清除，按路径安全校验移除数据目录。包管理器可能删除 UCI，先完成数据清理。
PURGED_NOTE="kept"
if [ "$PURGE" -eq 1 ]; then
	# 停止服务后再次确认目录。删除失败时保留 UCI，便于定位和重试。
	if ! find "$DATA_DIR" -xdev -depth ! -type d -exec rm -f {} \; ||
		! find "$DATA_DIR" -xdev -depth -type d -exec rmdir {} \; ||
		[ -e "$DATA_DIR" ] || [ -L "$DATA_DIR" ]; then
		printf 'ERROR purge_failed %s\n' "$DATA_DIR"
		exit 1
	fi
	PURGED_NOTE="purged"
fi

# 3. 移除主程序包（兼容 opkg / apk / 手动脚本安装）
# opkg 可能删除未修改的配置文件，保留数据时也要保留其路径和服务开关。
restore_config() {
	if [ -e "$UCI_CONFIG" ]; then
		rm -f "$saved_config"
	else
		mv -f "$saved_config" "$UCI_CONFIG"
	fi
}
saved_config=""
if [ "$PURGE" -eq 0 ] && [ -f "$UCI_CONFIG" ]; then
	saved_config="$(mktemp "${UCI_CONFIG}.keep.XXXXXX")"
	cp -p "$UCI_CONFIG" "$saved_config"
	trap restore_config EXIT
fi
if command -v opkg >/dev/null 2>&1; then
	if opkg list-installed | grep -q '^ange-panel '; then
		opkg remove ange-panel >/dev/null
	fi
elif command -v apk >/dev/null 2>&1; then
	if apk info -e ange-panel >/dev/null 2>&1; then
		apk del ange-panel >/dev/null
	fi
fi
if [ -n "$saved_config" ]; then
	restore_config
	trap - EXIT
fi
rm -f "$BIN_PATH" "$INIT_SCRIPT"
if [ "$PURGE" -eq 1 ] && { ! rm -f "$UCI_CONFIG" || [ -e "$UCI_CONFIG" ] || [ -L "$UCI_CONFIG" ]; }; then
	printf 'ERROR purge_failed %s\n' "$DATA_DIR"
	exit 1
fi

# 4. 延迟 1 秒在独立后台完成 LuCI 包自卸载、缓存清理与 rpcd 重载，避免打断当前 LuCI RPC 响应
(
	sleep 1
	if command -v opkg >/dev/null 2>&1; then
		if opkg list-installed 2>/dev/null | grep -q '^luci-app-ange-panel '; then
			opkg remove luci-app-ange-panel >/dev/null 2>&1 || true
		fi
	elif command -v apk >/dev/null 2>&1; then
		if apk info -e luci-app-ange-panel >/dev/null 2>&1; then
			apk del luci-app-ange-panel >/dev/null 2>&1 || true
		fi
	fi
	rm -rf /www/luci-static/resources/view/ange-panel 2>/dev/null || true
	rm -f \
		/www/luci-static/resources/view/ange-panel.js \
		/usr/share/luci/menu.d/luci-app-ange-panel.json \
		/usr/share/rpcd/acl.d/luci-app-ange-panel.json \
		"$SELF_PATH" \
		/tmp/luci-indexcache /tmp/luci-indexcache.*.json 2>/dev/null || true
	if [ -d /tmp/luci-modulecache ]; then
		find /tmp/luci-modulecache -type f -exec rm -f {} + 2>/dev/null || true
	fi
	[ -x /etc/init.d/rpcd ] && /etc/init.d/rpcd reload >/dev/null 2>&1 || true
) </dev/null >/dev/null 2>&1 &

printf 'OK %s %s\n' "$PURGED_NOTE" "$DATA_DIR"
exit 0
EOF
	chmod 0755 /usr/libexec/ange-panel-uninstall

	view_tmp="/tmp/ange-panel-view.$$.js"
	cat > "$view_tmp" <<'EOF'
'use strict';
'require view';
'require form';
'require fs';
'require poll';
'require rpc';
'require uci';
'require ui';

var UNINSTALL_HELPER = '/usr/libexec/ange-panel-uninstall';

var callServiceList = rpc.declare({
	object: 'service',
	method: 'list',
	params: ['name'],
	expect: { '': {} }
});

function getServiceRunning() {
	return L.resolveDefault(callServiceList('ange-panel'), {}).then(function (res) {
		try {
			var instances = res['ange-panel']['instances'];
			for (var key in instances) {
				if (instances[key] && instances[key].running) {
					return true;
				}
			}
		} catch (e) {}
		return false;
	});
}

function buildPanelUrl(port) {
	var host = window.location.hostname;
	if (host.indexOf(':') !== -1 && host.charAt(0) !== '[') {
		host = '[' + host + ']';
	}
	return 'http://' + host + ':' + (port || '3005');
}

function renderStatus(isRunning, port) {
	var badgeStyle = isRunning
		? 'display:inline-flex;align-items:center;padding:4px 10px;border-radius:999px;font-size:12px;line-height:1.2;font-weight:600;color:#0f766e;background:#ccfbf1;white-space:nowrap;'
		: 'display:inline-flex;align-items:center;padding:4px 10px;border-radius:999px;font-size:12px;line-height:1.2;font-weight:600;color:#64748b;background:#e2e8f0;white-space:nowrap;';

	var statusLabel = isRunning ? _('运行中 (端口 %s)').format(port) : _('未运行');
	var items = [
		E('span', { 'style': badgeStyle }, statusLabel)
	];

	if (isRunning) {
		items.push(E('a', {
			'class': 'btn cbi-button cbi-button-apply',
			'href': buildPanelUrl(port),
			'target': '_blank',
			'rel': 'noopener noreferrer',
			'style': 'margin:0;'
		}, _('打开 AnGe-Panel 面板')));
	}

	return items;
}

function openUninstallModal() {
	var dataDir = uci.get('ange-panel', 'main', 'data_dir');
	if (typeof dataDir !== 'string' || !/^\//.test(dataDir) || /[\x00-\x1f\x7f]/.test(dataDir))
		dataDir = '';
	var countdown = 10;
	var timerId = null;
	var busy = false;

	function clearCountdown() {
		if (timerId !== null) {
			window.clearInterval(timerId);
			timerId = null;
		}
	}

	var purgeCheckbox = E('input', {
		'type': 'checkbox',
		'id': 'ange_panel_purge_data',
		'style': 'margin:0 8px 0 0;vertical-align:middle;'
	});

	var statusBox = E('div', {
		'style': 'position:fixed;top:16px;left:50%;transform:translateX(-50%);max-width:calc(100vw - 32px);z-index:2147483647;padding:8px 14px;border-radius:6px;color:white;font-size:14px;line-height:1.5;cursor:pointer;transition:opacity .2s;'
	});
	var dismissTimer, removeTimer;
	function dismissStatus() {
		window.clearTimeout(dismissTimer);
		statusBox.style.opacity = '0';
		removeTimer = window.setTimeout(function () { statusBox.remove(); }, 200);
	}
	function showStatus(message, failed) {
		window.clearTimeout(dismissTimer);
		window.clearTimeout(removeTimer);
		statusBox.style.background = failed ? '#b91c1c' : '#15803d';
		statusBox.setAttribute('role', failed ? 'alert' : 'status');
		statusBox.textContent = message;
		document.body.appendChild(statusBox);
		statusBox.style.opacity = '1';
		dismissTimer = window.setTimeout(dismissStatus, 3000);
	}
	statusBox.addEventListener('click', dismissStatus);
	purgeCheckbox.addEventListener('change', function () {
		if (purgeCheckbox.checked && !dataDir) {
			purgeCheckbox.checked = false;
			showStatus(_('无法读取有效数据目录，请刷新后重试。'), true);
			return;
		}
		if (purgeCheckbox.checked)
			showStatus(_('将永久删除数据目录与配置，无法恢复。'), true);
		else
			dismissStatus();
	});

	var cancelBtn = E('button', {
		'type': 'button',
		'class': 'btn cbi-button',
		'click': function () {
			if (busy) {
				return;
			}
			clearCountdown();
			ui.hideModal();
		}
	}, _('取消'));

	var confirmBtn = E('button', {
		'type': 'button',
		'class': 'btn cbi-button cbi-button-negative',
		'disabled': true,
		'style': 'margin-left:8px;'
	}, _('确认卸载 (%ds)').format(countdown));

	function updateConfirmLabel() {
		if (busy) {
			confirmBtn.disabled = true;
			confirmBtn.textContent = _('正在卸载...');
			return;
		}
		if (countdown > 0) {
			confirmBtn.disabled = true;
			confirmBtn.textContent = _('确认卸载 (%ds)').format(countdown);
		} else {
			confirmBtn.disabled = false;
			confirmBtn.textContent = _('确认卸载');
		}
	}

	confirmBtn.addEventListener('click', function () {
		if (busy || countdown > 0) {
			return;
		}
		if (purgeCheckbox.checked && !dataDir) {
			showStatus(_('无法读取有效数据目录，请刷新后重试。'), true);
			return;
		}
		busy = true;
		clearCountdown();
		cancelBtn.disabled = true;
		purgeCheckbox.disabled = true;
		updateConfirmLabel();

		showStatus(_('正在停止服务并卸载 AnGe-Panel，请稍候...'), false);

		var args = purgeCheckbox.checked ? ['--purge', dataDir] : ['--keep-data'];
		fs.exec(UNINSTALL_HELPER, args).then(function (res) {
			var result = String((res && res.stdout) || '').trim().split(/\s+/);
			if (result[1] === 'skipped_unsafe_dir') {
				throw new Error(_('数据目录已变更、不可用或受保护，未清除数据。请刷新核对或改选保留数据。'));
			}
			if (result[1] === 'stop_failed') {
				throw new Error(_('未能确认服务已停止并禁用，已中止卸载并保留文件。'));
			}
			if (result[1] === 'purge_failed') {
				throw new Error(_('未能完全清除配置与数据，请检查目录和文件权限。'));
			}
			if (!res || res.code !== 0) {
				throw new Error((res && (res.stderr || res.stdout)) || _('卸载脚本返回异常状态码'));
			}
			if (result[0] !== 'OK' || result[1] !== (args[0] === '--purge' ? 'purged' : 'kept')) {
				throw new Error(_('未收到预期的卸载结果，请核对服务与数据目录。'));
			}
			poll.stop();
			showStatus(result[1] === 'purged'
				? _('AnGe-Panel 及配置数据已彻底卸载，正在返回 OpenWrt 概览页...')
				: _('AnGe-Panel 已卸载完成（已保留数据），正在返回 OpenWrt 概览页...'), false);

			window.setTimeout(function () {
				window.location.href = L.url('admin/status/overview');
			}, 3200);
		}).catch(function (err) {
			busy = false;
			cancelBtn.disabled = false;
			purgeCheckbox.disabled = false;
			updateConfirmLabel();

			showStatus(_('卸载失败：%s').format(err && err.message ? err.message : String(err)), true);
		});
	});

	timerId = window.setInterval(function () {
		if (!document.body.contains(confirmBtn)) {
			clearCountdown();
			return;
		}
		countdown -= 1;
		if (countdown <= 0) {
			countdown = 0;
			clearCountdown();
		}
		updateConfirmLabel();
	}, 1000);

	ui.showModal(_('确认卸载 AnGe-Panel'), [
		E('div', { 'style': 'padding:10px 12px;border-radius:6px;border:1px solid rgba(128,128,128,0.22);' }, [
			E('label', { 'for': 'ange_panel_purge_data', 'style': 'display:flex;align-items:center;cursor:pointer;font-weight:500;margin:0;' }, [
				purgeCheckbox,
				E('span', {}, document.createTextNode(_('同时清除配置与数据目录（%s）').format(dataDir || _('无法读取'))))
			])
		]),
		E('div', { 'class': 'right', 'style': 'margin-top:14px;' }, [
			cancelBtn,
			confirmBtn
		])
	]);
}

return view.extend({
	load: function () {
		return Promise.all([
			uci.load('ange-panel'),
			getServiceRunning()
		]);
	},

	render: function (data) {
		var currentRunning = !!data[1];
		var currentPort = uci.get('ange-panel', 'main', 'port') || '3005';
		var m, s, o;

		m = new form.Map(
			'ange-panel',
			_('AnGe-Panel'),
			_('轻量级个人网站导航与网页收藏面板。修改端口或路径后点击「保存并应用」自动重载生效。')
		);

		var origRenderContents = m.renderContents;
		m.renderContents = function () {
			return origRenderContents.apply(this, arguments).then(function (mapEl) {
				var heading = mapEl.querySelector('h2[name="content"]');
				if (heading) {
					var latestPort = uci.get('ange-panel', 'main', 'port') || currentPort || '3005';
					heading.style.display = 'flex';
					heading.style.alignItems = 'center';
					heading.style.justifyContent = 'space-between';
					heading.style.flexWrap = 'wrap';
					heading.style.gap = '12px';

					L.dom.content(heading, [
						E('div', {
							'style': 'display:inline-flex;align-items:center;flex-wrap:wrap;gap:12px;'
						}, [
							E('span', {}, _('AnGe-Panel')),
							E('span', {
								'id': 'ange_panel_status',
								'style': 'display:inline-flex;align-items:center;flex-wrap:wrap;gap:8px;font-size:13px;font-weight:normal;letter-spacing:normal;line-height:normal;'
							}, renderStatus(currentRunning, latestPort))
						]),
						E('div', {
							'style': 'display:inline-flex;align-items:center;letter-spacing:normal;font-weight:normal;line-height:normal;'
						}, [
							E('button', {
								'type': 'button',
								'class': 'btn cbi-button cbi-button-negative',
								'style': 'margin:0;',
								'click': openUninstallModal
							}, _('卸载 AnGe-Panel'))
						])
					]);
				}
				return mapEl;
			});
		};

		poll.add(function () {
			return Promise.all([
				uci.load('ange-panel'),
				getServiceRunning()
			]).then(function (res) {
				currentRunning = !!res[1];
				currentPort = uci.get('ange-panel', 'main', 'port') || '3005';
				var viewEl = document.getElementById('ange_panel_status');
				if (viewEl) {
					L.dom.content(viewEl, renderStatus(currentRunning, currentPort));
				}
			});
		});

		s = m.section(form.NamedSection, 'main', 'ange_panel', _('基本设置'));
		s.addremove = false;
		s.anonymous = false;

		o = s.option(form.Flag, 'enabled', _('启用服务'));
		o.rmempty = false;
		o.default = '1';

		o = s.option(form.Value, 'port', _('监听端口'),
			_('自定义 Web 访问端口（1–65535），默认 3005。'));
		o.datatype = 'port';
		o.placeholder = '3005';
		o.default = '3005';
		o.rmempty = false;

		o = s.option(form.Value, 'host', _('绑定地址'),
			_('留空表示监听所有网卡（默认）；如需仅限内网某个地址访问可填写对应 IP，如 192.168.1.1。'));
		o.datatype = 'ipaddr';
		o.placeholder = '0.0.0.0';
		o.rmempty = true;

		o = s.option(form.Value, 'data_dir', _('数据目录'),
			_('存放配置、SQLite 数据库与上传图标的路径。路由器内置闪存较小时建议指定外挂存储路径（如 /mnt/sda1/ange-panel）。'));
		o.placeholder = '/etc/ange-panel';
		o.default = '/etc/ange-panel';
		o.rmempty = false;

		o = s.option(form.Flag, 'log_file', _('写入本地日志文件'),
			_('默认关闭：日志仅输出至系统内存日志（logread -e ange-panel），可避免频繁写入损耗路由器闪存。'));
		o.rmempty = false;
		o.default = '0';

		return m.render();
	}
});
EOF

	view_hash="$(sha256_file "$view_tmp" | awk '{print substr($1, 1, 8)}')"
	if [ -z "$view_hash" ] && has_cmd md5sum; then
		view_hash="$(md5sum "$view_tmp" | awk '{print substr($1, 1, 8)}')"
	fi
	if [ -z "$view_hash" ]; then
		view_hash="$(date +%s)"
	fi
	view_name="v_${view_hash}"
	rm -f /www/luci-static/resources/view/ange-panel.js /www/luci-static/resources/view/ange-panel/v_*.js 2>/dev/null || true
	mv -f "$view_tmp" "/www/luci-static/resources/view/ange-panel/${view_name}.js"
	chmod 0644 "/www/luci-static/resources/view/ange-panel/${view_name}.js"

	cat > /usr/share/luci/menu.d/luci-app-ange-panel.json <<EOF
{
	"admin/services/ange-panel": {
		"title": "AnGe-Panel",
		"order": 60,
		"action": {
			"type": "view",
			"path": "ange-panel/${view_name}"
		},
		"depends": {
			"acl": [ "luci-app-ange-panel" ],
			"uci": { "ange-panel": true }
		}
	}
}
EOF
	chmod 0644 /usr/share/luci/menu.d/luci-app-ange-panel.json

	rm -f /tmp/luci-indexcache /tmp/luci-indexcache.*.json 2>/dev/null || true
	if [ -d /tmp/luci-modulecache ]; then
		find /tmp/luci-modulecache -type f -exec rm -f {} + 2>/dev/null || true
	fi
	[ -x /etc/init.d/rpcd ] && /etc/init.d/rpcd reload 2>/dev/null || true
	log_info "已安装 LuCI 界面（刷新 OpenWrt 后台后位于：服务 → AnGe-Panel）。"
}

prompt_if_interactive() {
	if [ "$NON_INTERACTIVE" -eq 1 ] || [ ! -t 0 ]; then
		return
	fi
	if [ "$PORT_EXPLICIT" -eq 0 ]; then
		printf '请输入 Web 监听端口 [默认 %s]: ' "${PORT:-3005}"
		read -r input_port || true
		[ -n "${input_port:-}" ] && PORT="$input_port"
	fi
	if [ "$DATA_DIR_EXPLICIT" -eq 0 ]; then
		printf '请输入数据存储目录 [默认 %s]: ' "${DATA_DIR:-/etc/ange-panel}"
		read -r input_dir || true
		[ -n "${input_dir:-}" ] && DATA_DIR="$input_dir"
	fi
	return 0
}

while [ $# -gt 0 ]; do
	case "$1" in
		--upgrade) ACTION="upgrade"; shift ;;
		--set-port) ACTION="set-port"; PORT="${2:-}"; PORT_EXPLICIT=1; shift 2 ;;
		--uninstall) ACTION="uninstall"; shift ;;
		--purge) PURGE=1; shift ;;
		--port) PORT="${2:-}"; PORT_EXPLICIT=1; shift 2 ;;
		--host) HOST="${2:-}"; shift 2 ;;
		--data-dir) DATA_DIR="${2:-}"; DATA_DIR_EXPLICIT=1; shift 2 ;;
		--log-file) LOG_FILE="${2:-0}"; shift 2 ;;
		--with-luci) INSTALL_LUCI="yes"; shift ;;
		--no-luci) INSTALL_LUCI="no"; shift ;;
		--with-seed) INSTALL_SEED="yes"; shift ;;
		--no-seed) INSTALL_SEED="no"; shift ;;
		--allow-unverified) ALLOW_UNVERIFIED=1; shift ;;
		--version) VERSION="${2:-latest}"; shift 2 ;;
		--gh-proxy) GH_PROXY="${2:-}"; shift 2 ;;
		--mirror) MIRROR_BASE="${2:-}"; shift 2 ;;
		--pro-key) PRO_KEY="${2:-}"; shift 2 ;;
		--local-bin) LOCAL_BIN="${2:-}"; shift 2 ;;
		--non-interactive) NON_INTERACTIVE=1; shift ;;
		-h|--help) usage; exit 0 ;;
		*) log_err "未知参数: $1"; usage; exit 1 ;;
	esac
done

if [ "$(id -u)" -ne 0 ]; then
	log_err "请使用 root 身份在 OpenWrt 上运行本脚本。"
	exit 1
fi

case "$ACTION" in
	uninstall)
		load_uci_defaults
		if [ "$PURGE" -eq 1 ] && ! confirmed_purge_dir; then
			log_err "数据目录不安全或与 UCI 配置不一致，已保留服务与配置，请核对路径。"
			exit 1
		fi
		if ! stop_for_uninstall; then
			log_err "未能确认服务已停止并禁用，已中止卸载并保留文件。"
			exit 1
		fi
		if [ "$PURGE" -eq 1 ]; then
			# 停止服务后再次校验，清除失败时保留配置以便重试。禁止跨文件系统删除。
			if ! confirmed_purge_dir ||
				! find "$DATA_DIR" -xdev -depth ! -type d -exec rm -f {} \; ||
				! find "$DATA_DIR" -xdev -depth -type d -exec rmdir {} \; ||
				[ -e "$DATA_DIR" ] || [ -L "$DATA_DIR" ]; then
				log_err "未能完全清除数据目录，已保留配置，请检查路径和文件权限。"
				exit 1
			fi
			rm -f "$UCI_CONFIG"
			log_info "已清除数据目录: ${DATA_DIR}"
		fi
		rm -rf /www/luci-static/resources/view/ange-panel 2>/dev/null || true
		rm -f "$BIN_PATH" "$INIT_SCRIPT" \
			/www/luci-static/resources/view/ange-panel.js \
			/usr/share/luci/menu.d/luci-app-ange-panel.json \
			/usr/share/rpcd/acl.d/luci-app-ange-panel.json \
			/usr/libexec/ange-panel-uninstall
		rm -f /tmp/luci-indexcache /tmp/luci-indexcache.*.json 2>/dev/null || true
		[ -x /etc/init.d/rpcd ] && /etc/init.d/rpcd reload 2>/dev/null || true
		if [ "$PURGE" -eq 0 ]; then
			log_info "已卸载二进制与服务，保留 UCI 配置与数据目录: ${DATA_DIR:-/etc/ange-panel}"
		fi
		log_info "AnGe-Panel 卸载完成。"
		;;

	set-port)
		if ! is_valid_port "$PORT"; then
			log_err "端口号非法: '${PORT}'（须为 1–65535 整数）。"
			exit 1
		fi
		if [ ! -f "$UCI_CONFIG" ] || ! uci -q get ange-panel.main >/dev/null || ! read_panel_instances; then
			log_err "无法读取 UCI 配置或服务状态，未修改端口。"
			exit 1
		fi
		restart=0
		if [ "$has_instance" -eq 1 ]; then
			enabled="$(uci -q get ange-panel.main.enabled || true)"
			running="$(jsonfilter -s "$services" -e '@["ange-panel"].instances.*.running')"
			case "$enabled:$running" in
				1:true|on:true|yes:true|true:true) restart=1 ;;
			esac
		fi
		check_listen_port
		change_listen_port
		if [ "$restart" -eq 1 ]; then
			lan_ip="$(detect_router_ip)"
			log_info "监听端口已更新为 ${PORT} 并已重启服务。"
			log_info "新访问地址: http://${lan_ip}:${PORT}"
		else
			log_info "监听端口已更新为 ${PORT}，下次启动服务时生效。"
		fi
		;;

	upgrade)
		# Upgrades keep UCI untouched. Don't switch binaries and then probe a
		# port that procd will never use.
		if [ "$PORT_EXPLICIT" -eq 1 ]; then
			requested_port="$PORT"
			PORT=""
		fi
		load_uci_defaults
		PORT="${PORT:-3005}"
		if [ "$PORT_EXPLICIT" -eq 1 ] && [ "$requested_port" != "$PORT" ]; then
			log_err "升级保留当前 UCI 端口 ${PORT}，请先单独运行 --set-port 修改端口。未更换程序。"
			exit 1
		fi
		DATA_DIR="${DATA_DIR:-/etc/ange-panel}"
		LOG_FILE="${LOG_FILE:-0}"
		is_valid_port "$PORT" || { log_err "当前配置端口非法: '${PORT}'"; exit 1; }
		install_binary
		write_procd_init
		install_luci_ui
		start_service_if_needed || { log_err "服务启用、启动或运行检查失败。"; exit 1; }
		rm -f "$ACTIVE_BIN_DIR/previous"
		lan_ip="$(detect_router_ip)"
		log_info "AnGe-Panel 无损升级完成（UCI 端口 ${PORT} 与数据目录 ${DATA_DIR} 均已保留）。"
		if [ "$was_running" = 1 ]; then
			log_info "访问地址: http://${lan_ip}:${PORT}"
		else
			log_info "服务保持停止，自启设置未变更。"
		fi
		;;

	install)
		load_uci_defaults
		PORT="${PORT:-3005}"
		DATA_DIR="${DATA_DIR:-/etc/ange-panel}"
		LOG_FILE="${LOG_FILE:-0}"
		prompt_if_interactive
		if ! is_valid_port "$PORT"; then
			log_err "端口号非法: '${PORT}'（须为 1–65535 整数）。"
			exit 1
		fi
		check_listen_port
		check_flash_space "$DATA_DIR"
		mkdir -p "$DATA_DIR"
		install_binary
		install_seed_data
		write_uci_config
		write_procd_init
		install_luci_ui
		start_service_if_needed || { log_err "服务启用、启动或运行检查失败。"; exit 1; }
		rm -f "$ACTIVE_BIN_DIR/previous"
		lan_ip="$(detect_router_ip)"
		log_info "=============================================="
		log_info "AnGe-Panel OpenWrt 安装成功！"
		if [ "$fresh_install" = 1 ] || [ "$was_running" = 1 ]; then
			log_info "访问地址:   http://${lan_ip}:${PORT}"
		else
			log_info "服务保持停止，自启设置未变更。"
		fi
		log_info "数据目录:   ${DATA_DIR}"
		log_info "默认账号:   admin / admin（首次登录后请立即修改密码）"
		log_info "修改端口:   uci set ange-panel.main.port='8080' && uci commit ange-panel && /etc/init.d/ange-panel restart"
		log_info "查看日志:   logread -e ange-panel"
		log_info "重置密码:   ${BIN_PATH} -data-dir ${DATA_DIR} -password-reset"
		log_info "=============================================="
		;;
esac
