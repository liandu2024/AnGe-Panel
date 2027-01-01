#!/bin/sh
set -eu

# AnGe-Panel Linux 一键安装 / 升级 / 修改端口 / 卸载脚本
# 支持 systemd (Ubuntu/Debian/CentOS/Rocky/Fedora/Arch/Armbian/飞牛/PVE 等) 与 OpenRC (Alpine)
# 用法示例:
#   curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh
#   curl -fsSL https://panel.angeworld.cc/dl/install-linux.sh | sudo sh   # 国内直连 GitHub 不畅时的官方备用入口
#   curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh -s -- --port 8080 --data-dir /opt/ange-panel
#   sudo sh install-linux.sh --set-port 8888
#   sudo sh install-linux.sh --upgrade
#   sudo sh install-linux.sh --upgrade --pro-key <Pro授权码>
#   sudo sh install-linux.sh --uninstall

REPO="${ANGE_REPO:-liandu2024/AnGe-Panel}"
GH_PROXY="${GH_PROXY:-}"
MIRROR_BASE="${ANGE_MIRROR_URL-https://panel.angeworld.cc/dl}"
PRO_KEY="${ANGE_PRO_KEY:-}"
BIN_PATH="/usr/local/bin/ange-panel"
ENV_FILE="/etc/default/ange-panel"
SYSTEMD_UNIT="/etc/systemd/system/ange-panel.service"
OPENRC_INIT="/etc/init.d/ange-panel"

ACTION="install"
PORT=""
HOST=""
DATA_DIR=""
VERSION="latest"
RESOLVED_VER=""
USE_MIRROR=0
LOCAL_BIN=""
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
AnGe-Panel Linux Installer & Manager

Usage:
  install-linux.sh [OPTIONS]

Actions (default: install):
  --upgrade                 Upgrade binary in-place (preserves data dir & custom port)
  --set-port <port>         Change listen port (1-65535), restart only if running
  --uninstall               Remove service and binary (keeps environment and data by default)
  --purge                   With --uninstall, also remove data directory and environment

Options:
  --port <port>             Custom HTTP listen port (default: 3005)
  --host <addr>             Custom bind host (default: empty, listens on all interfaces)
  --data-dir <dir>          Data directory (default: /opt/ange-panel)
  --version <ver|latest>    Release tag/version to install (default: latest)
  --gh-proxy <url>          Optional GitHub mirror prefix (or set GH_PROXY env)
  --mirror <url>            Official fallback mirror base URL (default: https://panel.angeworld.cc/dl; empty disables)
  --pro-key <license-key>   Pro license key to enable official mirror fallback during --upgrade (or ANGE_PRO_KEY env)
  --local-bin <path>        Install from a local prebuilt ange-panel binary
  --allow-unverified        Allow continuing if sha256sum/shasum is unavailable (not recommended)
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

require_root() {
	if [ "$(id -u)" -ne 0 ]; then
		log_err "请使用 root 权限运行本脚本（例如在命令前加 sudo）。"
		exit 1
	fi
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
			log_err "暂不支持的 CPU 架构: ${m}"
			exit 1
			;;
	esac
}

has_cmd() {
	command -v "$1" >/dev/null 2>&1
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
			wget -qO- --timeout=15 --tries=1 --max-redirect=0 --header="X-AnGe-License-Key: ${auth_key}" "$url"
		else
			wget -qO- --timeout=15 --tries=1 "$url"
		fi
	else
		log_err "未找到 curl 或 wget，请先安装其中之一。"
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
			wget -q --timeout=20 --tries=2 --max-redirect=0 --header="X-AnGe-License-Key: ${auth_key}" -O "$dst" "$url"
		else
			wget -q --timeout=20 --tries=2 -O "$dst" "$url"
		fi
	else
		log_err "未找到 curl 或 wget，请先安装其中之一。"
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
	init_sys="$(detect_init_system)"
	panel_ready && exit 0
	log_err "端口 ${PORT} 已被占用，未修改配置。"
	exit 1
)

detect_lan_ip() {
	if has_cmd hostname; then
		ip="$(hostname -I 2>/dev/null | awk '{print $1}')"
		[ -n "${ip:-}" ] && { printf '%s' "$ip"; return; }
	fi
	if has_cmd ip; then
		ip="$(ip -4 route get 1.1.1.1 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src") {print $(i+1); exit}}')"
		[ -n "${ip:-}" ] && { printf '%s' "$ip"; return; }
	fi
	printf '<服务器IP>'
}

