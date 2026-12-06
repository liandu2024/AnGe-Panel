(function () {
  if (typeof window === 'undefined' || window.__ANGE_PANEL_EXT_BRIDGE__) {
    return
  }
  window.__ANGE_PANEL_EXT_BRIDGE__ = true

  var CHANNEL = 'ange-panel-extension-bridge'
  var VERSION = 1
  var AUTH_KEY = 'AUTH_TOKEN'
  var APP_SETTING_KEY = 'appSetting'
  var PANEL_STORAGE_KEY = 'panelStorage'
  var lastToken = null
  var lastSettingsSig = ''
  var toastedPairKey = ''

  function readAuthSession() {
    try {
      var raw = window.localStorage.getItem(AUTH_KEY)
      if (!raw) {
        return null
      }
      var parsed = JSON.parse(raw)
      if (!parsed || typeof parsed !== 'object') {
        return null
      }
      if (parsed.expire !== null && typeof parsed.expire === 'number' && parsed.expire < Date.now()) {
        return null
      }
      var data = parsed.data
      if (!data || typeof data.token !== 'string' || !data.token.trim()) {
        return null
      }
      var userInfo = data.userInfo && typeof data.userInfo === 'object' ? data.userInfo : null
      return {
        token: data.token.trim(),
        username: userInfo && (userInfo.name || userInfo.username) ? String(userInfo.name || userInfo.username) : '',
      }
    }
    catch (_) {
      return null
    }
  }

  function normalizePanelTheme(raw) {
    if (raw === 'light' || raw === 'dark') {
      return raw
    }
    return 'system'
  }

  function normalizePanelLang(raw) {
    if (raw === 'zh-CN' || raw === 'zh-TW' || raw === 'en-US') {
      return raw
    }
    return 'system'
  }

  function readAppSetting() {
    try {
      var raw = window.localStorage.getItem(APP_SETTING_KEY)
      if (!raw) {
        return { theme: 'system', language: 'system' }
      }
      var parsed = JSON.parse(raw)
      var data = parsed && typeof parsed === 'object' && parsed.data && typeof parsed.data === 'object'
        ? parsed.data
        : parsed
      return {
        theme: normalizePanelTheme(data && data.theme),
        language: normalizePanelLang(data && data.language),
      }
    }
    catch (_) {
      return { theme: 'system', language: 'system' }
    }
  }

  function readPanelRadius() {
    try {
      var raw = window.localStorage.getItem(PANEL_STORAGE_KEY)
      if (!raw) {
        return {}
      }
      var parsed = JSON.parse(raw)
      var cfg = parsed && typeof parsed === 'object' && parsed.data && parsed.data.panelConfig
        ? parsed.data.panelConfig
        : (parsed && parsed.panelConfig)
      if (!cfg || typeof cfg !== 'object') {
        return {}
      }
      var out = {}
      if (typeof cfg.globalRadiusEnabled === 'boolean') {
        out.globalRadiusEnabled = cfg.globalRadiusEnabled
      }
      if (typeof cfg.globalRadiusPx === 'number' && isFinite(cfg.globalRadiusPx)) {
        out.globalRadiusPx = Math.max(0, Math.min(30, Math.round(cfg.globalRadiusPx)))
      }
      return out
    }
    catch (_) {
      return {}
    }
  }

  function detectLang() {
    var app = readAppSetting()
    if (app.language !== 'system') {
      return app.language
    }
    try {
      var htmlLang = (document.documentElement.getAttribute('lang') || '').trim()
      if (htmlLang) {
        return htmlLang
      }
    }
    catch (_) {}
    return navigator.language || 'zh-CN'
  }

  function detectDark() {
    var app = readAppSetting()
    if (app.theme === 'dark') {
      return true
    }
    if (app.theme === 'light') {
      return false
    }
    try {
      if (document.documentElement.classList.contains('dark')) {
        return true
      }
      return Boolean(window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches)
    }
    catch (_) {
      return false
    }
  }

  function showToast(message, actionText, onAction) {
    try {
      var old = document.getElementById('ange-ext-bridge-toast')
      if (old && old.parentNode) {
        old.parentNode.removeChild(old)
      }
      var isDark = detectDark()
      var el = document.createElement('div')
      el.id = 'ange-ext-bridge-toast'
      el.setAttribute('role', 'status')
      el.style.cssText = [
        'position:fixed',
        'top:16px',
        'right:16px',
        'z-index:2147483640',
        'display:flex',
        'align-items:center',
        'gap:10px',
        'padding:10px 14px',
        'border-radius:var(--sp-ui-radius-sm,13px)',
        'font-family:var(--sp-font-sans,Geist,-apple-system,PingFang SC,Noto Sans SC,sans-serif)',
        'font-size:13px',
        'line-height:1.4',
        'box-shadow:var(--sp-shadow-md,0 8px 20px rgba(15,23,42,0.10))',
        'transition:opacity 160ms cubic-bezier(0.16,1,0.3,1),transform 160ms cubic-bezier(0.16,1,0.3,1)',
        'opacity:0',
        'transform:translateY(-6px)',
        isDark
          ? 'background:var(--sp-surface,#1E2530);color:var(--sp-ink,#F3F6FA);border:1px solid var(--sp-border,rgba(255,255,255,0.14))'
          : 'background:var(--sp-surface,#FFFFFF);color:var(--sp-ink,#111827);border:1px solid var(--sp-border,#D5DCE6)',
      ].join(';')

      var dot = document.createElement('span')
      dot.style.cssText = [
        'width:7px',
        'height:7px',
        'border-radius:var(--sp-ui-radius-pill,999px)',
        'flex-shrink:0',
        isDark ? 'background:var(--sp-accent,#2DD4BF)' : 'background:var(--sp-accent,#0F766E)',
      ].join(';')
      el.appendChild(dot)

      var text = document.createElement('span')
      text.textContent = message
      el.appendChild(text)

      if (actionText && typeof onAction === 'function') {
        var btn = document.createElement('button')
        btn.type = 'button'
        btn.textContent = actionText
        btn.style.cssText = [
          'margin-left:4px',
          'padding:4px 10px',
          'border-radius:var(--sp-ui-radius-xs,11px)',
          'border:none',
          'cursor:pointer',
          'font-size:12px',
          'font-weight:500',
          isDark
            ? 'background:var(--sp-accent-tint,rgba(45,212,191,0.15));color:var(--sp-accent,#2DD4BF)'
            : 'background:var(--sp-accent-tint,rgba(15,118,110,0.10));color:var(--sp-accent,#0F766E)',
        ].join(';')
        btn.addEventListener('click', function () {
          onAction()
          if (el.parentNode) {
            el.parentNode.removeChild(el)
          }
        })
        el.appendChild(btn)
      }

      document.body.appendChild(el)
      window.requestAnimationFrame(function () {
        el.style.opacity = '1'
        el.style.transform = 'translateY(0)'
      })

      window.setTimeout(function () {
        el.style.opacity = '0'
        el.style.transform = 'translateY(-6px)'
        window.setTimeout(function () {
          if (el.parentNode) {
            el.parentNode.removeChild(el)
          }
        }, 200)
      }, actionText ? 5000 : 3200)
    }
    catch (_) {}
  }

  function postToExtension(payload) {
    try {
      window.postMessage(
        Object.assign({ channel: CHANNEL, v: VERSION, origin: window.location.origin }, payload),
        window.location.origin
      )
    }
    catch (_) {}
  }

  function buildSettingsSig(app, radius) {
    return [
      app.theme,
      app.language,
      typeof radius.globalRadiusEnabled === 'boolean' ? String(radius.globalRadiusEnabled) : '',
      typeof radius.globalRadiusPx === 'number' ? String(radius.globalRadiusPx) : '',
    ].join('|')
  }

  function syncSettings(force) {
    var app = readAppSetting()
    var radius = readPanelRadius()
    var sig = buildSettingsSig(app, radius)
    if (!force && sig === lastSettingsSig) {
      return
    }
    lastSettingsSig = sig
    postToExtension({
      type: 'ANGE_PANEL_SETTINGS',
      theme: app.theme,
      language: app.language,
      globalRadiusEnabled: radius.globalRadiusEnabled,
      globalRadiusPx: radius.globalRadiusPx,
    })
  }

  function syncSession(forceAnnounce) {
    var session = readAuthSession()
    var app = readAppSetting()
    var radius = readPanelRadius()
    if (session && session.token) {
      if (forceAnnounce || session.token !== lastToken) {
        lastToken = session.token
        lastSettingsSig = buildSettingsSig(app, radius)
        postToExtension({
          type: 'ANGE_PANEL_SESSION',
          token: session.token,
          username: session.username,
          language: app.language,
          theme: app.theme,
          globalRadiusEnabled: radius.globalRadiusEnabled,
          globalRadiusPx: radius.globalRadiusPx,
        })
      }
      return
    }
    if (lastToken !== null) {
      lastToken = null
      postToExtension({ type: 'ANGE_PANEL_LOGOUT' })
    }
  }

  try {
    var origSet = Storage.prototype.setItem
    var origRemove = Storage.prototype.removeItem
    var origClear = Storage.prototype.clear

    Storage.prototype.setItem = function (k, v) {
      origSet.apply(this, arguments)
      if (this === window.localStorage) {
        if (k === AUTH_KEY) {
          window.setTimeout(function () { syncSession(false) }, 30)
        }
        else if (k === APP_SETTING_KEY || k === PANEL_STORAGE_KEY) {
          window.setTimeout(function () { syncSettings(false) }, 30)
        }
      }
    }
    Storage.prototype.removeItem = function (k) {
      origRemove.apply(this, arguments)
      if (this === window.localStorage) {
        if (k === AUTH_KEY) {
          window.setTimeout(function () { syncSession(false) }, 30)
        }
        else if (k === APP_SETTING_KEY || k === PANEL_STORAGE_KEY) {
          window.setTimeout(function () { syncSettings(false) }, 30)
        }
      }
    }
    Storage.prototype.clear = function () {
      origClear.apply(this, arguments)
      if (this === window.localStorage) {
        window.setTimeout(function () {
          syncSession(false)
          syncSettings(false)
        }, 30)
      }
    }
  }
  catch (_) {}

  window.addEventListener('storage', function (e) {
    if (!e || e.key === null || e.key === AUTH_KEY) {
      syncSession(false)
    }
    if (!e || e.key === null || e.key === APP_SETTING_KEY || e.key === PANEL_STORAGE_KEY) {
      syncSettings(false)
    }
  })

  window.addEventListener('message', function (event) {
    if (!event || event.source !== window || event.origin !== window.location.origin) {
      return
    }
    var msg = event.data
    if (!msg || typeof msg !== 'object' || msg.channel !== CHANNEL) {
      return
    }
    if (msg.type === 'ANGE_EXT_PROBE') {
      syncSession(true)
      syncSettings(true)
      return
    }
    if (msg.type === 'ANGE_EXT_CONNECTED') {
      var pairKey = window.location.origin + '|' + (lastToken || '')
      if ((msg.isNewConnection || msg.switched) && toastedPairKey !== pairKey) {
        toastedPairKey = pairKey
        var lang = detectLang().toLowerCase()
        var text = msg.switched
          ? (lang.indexOf('en') === 0 ? 'Browser extension switched to this panel' : '浏览器扩展已切换连接至当前面板')
          : (lang.indexOf('en') === 0 ? 'Browser extension connected automatically' : '已自动连接浏览器扩展')
        showToast(text)
      }
      return
    }
    if (msg.type === 'ANGE_EXT_DATA_UPDATED') {
      try {
        window.dispatchEvent(new CustomEvent('ange-panel:extension-sync', { detail: msg }))
      }
      catch (_) {}
      var isLoginPage = (window.location.hash || '').indexOf('/login') !== -1
      if (isLoginPage) {
        return
      }
      var hasOpenModal = Boolean(document.querySelector('.n-modal-mask, .n-dialog, [role="dialog"]'))
      if (document.hidden && !hasOpenModal) {
        var onVisible = function () {
          if (!document.hidden) {
            document.removeEventListener('visibilitychange', onVisible)
            if (!document.querySelector('.n-modal-mask, .n-dialog, [role="dialog"]')) {
              window.location.reload()
            }
          }
        }
        document.addEventListener('visibilitychange', onVisible)
        return
      }
      var l = detectLang().toLowerCase()
      var msgText = l.indexOf('en') === 0 ? 'New bookmarks synced from extension' : '浏览器扩展已同步新内容'
      var btnText = l.indexOf('en') === 0 ? 'Refresh' : '刷新查看'
      showToast(msgText, btnText, function () {
        window.location.reload()
      })
    }
  })

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', function () {
      syncSession(true)
      syncSettings(true)
    })
  }
  else {
    syncSession(true)
    syncSettings(true)
  }
})()
