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
