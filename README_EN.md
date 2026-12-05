[[ 简体中文 ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README.md) |
[[ English ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README_EN.md)

<div align="center">

<img src="./doc/images/main-preview.jpg" width="100%" alt="AnGe-Panel v2.20 Main Preview" />

# AnGe-Panel

[![GitHub Release](https://img.shields.io/github/v/release/liandu2024/AnGe-Panel?color=0F766E&label=Release)](https://github.com/liandu2024/AnGe-Panel/releases)
[![GitHub](https://img.shields.io/badge/GitHub-AnGe--Panel-242424?logo=github)](https://github.com/liandu2024/AnGe-Panel)
[![Docker](https://img.shields.io/badge/GHCR-Docker-1c7aed?logo=docker&logoColor=fff)](https://github.com/liandu2024/AnGe-Panel/pkgs/container/ange-panel)
[![Telegram](https://img.shields.io/badge/Telegram-Community-229ED9?logo=telegram&logoColor=fff)](https://t.me/angeworld2024)

**A modern, lightweight, self-hosted website navigation & webpage bookmarks panel.**

<p align="center">
  <a href="https://blog.angeworld.cc/market"><b>AnGe Market (VPS / Residential IP / Accounts)</b></a> &nbsp;·&nbsp;
  <a href="https://ai.opendoor.sbs"><b>OPENDOOR (Pay-as-you-go AI API)</b></a> &nbsp;·&nbsp;
  <a href="https://downman.sbs"><b>DownMan High-Speed Downloader</b></a> &nbsp;·&nbsp;
  <a href="https://topip.sbs"><b>TOPIP Clean Residential IP</b></a>
</p>

</div>

---

## ✨ Visual Tour & Key Features (v2.20)

### 1) Adaptive Light / Dark Themes, 5px Concentric Geometry & Dynamic Wallpapers

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/main-preview.jpg" width="100%" alt="Light Mode Dashboard" /><br />
      <sub>Light Mode (Mint-Blue Wallpaper + 5px Concentric Topbar + Network Switch & Collapse)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/dark-preview.jpg" width="100%" alt="Dark Mode Dashboard" /><br />
      <sub>Dark Mode (Independent 60% Dark Overlay + Low-Glare Frosted Controls)</sub>
    </td>
  </tr>
</table>

- **Smart Theme, Luminance & Clean Canvas**: Supports `Auto / Light / Dark` themes with independent light/dark wallpaper masks (default `10%` light / `60%` dark). Automatically samples visible wallpaper brightness for optimal text contrast, softens dark-mode hover glow to prevent glare, and enhances foreground/background contrast in Clean Canvas mode without edge vignetting.
- **Unified 5px Concentric Radius System**: The home topbar (mode tabs, search bar, right toolbar), search engine strip, and all segmented controls across settings and modals share a strict `5px` inner padding (`42px` outer / `32px` inner) with exact concentric inner radius (`R - 5px`) tied to the global radius (now up to `30px`) and unified deep teal `#0F766E` primary actions.
- **Unified Single-Row Topbar & Native Title Selection**: Combines brand title (supporting **native text selection & copy** alongside **double-click inline renaming**), clock & date, `Website / Webpage` switch, multi-engine search (`/` shortcut & IME-safe Enter), plus theme, network switch, settings, and global collapse-all `^` controls with smooth `+20%` hover opacity boost.
- **Ready Out of the Box**: First launch initializes curated seed collections (6 website groups + 3 webpage groups totaling `117` entries and `61` offline HD icons/wallpapers).

---

### 2) Dual Modes: Website Navigation + Webpage Bookmarks & Group Interactions

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/webbookmarks.jpg" width="100%" alt="Webpage Bookmarks Mode" /><br />
      <sub>Webpage Bookmarks (Pin Badges + Borderless Hover Actions + Inline Group Tools)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/sidebar-nav.jpg" width="100%" alt="Left Group Catalog Navigation" /><br />
      <sub>Left Group Catalog Track (Hover labels & one-click smooth jump)</sub>
    </td>
  </tr>
</table>

- **Website & Webpage Dual Modes**: Website mode offers Compact Icon Grid and Detail Card layouts, native `<a>` links (`Ctrl / Cmd / Shift` click for new tab), and **350ms long-press drag-and-drop sorting** backed by atomic transactions. Webpage mode adds **one-click pin/unpin** badges and borderless hover actions. **Double-click any site icon or bookmark row** on desktop to open the item editor directly.
- **Upgraded Group Row Interactions**: Drag entire groups effortlessly via the left **6-dot drag handle** with auto-persistence; hover any group header to reveal inline rename and `+` quick-add buttons, or **double-click a group title** for zero-shift inline editing; collapse/expand individual groups via the right `^` arrow (state persisted locally) or toggle all groups at once from the topbar `^` button.
- **Left Catalog Track & Live Search**: Hover catalog dots to preview group names and jump smoothly with auto-recalculated positions; live search persists across mode switches and matches titles, URLs, descriptions, and multi-line notes.

---

### 3) Global Network Switch & Multi-Link Context Menu

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/network-switch.jpg" width="100%" alt="Global Network Switch Dropdown" /><br />
      <sub>Global Network Switch (Topology Icon + Number Badge + Dynamic Multi-Link Options)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/context-menu.jpg" width="100%" alt="Context Menu with Multi-Links & Move Submenu" /><br />
      <sub>Enhanced Context Menu (Primary & Extra Links Copy + Cascading Move Submenu)</sub>
    </td>
  </tr>
</table>

- **Global Network Switch**: Located between Theme and Settings in the topbar with a distinct topology-node icon, it scans all items globally — automatically disabling itself when every item has only a single link, and dynamically listing `Default Link / 2nd Link / 3rd Link…` as soon as extra links exist. Selections persist locally with a clear numeric badge on non-default routes, while items without that link index gracefully fall back to their default URL.
- **Enhanced Context Menu**: Lists the primary link (with custom short label) plus unlimited extra links (LAN URL, mirror, API console) with right-aligned one-click copy buttons, plus a cascading **Move to >** submenu for instant cross-group moves.

---

### 4) Tabbed Item Editor & 5-Source Icon Ecosystem

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/edit-item-modal.jpg" width="100%" alt="Tabbed Item Editor" /><br />
      <sub>Tabbed Item Editor (5px Concentric Tabs: Link / Icon / Note)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/icon-editor.jpg" width="100%" alt="5-Source Icon Manager" /><br />
      <sub>5-Source Icon Search, Offline Caching & ±20px Pixel Scaling</sub>
    </td>
  </tr>
</table>

- **Clean Tabbed Modal**: Features an inline `Category > Group` header breadcrumb and `Link / Icon / Note` tabs. Includes one-click domain prefix / domain name / page title fetching, duplicate URL detection, custom main link labels, unlimited extra links, and up to `4,000`-character multi-line notes.
- **5-Source Icon Ecosystem**: Supports **Smart Site Favicon Discovery**, **igoutu Search**, **Iconify Search** (server-side batched & cached to prevent 429 rate limits), **Local Upload / URL**, and **Text Icons**. Selected remote icons cache locally for offline reuse with `±20px` pixel-level centering scale and background color customization.

---

### 5) Refactored Settings Center, Appearance & Topbar Typography Customization

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/settings-appearance.jpg" width="100%" alt="Detailed Settings Panel" /><br />
      <sub>Refactored Sidebar & Detailed Settings (Up to 30px Radius + Editable Numeric Sliders)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/settings-topbar-style.jpg" width="100%" alt="Topbar Title & Clock Typography Settings" /><br />
      <sub>Topbar Title & Clock Styling (Independent Size, Color, Alpha & Bold Controls)</sub>
    </td>
  </tr>
</table>

- **Refactored System Apps Architecture**: Separates `Theme & Language` into its own top tab, upgrades layout controls into `Detailed Settings`, separates admin `Accounts` at the bottom with a divider, streamlines the sidebar user footer (`Nickname (Role) + Logout >`), makes password changes inline inside `My Profile`, and adds 6-dot drag handles in `Group Management`.
- **Independent Topbar Title & Clock Styling**: Separately toggle the brand title and clock/date visibility, and independently customize font sizes (slider + direct `px` numeric input), bold weight, and colors (with opacity & one-click auto reset) for the brand title, separator `|`, time, and date.
- **Fine-Grained Visual & Spacing Controls**: Global border radius up to `30px` (6 presets), intuitive control transparency (`0%` solid → `100%` transparent + 5 presets), wallpaper blur up to `40px`, an expanded `960px` 4-column uploaded wallpaper picker, **8 spacing controls up to `100px`** (including independent icon row & column gaps), and **editable numeric inputs beside all 13 sliders** with a `1300px` default wide canvas.

---

### 6) Protected File Manager & One-Click Unused Asset Cleanup

<img src="./doc/images/file-manager.jpg" width="100%" alt="Upload File Manager" />

- **Protected Upload File Manager**: Organizes Icon Assets and Wallpapers with `All / In Use / Unused` filters and filename/reference search. Automatically tracks both icon cards and active desktop wallpapers to prevent accidental deletion of referenced assets.
- **One-Click Unused Cleanup & Unified Pagination**: Adds a dedicated **Delete All Unused** batch action under the `Unused` filter for both icons and wallpapers (with confirmation & reference safety), paired with the unified `AppPagination` bar across File Manager and Account Management.

---

### 7) Refresh-Free Trilingual UI, Redesigned Light/Dark Login & Mobile Experience

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/login-preview.jpg" width="100%" alt="Light Login Page Preview" /><br />
      <sub>Light Login Page (Synced Wallpaper & Radius + Built-in Theme & Language Switch)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/login-dark-preview.jpg" width="100%" alt="Redesigned Dark Login Page" /><br />
      <sub>Redesigned Dark Login Page (Deep Graphite Card + 1px Border + Frameless Logo)</sub>
    </td>
  </tr>
</table>

<table>
  <tr>
    <td width="33.3%" align="center">
      <img src="./doc/images/mobile-1.jpg" width="100%" alt="Mobile Website Navigation" /><br />
      <sub>Mobile Websites (Compact <code>&lt; ^</code> Pill)</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/mobile-3.jpg" width="100%" alt="Mobile Expanded Topbar" /><br />
      <sub>Expanded Topbar (<code>&gt; Theme Net Settings ^</code>)</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/mobile-2.jpg" width="100%" alt="Mobile Webpage Bookmarks" /><br />
      <sub>Mobile Bookmarks (Pin Badges & Collapse)</sub>
    </td>
  </tr>
</table>

- **Refresh-Free Trilingual Switching**: Native **Simplified Chinese, Traditional Chinese, and English** (auto-detects system locale by default) with unified monoline theme icons and clean `简 / 繁 / EN` labels. Changing language in Settings updates every view immediately without reloading the page or closing the modal.
- **Redesigned Light & Dark Login Page**: Automatically syncs the public wallpaper, theme mask, and global radius before login. The dark login card features a deep graphite translucent surface, `1px` hairline border, frameless transparent logo, and clean autofill rendering.
- **Mobile Symmetric Topbar & Staged Dismiss**: Compact `< ^` right capsule expands symmetrically into `> Theme Network Settings ^`; search bar adds a `>` collapse button; tapping anywhere outside dismisses menus step-by-step while blocking unintended tap-through (fully iOS Safari compatible). Paired with a 4-column `64×64px` icon grid, touch long-press menus, and anti-zoom `16px` inputs.

---

### 8) Atomic Backup, Layout-Aligned Skeletons & Full-Stack Security

- **End-to-End Atomic Backup & Restore**: Full JSON export and `Append / Overwrite` import preserve group icons, descriptions, and visual order while remaining compatible with legacy bare-domain and `lanUrl` backups. Overwrite import runs inside a single backend transaction with `10MB` body protection, pre-validation, and automatic rollback on error.
- **Layout-Aligned Skeletons & Persistent Sessions**: Home skeletons mirror the active mode, layout style, and cached group shape to eliminate layout shift on reload. Login sessions are now persistent without arbitrary expiry (revoked immediately on logout, password change, or account deactivation), and lazy-loaded settings chunks gracefully recover after upgrades.
- **Security & Performance Hardening**: `bcrypt` password hashing (seamless auto-upgrade for legacy MD5 accounts), IP + account brute-force rate limiting, `encoding/xml` SVG sanitization, SSRF/CGNAT protection, untrusted proxy header blocking by default (`trusted_proxies` configurable in `conf.ini`), same-origin `iframe` isolation, full security headers (`CSP`, `COOP`, `CORP`, `X-Frame-Options`, `Permissions-Policy`), route/modal code splitting, and strong `ETag` `304` HTML validation with `bfcache`.

---

## 🐳 Docker Deployment (Recommended)

```bash
docker run -d --name ange-panel --restart=unless-stopped \
  -p 3005:3005 \
  -v /root/ange-data:/data \
  ghcr.io/liandu2024/ange-panel:latest
```

> Note: `/root/ange-data` persists `conf`, `database`, `uploads`, and `runtime`. Keep this volume for lossless upgrades. You can also deploy via [docker-compose.yml](./docker-compose.yml).

### Upgrade

```bash
docker pull ghcr.io/liandu2024/ange-panel:latest
docker stop ange-panel && docker rm ange-panel
docker run -d --name ange-panel --restart=unless-stopped \
  -p 3005:3005 \
  -v /root/ange-data:/data \
  ghcr.io/liandu2024/ange-panel:latest
```

---

## 🔐 First Login

Open `http://[YOUR_SERVER_IP]:3005` in your browser:

- **Default Admin Username**: `admin`
- **Default Admin Password**: `admin`

> ⚠️ **Security Note**: Please change the default administrator password immediately after your first login under `System Apps → My Profile`.

---

## 📋 Documentation & Changelog

- [中文文档](./README.md)
- [English Documentation](./README_EN.md)
- [Changelog (UPDATELOG.md)](./UPDATELOG.md)

---

## 🏖️ Community & Ecosystem

- [Telegram Group](https://t.me/angeworld2024)
- [AnGe Market (VPS / Residential IP / Accounts)](https://blog.angeworld.cc/market)
- **OPENDOOR**: [Pay-as-you-go AI API](https://ai.opendoor.sbs)
- **DownMan**: [High-Speed Downloader](https://downman.sbs)
- **TOPIP**: [Clean Residential IP](https://topip.sbs)

---

## ❤️ Credits

- Built upon open-source [Sun-Panel v1.3.0](https://github.com/hslr-s/sun-panel) — huge thanks to the original author!
- Online icon search powered by [igoutu.cn](https://igoutu.cn/icons) and [Iconify](https://iconify.design/).

---

[![Star History Chart](https://api.star-history.com/svg?repos=liandu2024/AnGe-Panel&type=Date)](https://star-history.com/#liandu2024/AnGe-Panel&Date)
