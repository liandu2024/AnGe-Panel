[[ 简体中文 ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README.md) |
[[ English ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README_EN.md)

<div align="center">

<img src="./doc/images/main-preview.jpg" width="100%" alt="AnGe-Panel Main Preview" />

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

## ✨ Visual Tour & Key Features

### 1) Adaptive Light / Dark Themes & Dynamic Wallpapers

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/main-preview.jpg" width="100%" alt="Light Mode Dashboard" /><br />
      <sub>Light Mode (Mint-Blue Default Wallpaper + 10% Overlay)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/dark-preview.jpg" width="100%" alt="Dark Mode Dashboard" /><br />
      <sub>Dark Mode (Independent 60% Dark Overlay + Frosted Controls)</sub>
    </td>
  </tr>
</table>

- **Smart Theme & Luminance Adaptation**: Supports `Auto / Light / Dark` themes with independent light/dark wallpaper masks (default `10%` light / `60%` dark). Automatically samples visible wallpaper brightness to optimize foreground contrast and hover glow.
- **Unified Single-Row Topbar**: Combines branding, clock, `Website / Webpage` segmented switch, multi-engine search box (with `/` global shortcut & IME-safe Enter handling), and theme/settings controls with smooth `+20%` hover opacity boost.
- **Ready Out of the Box**: First launch initializes curated sample groups, links, and offline HD icons/wallpapers.

---

### 2) Dual Modes: Website Navigation + Webpage Bookmarks

<img src="./doc/images/webbookmarks.jpg" width="100%" alt="Webpage Bookmarks Mode" />

- **Website Mode**: Built for sites and self-hosted services (AI tools, NAS, dashboards, blogs), offering Compact Icon Grid and Detail Card views, native `<a>` links (`Ctrl / Cmd / Shift` click opens new tab), and **350ms long-press drag-and-drop sorting** across groups backed by a single atomic transaction.
- **Webpage Mode**: Tailored for articles, tutorials, and news links with **one-click pin/unpin** (inline pin badge after the title), hover quick edit/delete, and zero-flicker in-place updates.
- **Instant Cross-Field Search**: Remembers your last active mode and filters live across titles, URLs, descriptions, and multi-line notes.

---

### 3) Left Group Catalog Track & Multi-Link Context Menu

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/sidebar-nav.jpg" width="100%" alt="Left Group Catalog Navigation" /><br />
      <sub>Left Group Catalog Track (Hover labels & one-click smooth jump)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/context-menu.jpg" width="100%" alt="Context Menu with Multi-Links & Move Submenu" /><br />
      <sub>Context Menu (Primary + Extra Links Copy & Cascading Move)</sub>
    </td>
  </tr>
</table>

- **Left Group Catalog Track**: Jump instantly between groups without endless scrolling. Hover any dot to preview the group label; positions automatically recalculate on layout or spacing changes.
- **Enhanced Context Menu**: Displays the primary link (with customizable short label) plus any number of extra links (LAN URL, mirror, API console) with right-aligned one-click copy buttons, and a cascading **Move to >** submenu for instant cross-group moves.

---

### 4) Tabbed Item Editor & 5-Source Icon Ecosystem

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/edit-item-modal.jpg" width="100%" alt="Tabbed Item Editor" /><br />
      <sub>Tabbed Item Editor (Link / Icon / Note)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/icon-editor.jpg" width="100%" alt="5-Source Icon Manager" /><br />
      <sub>5-Source Icon Search, Offline Caching & Pixel-Level Scaling</sub>
    </td>
  </tr>
</table>

- **Clean Tabbed Modal**: Features an inline `Category > Group` header breadcrumb and `Link / Icon / Note` tabs. Includes one-click domain prefix / domain name / page title fetching, duplicate URL detection, custom main link labels, unlimited extra links, and up to `4,000`-character multi-line notes.
- **5-Source Icon Ecosystem**: Supports **Smart Site Favicon Discovery**, **igoutu Search**, **Iconify Search** (server-side batched & cached to prevent 429 rate limits), **Local Upload / URL**, and **Text Icons**. Selected remote icons are cached locally for offline reuse and support `±20px` pixel-level scale adjustments.

---

### 5) Appearance Customization & Protected File Manager

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/settings-appearance.jpg" width="100%" alt="Appearance & Layout Settings" /><br />
      <sub>Appearance & Layout (Global Radius, Transparency, Blur & Spacing)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/file-manager.jpg" width="100%" alt="Upload File Manager" /><br />
      <sub>Upload File Manager (Usage Filters, Search, Pagination & Delete Guard)</sub>
    </td>
  </tr>
</table>

- **Fine-Grained Visual Controls**: Global border radius (`0px–24px` + 4 presets), intuitive control transparency (`0%` solid → `100%` transparent + 5 presets), wallpaper blur up to `40px`, clean canvas / wallpaper toggle, container max-width, and spacing sliders — all serialized cleanly to the server.
- **Protected Upload File Manager**: Separates Icon Assets and Wallpapers with `All / In Use / Unused` filters, filename/reference search, and pagination. Automatically tracks both icon cards and active desktop wallpapers to prevent accidental deletion of assets in use.
- **Unified Design Polish**: Consistent `1.8px` Lucide icons, uniform `16px` modal padding, close-button hover states, and custom `GlobalTooltip`.

---

### 6) Trilingual UI, Synced Login Page & Mobile Experience

<table>
  <tr>
    <td width="54%" align="center">
      <img src="./doc/images/login-preview.jpg" width="100%" alt="Login Page Preview" /><br />
      <sub>Login Page (Synced Wallpaper & Radius, Built-in Theme & Language Switcher)</sub>
    </td>
    <td width="23%" align="center">
      <img src="./doc/images/mobile-1.jpg" width="100%" alt="Mobile Website Navigation" /><br />
      <sub>Mobile Websites</sub>
    </td>
    <td width="23%" align="center">
      <img src="./doc/images/mobile-2.jpg" width="100%" alt="Mobile Webpage Bookmarks" /><br />
      <sub>Mobile Bookmarks</sub>
    </td>
  </tr>
</table>

- **Trilingual Support**: Native **Simplified Chinese, Traditional Chinese, and English** (follows system locale by default), with built-in theme and language selectors right on the login card.
- **Mobile-First Polish**: Compact single-row topbar, balanced 4-column `64×64px` icon grid, touch long-press context menu with ghost-click protection, and anti-zoom `16px` input sizing on iOS.
- **Atomic Backup & Restore**: Full JSON export and `Append / Overwrite` import modes — overwrite import runs inside a single backend transaction with full pre-validation and automatic rollback on failure.

---

### 7) Security & Performance Hardening

- **Security**: `bcrypt` password hashing (with seamless auto-upgrade for legacy MD5 accounts), IP + account brute-force rate limiting, persistent sessions (revoked immediately on logout or password change), `encoding/xml`-based SVG sanitization, SSRF/CGNAT protection, untrusted proxy header blocking by default (`trusted_proxies` configurable in `conf.ini`), same-origin `iframe` isolation, and full security headers (`CSP`, `COOP`, `CORP`, `X-Frame-Options`, `Permissions-Policy`).
- **Performance**: Route & modal code splitting, strong `ETag` `304` validation on HTML entry with `bfcache` support, and automatic stale cache cleanup across upgrades.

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
