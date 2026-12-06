# Chrome Web Store & Edge Add-ons 上架提审指南

本文档提供可直接复制到 **Chrome Web Store Developer Dashboard** 与 **Microsoft Edge Partner Center** 的全部提审文案、权限说明、隐私声明及审核员测试指引。

---

## 一、上传包准备

1. 打包命令（仓库根目录或 `browser-extension/` 内执行）：
   ```bash
   cd browser-extension
   pnpm pack:zip
   ```
2. 生成的商店上传包路径：
   - `browser-extension/ange-panel-extension-v1.0.0.zip`（与仓库 `public/ange-panel-extension.zip` 内容一致）
3. 商店规范宣传图（无透明通道 24-bit RGB PNG）：
   - `browser-extension/store-assets/screenshot-1-quick-add-1280x800.png`（1280×800，快捷添加界面）
   - `browser-extension/store-assets/screenshot-2-sync-bookmarks-1280x800.png`（1280×800，同步收藏夹界面）
   - `browser-extension/store-assets/promo-small-440x280.png`（440×280，小尺寸宣传图块）
   - 商店图标：`browser-extension/public/icons/icon-128.png`（128×128）

---

## 二、Chrome Web Store 后台填写清单

入口：https://chrome.google.com/webstore/devconsole

### 1. Store listing（商店详情）

- **Language**：默认选 `English (United States)`，建议再添加 `Chinese (Simplified)` 与 `Chinese (Traditional)`
- **Title**：`AnGe-Panel`
- **Summary（英文，116/132 字符）**：
  ```text
  Quickly save active pages to your self-hosted AnGe-Panel navigation or bookmarks, and sync browser bookmark folders.
  ```
- **Summary（简体中文，45/132 字符）**：
  ```text
  一键收藏当前网页到自托管 AnGe-Panel 网站导航或网页收藏，并支持按目录同步浏览器书签。
  ```
- **Description（英文，直接粘贴）**：
  ```text
  AnGe-Panel is the official companion extension for self-hosted AnGe-Panel navigation & bookmark dashboards.

  Key Features:
  • Zero-Config Auto Pairing: Simply open and sign in to your self-hosted AnGe-Panel instance to connect automatically—or configure any custom URL / LAN IP manually in Settings.
  • Live Theme & Language Sync: Automatically mirrors your connected AnGe-Panel theme (Light / Dark / System), language, and corner radius.
  • Quick Save Active Page (Alt+S or Right-Click): Save the current page to Website Navigation (auto-trimmed root domain) or Webpages (full URL), with automatic site icon detection, title quick-fill (Title / Subdomain / Domain), and instant duplicate detection.
  • Folder-by-Folder Bookmark Sync: Browse your Bookmark Bar, Other Bookmarks, or Mobile Bookmarks, merge nested subfolders into top-level groups, select/invert/filter items, skip existing domains automatically, and sync in one click.
  • Privacy First & 100% Open Source: Zero analytics, zero telemetry, zero third-party servers. All requests go directly between your browser and your own self-hosted AnGe-Panel server.

  Self-hosted server project: https://github.com/liandu2024/AnGe-Panel
  ```
- **Description（简体中文，直接粘贴）**：
  ```text
  AnGe-Panel 官方配套浏览器扩展，专为自托管 AnGe-Panel 导航与网页收藏面板打造。

  核心功能：
  • 零配置自动配对：打开并登录您自己部署的 AnGe-Panel 页面即可无感自动连接，也支持在设置中一键扫描切换多个面板或手动填写地址与账号密码。
  • 外观实时同步：自动与已连接的 AnGe-Panel 站点保持一致的浅色/深色主题、界面语言与全局圆角风格。
  • 快捷收藏当前网页（支持 Alt+S 与右键菜单）：一键保存到「网站导航」（自动精简根域名）或「网页收藏」（保留完整 URL），自动获取站点图标，支持「提取标题 / 域名前缀 / 域名」快捷填充，并实时检测重复链接。
  • 浏览器收藏夹按目录同步：支持书签栏 / 其他书签 / 移动设备切换，多级子目录合并为一级分组，单行带图标预览并支持全选/反选/取消及自动跳过已存在站点。
  • 纯净开源、隐私优先：零统计、零追踪、无任何开发者中转服务器，所有数据仅在您的浏览器与自建 AnGe-Panel 实例之间直连。

  开源项目主页：https://github.com/liandu2024/AnGe-Panel
  ```
