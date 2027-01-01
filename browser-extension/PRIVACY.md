# Privacy Policy — AnGe-Panel Browser Extension

**Last Updated**: 2026-12-13  
**Official Website**: https://panel.angeworld.cc  
**Official Downloads & Support**: https://github.com/liandu2024/AnGe-Panel  
**License**: https://github.com/liandu2024/AnGe-Panel/blob/main/LICENSE

---

## English

### 1. Overview
The **AnGe-Panel** browser extension is the official companion extension for self-hosted **AnGe-Panel** instances. It allows you to quickly save the active web page to your own AnGe-Panel dashboard and optionally sync selected browser bookmark folders.

**We do not collect, transmit, store, sell, or share any personal data, browsing history, bookmarks, credentials, or analytics with the developer or any third-party service.**

### 2. Data Stored Locally
All extension state is stored exclusively on your device via `chrome.storage.local`:
- The URL (origin) of the self-hosted AnGe-Panel instance you connect to.
- Your AnGe-Panel session authentication token and display username for that instance.
- UI preferences synchronized from your connected AnGe-Panel instance (theme, language, corner radius) and cached navigation group names.

### 3. Direct Communication With Your Self-Hosted Instance
The extension transmits user-initiated data **only** directly to the self-hosted AnGe-Panel URL that you pair with or manually configure (no data is ever routed through developer-operated servers, analytics SDKs, or advertising networks):
- **Quick Save / Context Menu (`browsingActivity`, `websiteContent`)**: Sends the active page title, URL, selected group, and favicon when you explicitly choose to save a page.
- **Bookmark Folder Sync (`bookmarksInfo`)**: Sends only the browser bookmarks and folder names that you explicitly select and confirm for sync.
- **Panel Pairing & Authentication (`authenticationInfo`)**: When you open your own AnGe-Panel page, the content script performs a same-origin `window.postMessage` handshake to pair your session token (or you may sign in manually in Settings) and synchronize UI appearance (theme, language, corner radius). On all non-AnGe-Panel web pages, the content script exits immediately without reading or modifying page content.
- **Extension Updates**:
  - **Firefox (AMO)**: Updates are managed exclusively by Mozilla Add-ons (AMO); the Firefox build makes zero GitHub update API requests.
  - **Chrome / Edge**: Optionally checks public release metadata on GitHub (`api.github.com`) or your connected AnGe-Panel server to notify you of new extension versions without sending personal data.

### 4. Permissions Explanation
- `tabs`: Reads the active tab's title and URL when you open the popup or use the context menu, and locates open AnGe-Panel tabs for automatic pairing and refresh notifications.
- `scripting`: Re-injects the lightweight local pairing bridge into already-open AnGe-Panel tabs after extension installation or update so you do not need to reload your dashboard manually; exits immediately on non-AnGe-Panel pages.
- `bookmarks`: Reads your browser bookmark tree only when you open the "Sync Bookmarks" view so you can choose which folders/items to sync.
- `favicon` *(Chrome / Edge only)*: Renders website icons locally via Chromium's built-in `/_favicon/` API without sending URLs to third-party icon proxies. Firefox builds omit this permission and reuse existing panel/open-tab icons or native text icons instead.
- `storage`: Stores your connected AnGe-Panel instance URL, session token, cached groups, and synced UI settings locally in the browser.
- `contextMenus`: Adds right-click menu shortcuts to save the current page or a link directly to your AnGe-Panel instance.
- `http://*/*` & `https://*/*`: Required because AnGe-Panel is self-hosted on arbitrary user-controlled domains, LAN IP addresses, and custom ports.

### 5. Data Deletion & Control
- You can disconnect and clear all stored session data at any time inside the extension's **Settings** page, or by uninstalling the extension.
- All network requests are sent directly from your browser to the self-hosted AnGe-Panel instance you configure. Official distribution packages, checksums, and licensing terms are published at https://github.com/liandu2024/AnGe-Panel.

