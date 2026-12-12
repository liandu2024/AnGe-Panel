#!/bin/sh
set -eu

# AnGe-Panel OpenWrt 一键安装 / 升级 / 修改端口 / 卸载脚本
# 兼容 OpenWrt 21.02–24.10+ / Snapshot (opkg & apk) / ImmortalWrt / iStoreOS
# 严格 POSIX sh，适配 BusyBox ash，默认使用内存系统日志 (logread) 避免磨损路由器 Flash
# 用法示例:
#   sh install-openwrt.sh
#   sh install-openwrt.sh --port 8080 --data-dir /etc/ange-panel
#   sh install-openwrt.sh --set-port 8888
#   sh install-openwrt.sh --upgrade
#   sh install-openwrt.sh --uninstall

REPO="${ANGE_REPO:-liandu2024/AnGe-Panel}"
GH_PROXY="${GH_PROXY:-}"
BIN_PATH="/usr/bin/ange-panel"
INIT_SCRIPT="/etc/init.d/ange-panel"
UCI_CONFIG="/etc/config/ange-panel"

ACTION="install"
PORT=""
HOST=""
DATA_DIR=""
LOG_FILE=""
VERSION="latest"
LOCAL_BIN=""
INSTALL_LUCI="auto"
NON_INTERACTIVE=0
PURGE=0
PORT_EXPLICIT=0
DATA_DIR_EXPLICIT=0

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
  --set-port <port>         Update UCI port (1-65535) and restart service
  --uninstall               Remove service, binary and LuCI files (keeps data dir)
  --purge                   With --uninstall, also remove UCI config & data dir

Options:
  --port <port>             Custom HTTP listen port (default: 3005)
  --host <addr>             Custom bind address (default: empty, listens on all)
  --data-dir <dir>          Data directory (default: /etc/ange-panel)
  --log-file <0|1>          Write local log file (default: 0, stdout/logread only)
  --with-luci               Force install LuCI web UI (Services -> AnGe-Panel)
  --no-luci                 Skip installing LuCI web UI
  --version <ver|latest>    Release version to install (default: latest)
  --gh-proxy <url>          Optional GitHub mirror prefix (or set GH_PROXY env)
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
	if has_cmd curl; then
		curl -fsSL --connect-timeout 15 --max-time 60 "$url"
	elif has_cmd wget; then
		wget -qO- "$url"
	elif has_cmd uclient-fetch; then
		uclient-fetch -qO- "$url"
	else
		log_err "未找到 curl / wget / uclient-fetch。"
		exit 1
	fi
}

http_download() {
	url="$1"
	dst="$2"
	if has_cmd curl; then
		curl -fSL --connect-timeout 15 --retry 2 -o "$dst" "$url"
	elif has_cmd wget; then
		wget -q -O "$dst" "$url"
	elif has_cmd uclient-fetch; then
		uclient-fetch -q -O "$dst" "$url"
	else
		log_err "未找到 curl / wget / uclient-fetch。"
		exit 1
	fi
}

sha256_file() {
	f="$1"
	if has_cmd sha256sum; then
		sha256sum "$f" | awk '{print $1}'
	else
		printf ''
	fi
}

check_flash_space() {
	target_path="$1"
	check_dir="$target_path"
	while [ ! -d "$check_dir" ] && [ "$check_dir" != "/" ]; do
		check_dir="$(dirname "$check_dir")"
	done
	avail_kb="$(df -k "$check_dir" 2>/dev/null | awk 'NR==2 {print $4}')"
	case "${avail_kb:-}" in
		''|*[!0-9]*) return 0 ;;
	esac
	if [ "$avail_kb" -lt 25600 ]; then
		avail_mb="$((avail_kb / 1024))"
		log_warn "路径 ${check_dir} 剩余空间仅约 ${avail_mb}MB，建议将 --data-dir 指向外挂 U 盘或大分区（如 /mnt/sda1/ange-panel）。"
	fi
}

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

resolve_version() {
	if [ "$VERSION" != "latest" ]; then
		printf '%s' "${VERSION#v}"
		return
	fi
	api_url="https://api.github.com/repos/${REPO}/releases/latest"
	tag="$(http_get_text "$api_url" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
	if [ -z "$tag" ]; then
		log_err "无法从 GitHub 获取最新版本号，请使用 --version <版本号> 指定或设置 GH_PROXY。"
		exit 1
	fi
	printf '%s' "${tag#v}"
}