- **Category**：`Productivity`（生产工具）
- **Official URL / Homepage URL**：`https://github.com/liandu2024/AnGe-Panel`
- **Support URL**：`https://github.com/liandu2024/AnGe-Panel/issues`

---

### 2. Privacy practices（隐私与权限声明——审核核心）

- **Single purpose description（单一用途声明，英文粘贴）**：
  ```text
  Save the active web page and user-selected browser bookmark folders directly to the user's self-hosted AnGe-Panel dashboard.
  ```

- **Are you using remote code?**
  - 选择：**`No, I am not using Remote code`**

- **Permissions justifications（逐项权限说明，英文粘贴）**：
  - **`tabs`**:
    ```text
    Used to read the active tab's URL and title when the user clicks the extension popup or context menu to save a page, and to detect open tabs of the user's self-hosted AnGe-Panel instance for one-click pairing and real-time UI refresh after saving.
    ```
  - **`bookmarks`**:
    ```text
    Used exclusively when the user opens the "Sync Bookmarks" view to list their browser bookmark folders so they can selectively import chosen bookmarks into their self-hosted AnGe-Panel instance.
    ```
  - **`favicon`**:
    ```text
    Used to display website favicons locally via Chrome's built-in /_favicon/ endpoint inside the Quick Save popup and Bookmark Sync list without leaking URLs to third-party icon services.
    ```
  - **`storage`**:
    ```text
    Used to persist the connected self-hosted AnGe-Panel URL, session authentication token, cached group list, and synced UI appearance preferences (theme, language, corner radius) locally in chrome.storage.local.
    ```
  - **`contextMenus`**:
    ```text
    Used to add right-click context menu shortcuts allowing users to quickly save the current page or a right-clicked link to their self-hosted AnGe-Panel navigation or bookmarks.
    ```
  - **`Host permissions` (`http://*/*`, `https://*/*`)**:
    ```text
    AnGe-Panel is an open-source self-hosted dashboard deployed by users on arbitrary custom domains, LAN IP addresses (e.g., http://192.168.x.x:3005), and custom ports. Broad host permissions are required so the extension can communicate directly with the user's self-hosted AnGe-Panel API without CORS failures and detect when the user opens their own AnGe-Panel tab for zero-config pairing. On non-AnGe-Panel websites, the lightweight content script exits immediately without reading or modifying page content.
    ```

- **Data usage（数据收集声明）**：
  - 勾选：**不向开发者或第三方收集用户数据**（全部数据类别留空不勾选，或在自托管场景下如实确认不向开发者传输）；
  - 勾选底部的 **Chrome Web Store User Data Policy / Limited Use** 全部 3 项合规承诺。

- **Privacy policy URL（隐私政策地址）**：
  ```text
  https://github.com/liandu2024/AnGe-Panel/blob/main/browser-extension/PRIVACY.md
  ```

---

### 3. Test instructions for reviewers（写给审核员的测试说明，大幅提高一次过审率）

在后台提交审核时的 **Testing instructions / Notes to reviewer** 区域粘贴：

```text
AnGe-Panel is a self-hosted web navigation & bookmark dashboard. Because each user hosts their own instance, you can spin up a local test instance in 10 seconds with Docker:

  docker run -d --name ange-panel-test -p 3005:3005 ghcr.io/liandu2024/ange-panel:latest

Default test credentials for a fresh container:
  URL: http://localhost:3005
  Username: admin
  Password: admin

How to verify the extension:
1. Open http://localhost:3005 in Chrome and sign in with admin / admin.
2. Click the AnGe-Panel extension icon — it automatically detects the signed-in tab and pairs (or click the Settings gear icon in the popup to connect manually).
3. Navigate to any website (e.g. https://example.com), click the extension icon (or press Alt+S / right-click), and click "Add to Website Nav" or "Add to Webpages" to verify quick saving and duplicate detection.
4. Click the bookmark sync button in the popup header to preview browser bookmark folders and sync selected items to the panel.

Full source code: https://github.com/liandu2024/AnGe-Panel/tree/main/browser-extension
```