### 6. Contact
If you have any privacy questions or concerns, please open an issue on GitHub:  
https://github.com/liandu2024/AnGe-Panel/issues

---

## 简体中文

### 1. 概述
**AnGe-Panel 浏览器扩展**是自托管面板 **AnGe-Panel** 的官方配套插件，用于将当前网页快捷收藏至您自行部署的 AnGe-Panel 站点，并支持由您手动勾选同步浏览器收藏夹目录。

**本扩展不收集、不上传、不出售、不向开发者或任何第三方共享您的个人身份信息、浏览记录、书签数据、账号凭据或使用统计。**

### 2. 本地存储的数据
扩展运行所需的全部数据仅保存在您本机浏览器的 `chrome.storage.local` 中：
- 您连接的自托管 AnGe-Panel 站点地址（Origin）；
- 该站点的登录会话令牌（Token）与用户名；
- 从已连接站点同步的界面外观配置（主题、语言、全局圆角）及分组名称缓存。

### 3. 仅与您自托管的实例直连通信
扩展发起的用户数据传输**仅直连**您已配对或手动配置的自托管 AnGe-Panel 实例地址（不包含任何开发者中转服务器、遥测统计或广告追踪）：
- **快捷收藏 / 右键菜单（`browsingActivity`、`websiteContent`）**：仅在您主动点击保存时，将当前网页的标题、链接、所选分组与图标发送至您的面板；
- **同步收藏夹（`bookmarksInfo`）**：仅在您进入同步页并手动勾选确认后，将选中的书签目录与网址同步至您的面板；
- **站点自动配对与认证（`authenticationInfo`）**：仅在您打开自己的 AnGe-Panel 页面时通过同源 `window.postMessage` 完成配对（或由您在设置中手动登录）并同步界面设置；在所有非 AnGe-Panel 网页上脚本立即退出，不读取也不修改页面内容；
- **版本更新机制**：
  - **Firefox（AMO 公开商店版）**：更新完全由 Mozilla AMO 自动托管，Firefox 版本不请求 GitHub 更新接口；
  - **Chrome / Edge 版**：可按需查询 GitHub 公开 Release 元数据或已连接面板的版本接口提示更新，不上传任何用户个人数据。

### 4. 权限用途说明
- `tabs`：用于获取当前活动标签页的标题与地址，以及检测已打开的 AnGe-Panel 标签页以完成安全配对和保存后实时刷新；
- `scripting`：在扩展安装或更新后，为已打开的 AnGe-Panel 标签页热补注入轻量本地配对桥接脚本，避免手动刷新页面；在所有非 AnGe-Panel 网页上立即退出；
- `bookmarks`：仅在您打开「同步收藏夹」页面时读取浏览器书签树供选择同步；
- `favicon`（仅 Chrome / Edge）：通过 Chromium 内置 `/_favicon/` 接口在本地加载网站图标，不经过外部第三方图标代理；Firefox 版本不含该权限，批量同步自动复用面板及已开标签页图标或降级为原生文字图标；
- `storage`：在浏览器本地保存已连接的面板地址、登录会话、分组缓存及同步的主题/语言设置；
- `contextMenus`：在网页与链接右键菜单中添加「快捷保存到 AnGe-Panel」入口；
- `http://*/*` 与 `https://*/*`：由于 AnGe-Panel 为用户自托管部署（涵盖自有域名、局域网 IP 及自定义端口），需要主机权限以直连用户自建面板接口并完成打开面板时的自动识别配对。

### 5. 数据删除与控制
- 您可随时在扩展「设置」中断开或切换连接以清除会话数据，卸载扩展后浏览器将自动清除全部本地存储；
- 扩展发起的所有网络请求均仅直连您自行配置的 AnGe-Panel 实例；官方安装包、校验和与许可协议发布于 https://github.com/liandu2024/AnGe-Panel%E3%80%82

### 6. 联系方式
如有隐私相关问题，请在 GitHub 提交 Issue：  
https://github.com/liandu2024/AnGe-Panel/issues