is_safe_purge_dir() {
	d="${1:-}"
	[ -n "$d" ] || return 1
	case "$d" in
		/*) ;;
		*) return 1 ;;
	esac
	# 拒绝不存在的路径、符号链接和非规范路径，防止指向系统根目录被递归清除。
	[ -d "$d" ] && [ ! -L "$d" ] || return 1
	resolved="$(CDPATH= cd -P "$d" 2>/dev/null && pwd -P)" || return 1
	[ "$resolved" = "${d%/}" ] || return 1
	case "$resolved" in
		"/"|"/bin"|"/boot"|"/dev"|"/etc"|"/etc/default"|"/etc/init.d"|"/etc/systemd"|"/home"|"/lib"|"/lib64"|"/media"|"/mnt"|"/opt"|"/proc"|"/root"|"/run"|"/sbin"|"/srv"|"/sys"|"/tmp"|"/usr"|"/usr/bin"|"/usr/lib"|"/usr/local"|"/usr/local/bin"|"/usr/sbin"|"/usr/share"|"/var"|"/var/lib"|"/var/log"|"/www")
			return 1
			;;
	esac
	return 0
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
			log_warn "当前系统缺少 sha256sum/shasum，已按 --allow-unverified 跳过 ${label} 完整性校验。"
			return 0
		fi
		log_err "当前系统缺少 sha256sum/shasum，无法校验 ${label} 完整性（如确认风险可加 --allow-unverified 跳过）。"
		exit 1
	fi
	if [ "$expected" != "$actual" ]; then
		log_err "${label} SHA256 校验失败！期望 ${expected}，实际 ${actual}"
		exit 1
	fi
	log_info "${label} SHA256 完整性校验通过。"
}

# Shared by systemd EnvironmentFile and OpenRC's POSIX shell. Read existing
# assignments as data, never execute the file from the installer.
quote_env_value() {
	case "$1" in
		*'
'*|*"$(printf '\r')"*) log_err "环境配置不能包含换行符。"; return 1 ;;
		*[!a-zA-Z0-9_./:-]*) printf '%s\n' "$1" | sed 's/[\\"$`]/\\&/g; s/^/"/; s/$/"/' ;;
		*) printf '%s' "$1" ;;
	esac
}

read_env_value() {
	case "$1" in
		\"*\") printf '%s\n' "$1" | sed 's/^"//; s/"$//; s/\\\([\\"$`]\)/\1/g' ;;
		\'*\') printf '%s\n' "$1" | sed "s/^'//; s/'$//" ;;
		*) printf '%s' "$1" ;;
	esac
}

check_env_values() {
	for value in "$DATA_DIR" "$HOST"; do
		quoted="$(quote_env_value "$value")" || return 1
		[ "$(read_env_value "$quoted")" = "$value" ] || { log_err "环境配置不能无损保存。"; return 1; }
	done
}

load_existing_env() {
	if [ -f "$ENV_FILE" ]; then
		while IFS= read -r line || [ -n "$line" ]; do
			case "$line" in
				ANGE_PORT=*) [ "$PORT_EXPLICIT" -eq 1 ] || PORT="$(read_env_value "${line#*=}")" ;;
				ANGE_HOST=*) [ -n "$HOST" ] || HOST="$(read_env_value "${line#*=}")" ;;
				ANGE_DATA_DIR=*) [ "$DATA_DIR_EXPLICIT" -eq 1 ] || DATA_DIR="$(read_env_value "${line#*=}")" ;;
			esac
		done < "$ENV_FILE"
	fi
}

confirmed_purge_dir() {
	# 不允许 --data-dir 覆盖已有安装的清除目标。缺少环境文件时必须显式指定目录。
	(
		expected="$DATA_DIR"
		if [ -f "$ENV_FILE" ]; then
			DATA_DIR=""
			DATA_DIR_EXPLICIT=0
			load_existing_env || exit 1
			[ "$expected" = "$DATA_DIR" ] || exit 1
		else
			[ "$DATA_DIR_EXPLICIT" -eq 1 ] || exit 1
		fi
		is_safe_purge_dir "$expected"
	)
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

write_env_file() {
	# 同目录一次性替换，临时文件从创建起就只允许 root 读写。
	(
		mkdir -p "$(dirname "$ENV_FILE")"
		umask 077
		tmp_env="$(mktemp "${ENV_FILE}.tmp.XXXXXX")"
		trap 'rm -f "$tmp_env"' EXIT
		trap 'exit 1' INT TERM
		data_value="$(quote_env_value "$DATA_DIR")"
		host_value="$(quote_env_value "$HOST")"
		if [ -f "$ENV_FILE" ]; then
			# 原地更新指定键，保留 ANGE_API_KEY_SECRET、ANGE_LOG_FILE、代理等用户自定义配置。
			# 仅显式指定端口时才写 ANGE_PORT，保留缺省键和空值对 conf.ini 的回退。
			have_data=0; have_port=0; have_host=0
			while IFS= read -r line || [ -n "$line" ]; do
				case "$line" in
					ANGE_DATA_DIR=*) have_data=1; line="ANGE_DATA_DIR=$data_value" ;;
					ANGE_HOST=*) have_host=1; line="ANGE_HOST=$host_value" ;;
					ANGE_PORT=*)
						have_port=1
						[ "$PORT_EXPLICIT" -eq 0 ] || line="ANGE_PORT=$PORT"
						;;
				esac
				printf '%s\n' "$line"
			done < "$ENV_FILE" > "$tmp_env"
			[ "$have_data" -eq 1 ] || printf 'ANGE_DATA_DIR=%s\n' "$data_value" >> "$tmp_env"
			[ "$have_host" -eq 1 ] || printf 'ANGE_HOST=%s\n' "$host_value" >> "$tmp_env"
			if [ "$PORT_EXPLICIT" -eq 1 ] && [ "$have_port" -eq 0 ]; then
				printf 'ANGE_PORT=%s\n' "$PORT" >> "$tmp_env"
			fi
		else
			cat > "$tmp_env" <<EOF
# AnGe-Panel 运行环境配置
# 修改后执行: systemctl restart ange-panel (或 rc-service ange-panel restart)
# 若希望改由 ${DATA_DIR}/conf/conf.ini 中的 http_port 控制端口，将下方 ANGE_PORT 留空即可。
ANGE_DATA_DIR=${data_value}
ANGE_PORT=${PORT}
ANGE_HOST=${host_value}
ANGE_LOG_FILE=false
EOF
		fi
		chmod 0600 "$tmp_env"
		mv -f "$tmp_env" "$ENV_FILE"
		trap - EXIT
	)
}

detect_init_system() {
	if has_cmd systemctl && [ -d /run/systemd/system ]; then
		printf 'systemd'
	elif has_cmd rc-service && [ -d /etc/init.d ]; then
		printf 'openrc'
	else
		printf 'none'
	fi
}

# 管理器已返回时，旧进程仍可能在退出。无法检查时也不移除文件。
wait_panel_stopped() {
	attempt=0
	while :; do
		rc=0
		if command -v pidof >/dev/null 2>&1; then
			pidof ange-panel >/dev/null || rc=$?
		elif command -v pgrep >/dev/null 2>&1; then
			pgrep -x ange-panel >/dev/null || rc=$?
		else
			return 1
		fi
		[ "$rc" -eq 1 ] && return 0
		[ "$rc" -eq 0 ] && [ "$attempt" -lt 16 ] || return 1
		attempt=$((attempt + 1))
		sleep 1
	done
}

stop_for_uninstall() {
	case "$init_sys" in
		systemd)
			rc=0
			state="$(systemctl is-active ange-panel)" || rc=$?
			case "$state:$rc" in
				inactive:3|failed:3) ;;
				unknown:4|inactive:4) [ ! -e "$SYSTEMD_UNIT" ] || return 1 ;;
				active:0|reloading:0|activating:3|deactivating:3)
					systemctl stop ange-panel || return 1
					rc=0
					state="$(systemctl is-active ange-panel)" || rc=$?
					[ "$state:$rc" = inactive:3 ] || [ "$state:$rc" = failed:3 ] || return 1
					;;
				*) return 1 ;;
			esac
			;;
		openrc)
			if [ -e "$OPENRC_INIT" ]; then
				rc=0
				rc-service ange-panel status >/dev/null || rc=$?
				if [ "$rc" -eq 0 ]; then
					rc-service ange-panel stop || return 1
					rc-service ange-panel status >/dev/null || rc=$?
				fi
				[ "$rc" -eq 3 ] || return 1
			fi
			;;
		*)
			[ ! -e "$SYSTEMD_UNIT" ] && [ ! -e "$OPENRC_INIT" ] || return 1
			;;
	esac
	wait_panel_stopped
}

install_service_files() {
	init_sys="$(detect_init_system)"
	case "$init_sys" in
		systemd)
			# 旧版安装器会创建专用用户。升级不能把现有服务改成以 root 身份运行。
			service_identity=""
			if [ -f "$SYSTEMD_UNIT" ]; then
				service_identity="$(awk '
					/^[[:space:]]*\[/ { in_service = ($0 ~ /^[[:space:]]*\[Service\][[:space:]]*$/) }
					in_service && /^[[:space:]]*(User|Group)[[:space:]]*=/ { print }
				' "$SYSTEMD_UNIT")"
			fi
			unit_dir="$(printf '%s\n' "$DATA_DIR" | sed 's/[\\"]/\\&/g; s/%/%%/g')"
			cat > "$SYSTEMD_UNIT" <<EOF
[Unit]
Description=AnGe-Panel - Modern Website Navigation & Bookmarks Panel
Documentation=https://github.com/${REPO}
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
${service_identity}
Environment="ANGE_DATA_DIR=${unit_dir}"
Environment="ANGE_LOG_FILE=false"
EnvironmentFile=-${ENV_FILE}
ExecStart=${BIN_PATH}
Restart=on-failure
RestartSec=5s
TimeoutStopSec=15s
LimitNOFILE=65535
NoNewPrivileges=true

[Install]
WantedBy=multi-user.target
EOF
			chmod 0644 "$SYSTEMD_UNIT"
			systemctl daemon-reload
			[ "$fresh_install" = 0 ] || systemctl enable ange-panel
			;;
		openrc)
			cat > "$OPENRC_INIT" <<EOF
#!/sbin/openrc-run

name="ange-panel"
description="AnGe-Panel Web Navigation & Bookmarks Panel"
command="${BIN_PATH}"
command_background="yes"
pidfile="/run/\${RC_SVCNAME}.pid"
output_logger="logger -t ange-panel"
error_logger="logger -t ange-panel -p daemon.err"

depend() {
	need net
	after firewall
}

start_pre() {
	if [ -f "${ENV_FILE}" ]; then
		set -a
		. "${ENV_FILE}"
		set +a
	fi
	checkpath -d -m 0755 "\${ANGE_DATA_DIR:-/opt/ange-panel}"
}
EOF
			chmod 0755 "$OPENRC_INIT"
			[ "$fresh_install" = 0 ] || rc-update add ange-panel default
			;;
		*)
			log_warn "未检测到 systemd 或 OpenRC，已安装二进制至 ${BIN_PATH}，可手动运行："
			log_warn "  ${BIN_PATH} -data-dir ${DATA_DIR} -port ${PORT}"
			;;
	esac
}

restart_service() {
	init_sys="$(detect_init_system)"
	case "$init_sys" in
		systemd)
			systemctl restart ange-panel
			;;
		openrc)
			rc-service ange-panel restart
			;;
		*)
			log_warn "未检测到 systemd/OpenRC，请手动重启 AnGe-Panel 进程以应用新配置。"
			;;
	esac
}

# 备份完整环境文件，保留原端口缺省、空值、权限及其他自定义项。
change_listen_port() (
	saved_env=""
	if [ -f "$ENV_FILE" ]; then
		saved_env="$(mktemp "${ENV_FILE}.port.XXXXXX")"
		cp -p "$ENV_FILE" "$saved_env" || { rm -f "$saved_env"; exit 1; }
	fi
	restarting=0
	rollback_port() {
		trap - EXIT INT TERM
		if [ -n "$saved_env" ]; then
			mv -f "$saved_env" "$ENV_FILE" || { log_err "原配置恢复失败，备份保留在 $saved_env"; return 1; }
		else
			rm -f "$ENV_FILE" || { log_err "无法恢复原环境配置。"; return 1; }
		fi
		log_warn "修改端口失败，已恢复原配置。"
		if [ "$restarting" = 1 ]; then
			PORT_EXPLICIT=0
			PORT=""
			load_existing_env
			restart_service && wait_panel_ready || { log_err "原服务未恢复，请检查服务日志。"; return 1; }
		fi
	}
	trap rollback_port EXIT
	trap 'exit 1' INT TERM
	write_env_file
	if [ "$was_running" = 1 ]; then
		restarting=1
		restart_service
		wait_panel_ready
	fi
	trap - EXIT INT TERM
	[ -z "$saved_env" ] || rm -f "$saved_env"
)

print_firewall_hint() {
	p="$1"
	if has_cmd ufw && ufw status 2>/dev/null | grep -qi "Status: active"; then
		log_info "检测到 UFW 防火墙已开启，如需外部访问请放行端口：sudo ufw allow ${p}/tcp"
	elif has_cmd firewall-cmd && firewall-cmd --state >/dev/null 2>&1; then
		log_info "检测到 firewalld 已开启，如需外部访问请放行端口：sudo firewall-cmd --permanent --add-port=${p}/tcp && sudo firewall-cmd --reload"
	fi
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

# 升级时不操作自启链接。运行和自启彼此独立，手动启动的服务也应恢复。
read_service_state() {
	init_sys="$(detect_init_system)"
	was_running=0
	rc=0
	case "$init_sys" in
		systemd)
			state="$(systemctl is-active ange-panel)" || rc=$?
			case "$state:$rc" in
				active:0|reloading:0) was_running=1 ;;
				inactive:3|failed:3) ;;
				unknown:4|inactive:4) [ ! -e "$SYSTEMD_UNIT" ] || return 1 ;;
				*) return 1 ;;
			esac ;;
		openrc)
			if [ -e "$OPENRC_INIT" ]; then
				rc-service ange-panel status >/dev/null || rc=$?
				case "$rc" in 0) was_running=1 ;; 3) ;; *) return 1 ;; esac
			fi ;;
	esac
}

prepare_service() {
	read_service_state || return 1
	fresh_install=0
	if [ "$ACTION" = install ] && [ ! -e "$SYSTEMD_UNIT" ] && [ ! -e "$OPENRC_INIT" ] && [ "$was_running" = 0 ]; then
		fresh_install=1
	fi
	if [ "$init_sys" != none ]; then
		if [ "$was_running" = 1 ]; then
			stop_for_uninstall || return 1
		elif [ "$fresh_install" = 0 ]; then
			wait_panel_stopped || return 1
		fi
	fi
}

panel_pid() {
	case "$init_sys" in
		systemd)
			systemctl is-active --quiet ange-panel >/dev/null || return 1
			main_pid="$(systemctl show ange-panel -p MainPID)" || return 1
			printf '%s' "${main_pid#MainPID=}" ;;
		openrc)
			rc-service ange-panel status >/dev/null || return 1
			cat /run/ange-panel.pid ;;
		*) return 1 ;;
	esac
}

start_service_if_needed() {
	[ "$fresh_install" = 1 ] || [ "$was_running" = 1 ] || return 0
	case "$init_sys" in
		systemd) systemctl start ange-panel || return 1 ;;
		openrc) rc-service ange-panel start || return 1 ;;
		*) return 0 ;;
	esac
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

	tmp_dir="$(mktemp -d "${TMPDIR:-/tmp}/ange-install.XXXXXX")"
	ACTIVE_TMP_DIR="$tmp_dir"

	log_info "正在下载 AnGe-Panel v${ver} (linux/${arch})..."
	if ! download_release_asset "$ver" "$tarball" "${tmp_dir}/${tarball}"; then
		log_err "下载 AnGe-Panel v${ver} 安装包失败。"
		exit 1
	fi
	verify_sha256_strict "${tmp_dir}/${tarball}" "$ver" "$tarball" "${tmp_dir}/SHA256SUMS.txt" "二进制安装包"

	tar -xzf "${tmp_dir}/${tarball}" -C "$tmp_dir"
	if [ ! -f "${tmp_dir}/ange-panel" ]; then
		log_err "压缩包中未找到 ange-panel 可执行文件。"
		exit 1
	fi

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
		if [ "$use_move" -eq 1 ] && [ ! -d "${DATA_DIR}/uploads" ]; then
			mv "${src_root}/uploads" "${DATA_DIR}/uploads"
		else
			mkdir -p "${DATA_DIR}/uploads"
			(cd "${src_root}/uploads" && tar -cf - .) | (cd "${DATA_DIR}/uploads" && tar -xf -)
		fi
	fi
}

install_seed_data() {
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

	tmp_dir="$(mktemp -d "${TMPDIR:-/tmp}/ange-seed.XXXXXX")"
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

prompt_if_interactive() {
	if [ "$NON_INTERACTIVE" -eq 1 ] || [ ! -t 0 ]; then
		return
	fi
	if [ "$PORT_EXPLICIT" -eq 0 ]; then
		printf '请输入 Web 监听端口 [默认 %s]: ' "${PORT:-3005}"
		read -r input_port || true
		[ -n "${input_port:-}" ] && { PORT="$input_port"; PORT_EXPLICIT=1; }
	fi
	if [ "$DATA_DIR_EXPLICIT" -eq 0 ]; then
		printf '请输入数据存储目录 [默认 %s]: ' "${DATA_DIR:-/opt/ange-panel}"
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
		--version) VERSION="${2:-latest}"; shift 2 ;;
		--gh-proxy) GH_PROXY="${2:-}"; shift 2 ;;
		--mirror) MIRROR_BASE="${2:-}"; shift 2 ;;
		--pro-key) PRO_KEY="${2:-}"; shift 2 ;;
		--local-bin) LOCAL_BIN="${2:-}"; shift 2 ;;
		--allow-unverified) ALLOW_UNVERIFIED=1; shift ;;
		--non-interactive) NON_INTERACTIVE=1; shift ;;
		-h|--help) usage; exit 0 ;;
		*) log_err "未知参数: $1"; usage; exit 1 ;;
	esac
done

require_root

case "$ACTION" in
	uninstall)
		load_existing_env
		if [ "$PURGE" -eq 0 ]; then DATA_DIR="${DATA_DIR:-/opt/ange-panel}"; fi
		if [ "$PURGE" -eq 1 ] && ! confirmed_purge_dir; then
			log_err "数据目录不安全，已保留服务与配置，请核对路径。"
			exit 1
		fi
		init_sys="$(detect_init_system)"
		if ! stop_for_uninstall; then
			log_err "未能确认服务与进程已停止，已中止卸载并保留文件。"
			exit 1
		fi
		case "$init_sys" in
			systemd)
				if [ -e "$SYSTEMD_UNIT" ]; then
					systemctl disable ange-panel
					saved_unit="$(mktemp "${SYSTEMD_UNIT}.uninstall.XXXXXX")"
					mv -f "$SYSTEMD_UNIT" "$saved_unit"
					if ! systemctl daemon-reload; then
						mv -f "$saved_unit" "$SYSTEMD_UNIT"
						log_err "systemd 重载失败，已还原服务文件并中止卸载。"
						exit 1
					fi
					rm -f "$saved_unit"
				fi
				;;
			openrc)
				if [ -L /etc/runlevels/default/ange-panel ]; then
					rc-update del ange-panel default
				fi
				rm -f "$OPENRC_INIT"
				;;
		esac
		rm -f "$BIN_PATH"
		if [ "$PURGE" -eq 1 ]; then
			# 停止服务后再次校验，清除失败时保留配置以便重试。禁止跨文件系统删除。
			if ! confirmed_purge_dir ||
				! find "$DATA_DIR" -xdev -depth ! -type d -exec rm -f {} \; ||
				! find "$DATA_DIR" -xdev -depth -type d -exec rmdir {} \; ||
				[ -e "$DATA_DIR" ] || [ -L "$DATA_DIR" ]; then
				log_err "未能完全清除数据目录，已保留配置，请检查路径和文件权限。"
				exit 1
			fi
			rm -f "$ENV_FILE"
			log_info "已清除环境配置与数据目录: ${DATA_DIR}"
		else
			log_info "已卸载服务与二进制，环境配置与数据目录已保留: ${DATA_DIR}"
		fi
		log_info "AnGe-Panel 卸载完成。"
		;;

	set-port)
		if ! is_valid_port "$PORT"; then
			log_err "端口号非法: '${PORT}'（须为 1–65535 整数）。"
			exit 1
		fi
		load_existing_env
		DATA_DIR="${DATA_DIR:-/opt/ange-panel}"
		check_env_values
		check_listen_port
		read_service_state || { log_err "无法读取服务状态，未修改端口。"; exit 1; }
		change_listen_port
		if [ "$was_running" = 1 ]; then
			lan_ip="$(detect_lan_ip)"
			log_info "监听端口已更新为 ${PORT} 并已重启服务。"
			log_info "新访问地址: http://${lan_ip}:${PORT}"
		else
			log_info "监听端口已更新为 ${PORT}，下次启动服务时生效。"
		fi
		print_firewall_hint "$PORT"
		;;

	upgrade)
		load_existing_env
		DATA_DIR="${DATA_DIR:-/opt/ange-panel}"
		check_env_values
		if { [ "$PORT_EXPLICIT" -eq 1 ] || [ -n "$PORT" ]; } && ! is_valid_port "$PORT"; then
			log_err "当前配置的端口非法: '${PORT}'"
			exit 1
		fi
		[ "$PORT_EXPLICIT" -eq 0 ] || check_listen_port
		install_binary
		write_env_file
		install_service_files
		start_service_if_needed || { log_err "服务启用、启动或运行检查失败。"; exit 1; }
		rm -f "$ACTIVE_BIN_DIR/previous"
		lan_ip="$(detect_lan_ip)"
		if [ -n "$PORT" ]; then
			log_info "AnGe-Panel 无损升级完成（数据目录与端口 ${PORT} 均已保留）。"
			[ "$was_running" = 0 ] || log_info "访问地址: http://${lan_ip}:${PORT}"
		else
			log_info "AnGe-Panel 无损升级完成（数据目录与 conf.ini 自定义端口配置均已保留）。"
		fi
		;;

	install)
		load_existing_env
		DATA_DIR="${DATA_DIR:-/opt/ange-panel}"
		prompt_if_interactive
		check_env_values
		# 旧版直接使用 conf.ini，没有环境文件。保留其自定义端口。
		if [ ! -f "$ENV_FILE" ] && [ "$PORT_EXPLICIT" -eq 0 ] && [ ! -s "${DATA_DIR}/conf/conf.ini" ]; then PORT=3005; fi
		if { [ "$PORT_EXPLICIT" -eq 1 ] || [ -n "$PORT" ]; } && ! is_valid_port "$PORT"; then
			log_err "端口号非法: '${PORT}'（须为 1–65535 整数）。"
			exit 1
		fi
		[ -z "$PORT" ] || check_listen_port
		mkdir -p "$DATA_DIR"
		install_binary
		install_seed_data
		write_env_file
		install_service_files
		start_service_if_needed || { log_err "服务启用、启动或运行检查失败。"; exit 1; }
		rm -f "$ACTIVE_BIN_DIR/previous"
		sleep 1
		lan_ip="$(detect_lan_ip)"
		log_info "=============================================="
		log_info "AnGe-Panel 安装成功！"
		if [ -n "$PORT" ]; then
			log_info "访问地址:   http://${lan_ip}:${PORT}"
		else
			log_info "已保留 conf.ini 的监听端口设置。"
		fi
		log_info "数据目录:   ${DATA_DIR}"
		log_info "默认账号:   admin / admin（首次登录后请立即修改密码）"
		log_info "修改端口:   sudo sh install-linux.sh --set-port <新端口>"
		log_info "查看日志:   journalctl -u ange-panel -f"
		log_info "重置密码:   sudo ${BIN_PATH} -data-dir ${DATA_DIR} -password-reset"
		log_info "=============================================="
		if [ -n "$PORT" ]; then print_firewall_hint "$PORT"; fi
		;;
esac