install_binary() {
	if [ -n "$LOCAL_BIN" ]; then
		[ -f "$LOCAL_BIN" ] || { log_err "本地二进制不存在: ${LOCAL_BIN}"; exit 1; }
		mkdir -p "$(dirname "$BIN_PATH")"
		cp "$LOCAL_BIN" "${BIN_PATH}.tmp"
		chmod 0755 "${BIN_PATH}.tmp"
		mv -f "${BIN_PATH}.tmp" "$BIN_PATH"
		log_info "已从本地文件安装二进制: ${BIN_PATH}"
		return
	fi

	arch="$(detect_arch)"
	ver="$(resolve_version)"
	proxy_prefix="$(normalize_proxy "$GH_PROXY")"
	tarball="ange-panel_${ver}_linux_${arch}.tar.gz"
	base_url="${proxy_prefix}https://github.com/${REPO}/releases/download/v${ver}"

	tmp_dir="$(mktemp -d /tmp/ange-owrt.XXXXXX)"
	trap 'rm -f "${tmp_dir}/ange-panel" "${tmp_dir}/${tarball}" "${tmp_dir}/SHA256SUMS.txt" 2>/dev/null || true; rmdir "${tmp_dir}" 2>/dev/null || true' EXIT

	log_info "正在下载 AnGe-Panel v${ver} (linux/${arch})..."
	http_download "${base_url}/${tarball}" "${tmp_dir}/${tarball}"

	if http_download "${base_url}/SHA256SUMS.txt" "${tmp_dir}/SHA256SUMS.txt" 2>/dev/null; then
		expected="$(awk -v f="$tarball" '$2 == f || $2 == "*"f {print $1; exit}' "${tmp_dir}/SHA256SUMS.txt")"
		actual="$(sha256_file "${tmp_dir}/${tarball}")"
		if [ -n "$expected" ] && [ -n "$actual" ] && [ "$expected" != "$actual" ]; then
			log_err "SHA256 校验失败！期望 ${expected}，实际 ${actual}"
			exit 1
		fi
		[ -n "$expected" ] && log_info "SHA256 完整性校验通过。"
	fi

	tar -xzf "${tmp_dir}/${tarball}" -C "$tmp_dir"
	[ -f "${tmp_dir}/ange-panel" ] || { log_err "压缩包中未找到 ange-panel 可执行文件。"; exit 1; }

	mkdir -p "$(dirname "$BIN_PATH")"
	mv -f "${tmp_dir}/ange-panel" "${BIN_PATH}.tmp"
	chmod 0755 "${BIN_PATH}.tmp"
	mv -f "${BIN_PATH}.tmp" "$BIN_PATH"
	log_info "已安装 AnGe-Panel v${ver} 至 ${BIN_PATH}"
}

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
		uci set ange-panel.main.enabled='1'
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

	mkdir -p /www/luci-static/resources/view /usr/share/luci/menu.d /usr/share/rpcd/acl.d

	cat > /usr/share/luci/menu.d/luci-app-ange-panel.json <<'EOF'
{
	"admin/services/ange-panel": {
		"title": "AnGe-Panel",
		"order": 60,
		"action": {
			"type": "view",
			"path": "ange-panel"
		},
		"depends": {
			"acl": [ "luci-app-ange-panel" ],
			"uci": { "ange-panel": true }
		}
	}
}
EOF

	cat > /usr/share/rpcd/acl.d/luci-app-ange-panel.json <<'EOF'
{
	"luci-app-ange-panel": {
		"description": "Grant UCI and procd service status access for AnGe-Panel",
		"read": {
			"ubus": {
				"service": [ "list" ]
			},
			"uci": [ "ange-panel" ]
		},
		"write": {
			"uci": [ "ange-panel" ]
		}
	}
}
EOF

	cat > /www/luci-static/resources/view/ange-panel.js <<'EOF'