---

## 三、同步免费上架 Microsoft Edge Add-ons 商店

1. 打开 https://partner.microsoft.com/dashboard/microsoftedge/public/login （免费注册，无 $5 注册费）。
2. 新建扩展 → 上传**同一份** `ange-panel-extension-v1.0.0.zip`。
3. 商店简介、权限说明、隐私政策 URL（`https://github.com/liandu2024/AnGe-Panel/blob/main/browser-extension/PRIVACY.md`）与 `store-assets/` 宣传图完全复用上述内容即可提交，一般 1–3 个工作日过审。

---

## 四、配置 Chrome Web Store 全自动发版（后续更新零人工操作）

本扩展的官方 Chrome Web Store ID 已固定为：
- **Extension ID**：`bkhlfjcacmhiiodgmjibkmfomnamlmff`
- **商店链接**：https://chromewebstore.google.com/detail/bkhlfjcacmhiiodgmjibkmfomnamlmff

仓库已内置自动发布脚本（`browser-extension/scripts/publish-cws.mjs`）并接入 `.github/workflows/extension-release.yml`。只需一次性配置好 OAuth 凭证后，**以后每次更新只需修改扩展版本号并推 `ext-v*` 标签（如 `ext-v1.0.1`），GitHub Actions 即自动测试、打包、发 GitHub Release 并自动上传提审到 Chrome 商店**。

### 一次性配置步骤（约 3 分钟）

1. **在 Google Cloud 开启 Chrome Web Store API**（使用同一开发者账号 `admin@geekhorizon.sbs`）：
   - 打开 https://console.cloud.google.com/apis/library/chromewebstore.googleapis.com ，创建/选择一个项目并点击 **Enable**。
2. **创建 OAuth 2.0 桌面端凭证**：
   - 在 `APIs & Services → OAuth consent screen` 配置应用（External，把 `admin@geekhorizon.sbs` 加入 Test users；或发布为 Production 防止 7 天 refresh token 过期，**强烈建议点 Publish App 避免测试态 7 天失效**）。
   - 在 `APIs & Services → Credentials → Create Credentials → OAuth client ID` 选择 **Desktop app**（或 Web app 并添加回调 `https://developers.google.com/oauthplayground`），记下 `Client ID` 和 `Client Secret`。
3. **获取一次 `Refresh Token`**：
   - 打开 https://developers.google.com/oauthplayground
   - 点击右上角齿轮 → 勾选 **Use your own OAuth credentials** → 填入刚才的 `Client ID` 和 `Client Secret`；
   - 左侧 Scope 输入：`https://www.googleapis.com/auth/chromewebstore` → 点击 **Authorize APIs** 登录 `admin@geekhorizon.sbs` 授权；
   - 点击 **Exchange authorization code for tokens**，复制生成的 `Refresh token`。
4. **写入 GitHub Secrets**（一次性）：
   ```bash
   gh secret set CWS_EXTENSION_ID  -b "bkhlfjcacmhiiodgmjibkmfomnamlmff"
   gh secret set CWS_CLIENT_ID     -b "<你的 Client ID>"
   gh secret set CWS_CLIENT_SECRET -b "<你的 Client Secret>"
   gh secret set CWS_REFRESH_TOKEN -b "<你的 Refresh Token>"
   ```
5. **后续发版只需 1 条命令**：
   - 更新 `browser-extension/package.json` 与 `browser-extension/public/manifest.json` 的 `version`（例如 `1.0.1`）；
   - 提交后推送标签：`git tag ext-v1.0.1 && git push origin ext-v1.0.1` → 全自动构建、发布 GitHub Release 并提交 Chrome Web Store 审核更新。