'use strict';
'require view';
'require form';
'require poll';
'require rpc';
'require uci';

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
		? 'display:inline-block;padding:2px 10px;border-radius:999px;font-weight:600;color:#0f766e;background:#ccfbf1;'
		: 'display:inline-block;padding:2px 10px;border-radius:999px;font-weight:600;color:#64748b;background:#e2e8f0;';

	var statusLabel = isRunning ? _('运行中 (端口 %s)').format(port) : _('未运行');
	var openBtn = isRunning
		? E('a', {
			'class': 'btn cbi-button cbi-button-apply',
			'href': buildPanelUrl(port),
			'target': '_blank',
			'rel': 'noopener noreferrer',
			'style': 'margin-left:12px;'
		}, _('打开 AnGe-Panel 面板'))
		: E('span', {});

	return E('div', { 'style': 'display:flex;align-items:center;flex-wrap:wrap;gap:6px;' }, [
		E('span', { 'style': badgeStyle }, statusLabel),
		openBtn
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
		var isRunning = data[1];
		var currentPort = uci.get('ange-panel', 'main', 'port') || '3005';
		var m, s, o;

		m = new form.Map(
			'ange-panel',
			_('AnGe-Panel'),
			_('轻量级个人网站导航与网页收藏面板。修改端口或路径后点击「保存并应用」自动重载生效。')
		);

		s = m.section(form.TypedSection);
		s.anonymous = true;
		s.render = function () {
			poll.add(function () {
				return Promise.all([
					uci.load('ange-panel'),
					getServiceRunning()
				]).then(function (res) {
					var viewEl = document.getElementById('ange_panel_status');
					if (viewEl) {
						var p = uci.get('ange-panel', 'main', 'port') || '3005';
						L.dom.content(viewEl, renderStatus(res[1], p));
					}
				});
			});

			return E('div', { 'class': 'cbi-section', 'style': 'margin-bottom:16px;' }, [
				E('div', { 'id': 'ange_panel_status' }, renderStatus(isRunning, currentPort))
			]);
		};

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
		--version) VERSION="${2:-latest}"; shift 2 ;;
		--gh-proxy) GH_PROXY="${2:-}"; shift 2 ;;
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
		DATA_DIR="${DATA_DIR:-/etc/ange-panel}"
		if [ -x "$INIT_SCRIPT" ]; then
			"$INIT_SCRIPT" stop 2>/dev/null || true
			"$INIT_SCRIPT" disable 2>/dev/null || true
		fi
		rm -f "$BIN_PATH" "$INIT_SCRIPT" \
			/www/luci-static/resources/view/ange-panel.js \
			/usr/share/luci/menu.d/luci-app-ange-panel.json \
			/usr/share/rpcd/acl.d/luci-app-ange-panel.json
		rm -f /tmp/luci-indexcache /tmp/luci-indexcache.*.json 2>/dev/null || true
		[ -x /etc/init.d/rpcd ] && /etc/init.d/rpcd reload 2>/dev/null || true
		if [ "$PURGE" -eq 1 ]; then
			rm -f "$UCI_CONFIG"
			[ -d "$DATA_DIR" ] && find "$DATA_DIR" -depth -exec rm -f {} + 2>/dev/null || true
			[ -d "$DATA_DIR" ] && find "$DATA_DIR" -depth -type d -exec rmdir {} + 2>/dev/null || true
			log_warn "已按 --purge 清除 UCI 配置与数据目录: ${DATA_DIR}"
		else
			log_info "已卸载二进制与服务，保留 UCI 配置与数据目录: ${DATA_DIR}"
		fi
		log_info "AnGe-Panel 卸载完成。"
		;;

	set-port)
		if ! is_valid_port "$PORT"; then
			log_err "端口号非法: '${PORT}'（须为 1–65535 整数）。"
			exit 1
		fi
		load_uci_defaults
		DATA_DIR="${DATA_DIR:-/etc/ange-panel}"
		LOG_FILE="${LOG_FILE:-0}"
		write_uci_config
		[ -x "$INIT_SCRIPT" ] && { "$INIT_SCRIPT" stop >/dev/null 2>&1 || true; "$INIT_SCRIPT" start; }
		lan_ip="$(detect_router_ip)"
		log_info "监听端口已更新为 ${PORT} 并已重启服务。"
		log_info "新访问地址: http://${lan_ip}:${PORT}"
		;;

	upgrade)
		load_uci_defaults
		PORT="${PORT:-3005}"
		DATA_DIR="${DATA_DIR:-/etc/ange-panel}"
		LOG_FILE="${LOG_FILE:-0}"
		is_valid_port "$PORT" || { log_err "当前配置端口非法: '${PORT}'"; exit 1; }
		install_binary
		write_procd_init
		install_luci_ui
		"$INIT_SCRIPT" enable 2>/dev/null || true
		"$INIT_SCRIPT" stop >/dev/null 2>&1 || true
		"$INIT_SCRIPT" start
		lan_ip="$(detect_router_ip)"
		log_info "AnGe-Panel 无损升级完成（UCI 端口 ${PORT} 与数据目录 ${DATA_DIR} 均已保留）。"
		log_info "访问地址: http://${lan_ip}:${PORT}"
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
		check_flash_space "$DATA_DIR"
		mkdir -p "$DATA_DIR"
		install_binary
		write_uci_config
		write_procd_init
		install_luci_ui
		"$INIT_SCRIPT" enable 2>/dev/null || true
		"$INIT_SCRIPT" stop >/dev/null 2>&1 || true
		"$INIT_SCRIPT" start
		lan_ip="$(detect_router_ip)"
		log_info "=============================================="
		log_info "AnGe-Panel OpenWrt 安装成功！"
		log_info "访问地址:   http://${lan_ip}:${PORT}"
		log_info "数据目录:   ${DATA_DIR}"
		log_info "默认账号:   admin / admin（首次登录后请立即修改密码）"
		log_info "修改端口:   uci set ange-panel.main.port='8080' && uci commit ange-panel && /etc/init.d/ange-panel restart"
		log_info "查看日志:   logread -e ange-panel"
		log_info "重置密码:   ${BIN_PATH} -data-dir ${DATA_DIR} -password-reset"
		log_info "=============================================="
		;;
esac
