[[ 简体中文 ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README.md) |
[[ English ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README_EN.md)

<div align="center">

<img src="./doc/images/v2.20/main-preview.jpg" width="100%" alt="AnGe-Panel Main Preview" />

# AnGe-Panel

[![GitHub Release](https://img.shields.io/github/v/release/liandu2024/AnGe-Panel?color=0F766E&label=Release)](https://github.com/liandu2024/AnGe-Panel/releases)
[![Docker](https://img.shields.io/badge/Docker-GHCR-1c7aed?logo=docker&logoColor=fff)](#-1-docker-deployment-recommended)
[![Linux](https://img.shields.io/badge/Linux-Native_Binary-E95420?logo=linux&logoColor=fff)](#-2-native-linux-deployment-custom-port--in-app-upgrade)
[![OpenWrt](https://img.shields.io/badge/OpenWrt-procd_%2F_ipk_%2F_LuCI-00B5E2?logo=openwrt&logoColor=fff)](#-3-openwrt-router-deployment-procd--uci--ipk--luci)
[![Chrome Web Store](https://img.shields.io/badge/Chrome_Web_Store-Install-0F766E?logo=googlechrome&logoColor=fff)](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff)
[![Telegram](https://img.shields.io/badge/Telegram-Community-229ED9?logo=telegram&logoColor=fff)](https://t.me/angeworld2024)

**A modern, lightweight, self-hosted website navigation & webpage bookmarks panel.**

**Native support for Docker, Linux & OpenWrt, paired with an official [Chrome Web Store](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff) extension for Chrome & Edge.**

<p align="center">
  <a href="https://blog.angeworld.cc/market"><b>AnGe Market (VPS / Residential IP / Accounts)</b></a> &nbsp;·&nbsp;
  <a href="https://ai.opendoor.sbs"><b>OPENDOOR (Pay-as-you-go AI API)</b></a> &nbsp;·&nbsp;
  <a href="https://downman.sbs"><b>DownMan High-Speed Downloader</b></a> &nbsp;·&nbsp;
  <a href="https://topip.sbs"><b>TOPIP Clean Residential IP</b></a>
</p>

</div>

---

## ✨ Visual Tour & Key Features

### 1) Cohesive Minimalist Design & Adaptive Light / Dark Themes

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/main-preview.jpg" width="100%" alt="Light Mode Dashboard" /><br />
      <sub>Light Mode (Mint-Blue Wallpaper + Unified Frosted Topbar)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/dark-preview.jpg" width="100%" alt="Dark Mode Dashboard" /><br />
      <sub>Dark Mode (Independent Dark Overlay + Low-Glare Frosted Controls)</sub>
    </td>
  </tr>
</table>

- **Visually Cohesive Everywhere**: From the topbar, search box, and segmented tabs to the settings center and edit modals, every surface shares consistent corner geometry, refined spacing, monoline icons, and a restrained deep-teal palette.
- **Adaptive Themes & Dynamic Wallpapers**: Supports `Auto / Light / Dark` modes with independent light and dark wallpaper overlays, automatic visible-area luminance sensing for text contrast, soft glare-free dark hover accents, plus a crisp **Clean Canvas** mode when no wallpaper is used.
- **Unified Single-Row Topbar**: Brings together the brand title (supporting both native text selection/copy and double-click inline rename), live clock & date, mode switch, multi-engine search (`/` shortcut & IME-safe Enter), plus theme, network switch, settings, and collapse-all controls.
- **Ready Out of the Box**: First launch initializes curated sample groups, links, and offline HD icons and wallpapers for an immediately polished dashboard.

---

### 2) Dynamic Weather Themes & Real Day/Night Sky (Zero API Key)

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v3.16/weather-day-sun.jpg" width="100%" alt="Dynamic Weather Theme Daytime Sun" /><br />
      <sub>Daytime Sun (Live solar arc synced to local sunrise & sunset, soft sunbeams & topbar forecast)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v3.16/weather-night-moon.jpg" width="100%" alt="Dynamic Weather Theme Nighttime Moon" /><br />
      <sub>Nighttime Moon (Starry sky, real astronomical moon phase, lighthouse beam & dark frosted cards)</sub>
    </td>
  </tr>
</table>

- **Zero-Key Location & True Day/Night Cycles**: Choose between **Clean Canvas / Static Wallpaper / Weather Theme**; auto-locates with browser-timezone drift correction (or lock any city manually), advancing the sun, twilight glow, and real astronomical moon phase minute by minute. Cards switch light/dark automatically under Auto theme, and offline environments fall back cleanly to a clean canvas.
- **Four Live Scenic Themes & Smooth Motion**: Includes **Sky** (hot-air balloons), **Mountains** (V-formation geese & ridge mist), **Tide** (sailboats, seagulls & nighttime lighthouse beam), and **Valley** (pines, cottages & live directional sun shadows), with both Fixed and Scroll-Linked layouts plus a one-click Reduced Motion toggle.
- **Independent Topbar Weather & 7-Day Forecast**: Four weather icon styles (Realistic 3D, Illustrated, Glass, Minimal Line) with a draggable 1–3 column hero layout; hover on desktop for feels-like temperature, wind, AQI, UV index, and a 7-day temperature curve, with live season/time/weather preview inside Settings.

---

### 3) Dual Modes: Website Navigation + Webpage Bookmarks & Fluid Interactions

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/webbookmarks.jpg" width="100%" alt="Webpage Bookmarks Mode" /><br />
      <sub>Webpage Bookmarks (Pin Badges + Minimal Hover Actions + Inline Group Tools)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/sidebar-nav.jpg" width="100%" alt="Left Group Catalog Navigation" /><br />
      <sub>Left Group Catalog Track (Hover labels & one-click smooth jump)</sub>
    </td>
  </tr>
</table>

- **Dual Purpose Modes**: Website mode offers Compact Icon Grid and Detail Card layouts with native `<a>` links (`Ctrl / Cmd / Shift` click support); Webpage mode is tailored for articles, guides, and news links with one-click pin badges and clean quick actions.
- **Intuitive Everyday Interactions**: Long-press to drag-and-drop items across groups, drag groups directly by their handle to reorder, double-click titles or group names to rename in place, and double-click any item to edit. Collapse/expand individual groups with remembered state, or toggle all groups from the topbar.
- **Left Catalog Track & Live Cross-Field Search**: Hover catalog dots to preview group labels and jump smoothly; live search persists across mode switches and matches titles, URLs, descriptions, and multi-line notes.

---

### 4) Global Network Switch & Multi-Link Context Menu

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/network-switch.jpg" width="100%" alt="Global Network Switch Dropdown" /><br />
      <sub>Global Network Switch (One-Click Switching Across Default / 2nd / 3rd Links)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/context-menu.jpg" width="100%" alt="Context Menu with Multi-Links & Move Submenu" /><br />
      <sub>Enhanced Context Menu (Multi-Link Copy + Cascading Move Submenu)</sub>
    </td>
  </tr>
</table>

- **One-Click Global Route Switching & Multi-Link Manager**: Ideal for services with WAN, LAN, Tailscale, mirror, or API console URLs. The topbar switcher detects multi-link entries automatically and lets you switch globally across routes with persistent selection. Under **Settings → Multi-Link Manager**, the panel dynamically detects total link slots across all websites and bookmarks and lets you rename any slot (e.g., renaming `2nd link` to `LAN` or `Tailscale`) with live sync across desktop/mobile dropdowns and cloud config.
- **Enhanced Context Menu**: Right-click any card to access its primary link (with custom short label) and all extra links with right-aligned one-click copy buttons, plus a cascading **Move to >** submenu for instant cross-group organization.

---

### 5) Clean Item Editor & 5-Source Icon Ecosystem

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/edit-item-modal.jpg" width="100%" alt="Tabbed Item Editor" /><br />
      <sub>Tabbed Item Editor (Link / Icon / Note)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/icon-editor.jpg" width="100%" alt="5-Source Icon Manager" /><br />
      <sub>5-Source Icon Center (Online Search, Offline Caching & Pixel Scaling)</sub>
    </td>
  </tr>
</table>

- **Structured Tabbed Modal**: Features an inline `Category > Group` selector and clean `Link / Icon / Note` tabs, with one-click domain prefix / domain / page title fetching, duplicate URL detection, unlimited extra links, and searchable multi-line notes up to `4,000` characters.
- **5-Source Offline Icon System**: Combines **Smart Site Favicon Discovery**, **igoutu Search**, **Iconify Search** (server-side batched & cached to prevent rate-limit broken icons), **Local Upload / URL**, and **Text Icons**. Selected online icons are cached locally with `±20px` pixel-level centering scale and background color customization.

---

### 6) Deep Appearance & Typography Customization

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/settings-appearance.jpg" width="100%" alt="Appearance & Canvas Settings" /><br />
      <sub>Appearance & Canvas (Global Radius, Transparency, Wallpaper & Numeric Precision)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/settings-topbar-style.jpg" width="100%" alt="Topbar Title & Clock Typography Settings" /><br />
      <sub>Topbar Title & Clock Styling (Independent Size, Color, Opacity & Bold Controls)</sub>
    </td>
  </tr>
</table>

- **Full Visual Control**: Tune global corner radius (`0–30px`), control transparency (`0%–100%`), wallpaper blur (up to `40px`), and light/dark overlays using unified joined stepper sliders (`- | value unit | +`, following global corner radius with click, press-and-hold, and direct numeric input), paired with a wide uploaded wallpaper gallery.
- **Fine-Grained Topbar & Layout Spacing**: Toggle the brand title and clock/date independently, customize font sizes, colors (with opacity), and bold weights individually, and dial in canvas width plus 8 spacing controls (margins, group gaps, and icon row/column gaps) to suit minimalist or high-density layouts.
- **Clean, Well-Organized Settings**: Dedicated views for Theme & Language, Detailed Settings, drag-to-sort Group Management, Upload File Manager, Multi-Link Manager, Browser Extension, Backup/Import, Profile, About, and Account Management.

---

### 7) Asset Library & Delete Protection

<img src="./doc/images/v2.20/file-manager.jpg" width="100%" alt="Upload File Manager" />

- **Centralized Icon & Wallpaper Management**: Separate views for Icon Assets and Wallpapers with `All / In Use / Unused` status filters, filename/site search, and clean pagination.
- **Reference Guard & Batch Cleanup**: Tracks both icon cards and active desktop wallpapers in real time, locking referenced assets against accidental deletion while offering a confirmed one-click cleanup for unused files.

---

### 8) Smooth Trilingual UI, Synced Login & Native-Feel Mobile Experience

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/login-preview.jpg" width="100%" alt="Light Login Page Preview" /><br />
      <sub>Light Login Page (Synced Public Wallpaper, Radius & Theme/Language Switch)</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/login-dark-preview.jpg" width="100%" alt="Dark Login Page Preview" /><br />
      <sub>Dark Login Page (Deep Graphite Translucent Card)</sub>
    </td>
  </tr>
</table>

<table>
  <tr>
    <td width="33.3%" align="center">
      <img src="./doc/images/v2.20/mobile-1.jpg" width="100%" alt="Mobile Website Navigation" /><br />
      <sub>Mobile Websites</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/v2.20/mobile-3.jpg" width="100%" alt="Mobile Expanded Topbar" /><br />
      <sub>Symmetric Expanded Topbar</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/v2.20/mobile-2.jpg" width="100%" alt="Mobile Webpage Bookmarks" /><br />
      <sub>Mobile Bookmarks</sub>
    </td>
  </tr>
</table>

- **Instant Trilingual Switching**: Native **Simplified Chinese, Traditional Chinese, and English** (follows system locale by default) — switching language in Settings applies immediately across the entire app without a page reload.
- **Polished Light & Dark Login**: Automatically inherits the panel's public wallpaper, theme mask, and global radius before sign-in, with built-in theme and language controls right on the login card.
- **Thoughtful Mobile Polish**: Compact topbar tools expand symmetrically into theme, network switch, settings, and collapse-all controls with staged tap-outside dismissal, paired with a balanced 4-column icon grid, touch long-press menus, and anti-zoom inputs.

---

### 9) Reliable Backup, Public Space, In-App Hot Upgrade & Full-Stack Security

- **Complete ZIP Backup & Migration**: Export and restore full ZIP archives (icons, wallpapers, groups, items, and appearance config) with `Append / Overwrite` modes inside an atomic backend transaction; also supports importing standard browser bookmark HTML files and migrating directly from legacy Sun-Panel backups.
- **Public Guest Access & Private Group Isolation**: Mark any group as Public or Private; visitors can browse public groups and custom multi-link labels without signing in while private groups stay strictly isolated.
- **In-App One-Click Hot Upgrade (Linux & OpenWrt)**: Check for new GitHub releases directly inside **Settings → About** and perform a safe, in-place binary upgrade and restart without SSH, alongside runtime platform, OS, and architecture details.
- **Fast Loading & Full-Stack Security**: On-demand code splitting, layout-matched skeletons, automatic post-upgrade cache cleanup, `bcrypt` password hashing, IP + account brute-force rate limiting, strict SVG sanitization, SSRF protection, configurable trusted proxy allowlists, same-origin `iframe` isolation, and full security headers (`CSP`, `COOP`, `CORP`, `X-Frame-Options`, `Permissions-Policy`).

---

## 🧩 Official Browser Extension (Chrome / Edge)

An official **Manifest V3** companion extension built for self-hosted AnGe-Panel instances — zero telemetry, zero relay servers, communicating directly between your browser and your own server.

<table>
  <tr>
    <td width="33.3%" align="center">
      <img src="./doc/images/extension/ext-quick-add-en.png" width="100%" alt="AnGe-Panel Extension Quick Add (Light)" /><br />
      <sub>Quick Add (Website Nav / Webpages + Auto Favicon)</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/extension/ext-duplicate-dark-en.png" width="100%" alt="AnGe-Panel Extension Duplicate Check (Dark)" /><br />
      <sub>Smart Deduplication (Dark Sync + Inline Group Hint)</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/extension/ext-sync-bookmarks-en.png" width="100%" alt="AnGe-Panel Extension Sync Bookmarks" /><br />
      <sub>Sync Bookmarks (Auto-Merged Folders & Skip Existing)</sub>
    </td>
  </tr>
</table>

### Key Capabilities

- **Zero-Config Auto Pairing & Live Appearance Sync**: Simply open and sign in to your AnGe-Panel tab to pair automatically (no manual server URL or credentials needed); also supports scanning/switching multiple instances and automatically mirrors your panel's light/dark theme, language, and global corner radius.
- **Quick Save Active Page (`Alt+S` or Right-Click)**: Save to Website Navigation (auto-trimmed root domain, click URL to toggle full path) or Webpages (full URL), with quick title helpers (`Page Title | Subdomain | Domain`), automatic favicon extraction & offline caching, and instant inline duplicate detection in the header.
- **Folder-by-Folder Bookmark Sync**: Switch between Bookmarks Bar, Other Bookmarks, and Mobile Bookmarks, merge nested subfolders into top-level groups, select/invert/filter items, and automatically skip domains already saved in your panel.
- **Store Auto-Updates & Offline Releases**: Available on the [Chrome Web Store](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff) for one-click installation and automatic updates on Chrome and Edge. Standalone `ext-v*` packages remain available on GitHub and under **Settings → Browser Extension** for offline installs.

### Installation

1. **Chrome Web Store (Recommended for Chrome & Edge)**: Open [AnGe-Panel on the Chrome Web Store](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff) and click **Add to Chrome** (Microsoft Edge can install directly from the same link and receives automatic store updates).
2. **Manual Offline Package (Fallback)**:
   - Sign in to AnGe-Panel, open **Settings → Browser Extension**, and click **Download Package (.zip)** (or download `ange-panel-extension.zip` from the latest `ext-v*` tag on [GitHub Releases](https://github.com/liandu2024/AnGe-Panel/releases)), then extract it to a permanent folder.
   - Open `chrome://extensions/` or `edge://extensions/`, enable **Developer mode**, click **Load unpacked**, and select the extracted folder.
3. **Auto Pair**: Refresh your signed-in AnGe-Panel tab (or click **Auto Connect** under **Settings → Browser Extension**) to complete pairing.

> Official Store Page: [Chrome Web Store](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff) (Extension ID: `bkhlfjcacmhiiodgmjibkmfomnamlmff`).

---

## 🚀 Three-Platform Deployment (Docker / Linux / OpenWrt)

AnGe-Panel natively supports **Docker**, **Linux static binaries**, and **OpenWrt routers**, all with custom ports and lossless upgrades:

| Platform | Target Environments | Architectures | Install Method | Upgrade Path |
| :--- | :--- | :--- | :--- | :--- |
| **Docker** (Recommended) | NAS / VPS / Synology / fnOS / Homelab | `amd64` / `arm64` | `docker run` / `docker-compose.yml` | Pull latest image keeping `/data` |
| **Native Linux** | Ubuntu / Debian / CentOS / Alpine / Armbian / PVE | `amd64` / `arm64` / `armv7` / `386` / `riscv64` | One-line script (systemd, zero-dep Go binary) | **In-app one-click hot upgrade** or `--upgrade` |
| **OpenWrt Router** | OpenWrt 21.02–25.x / ImmortalWrt / iStoreOS | `x86_64` / `aarch64` / `armv7` / `i386` / `riscv64` | One-line script (`opkg`/`apk`) or `.ipk` + LuCI | **In-app one-click hot upgrade** or `--upgrade` |

### 🐳 1. Docker Deployment (Recommended)

```bash
docker run -d --name ange-panel --restart=unless-stopped \
  -p 3005:3005 \
  -v /root/ange-data:/data \
  ghcr.io/liandu2024/ange-panel:latest
```

> Note: `/root/ange-data` persists `conf`, `database`, `uploads`, and `runtime`. Keep this volume for lossless upgrades. You can also deploy via [docker-compose.yml](./docker-compose.yml).

#### Upgrade

```bash
docker pull ghcr.io/liandu2024/ange-panel:latest
docker stop ange-panel && docker rm ange-panel
docker run -d --name ange-panel --restart=unless-stopped \
  -p 3005:3005 \
  -v /root/ange-data:/data \
  ghcr.io/liandu2024/ange-panel:latest
```

> Tip: Customize the port via `-p 8080:3005` in bridge mode, or pass `-e ANGE_PORT=8080` when using `--network host`.

---

### 🐧 2. Native Linux Deployment (Custom Port & In-App Upgrade)

Zero-dependency pure-Go static single binary (frontend assets embedded) for **Ubuntu / Debian / CentOS / Rocky / Fedora / Arch / Alpine / Armbian / PVE** across `amd64`, `arm64`, `armv7`, `386`, and `riscv64`. Supports one-click in-place hot upgrades directly from **Settings → About**.

```bash
# Default install on port 3005 in /opt/ange-panel. For prompts, download the script and run sudo sh install-linux.sh.
curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh

# Non-interactive install with custom port & data directory
curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh -s -- --port 8080 --data-dir /opt/ange-panel

# Change port anytime / Lossless upgrade / Uninstall (keeps data by default)
curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh -s -- --set-port 8888
curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh -s -- --upgrade
curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh -s -- --uninstall
```

---

### 📡 3. OpenWrt Router Deployment (procd + UCI + `.ipk` + LuCI)

Optimized for OpenWrt 21.02–25.x / Snapshot (`opkg` & `apk`), ImmortalWrt, and iStoreOS:
- Pure-Go `CGO_ENABLED=0` static binary compatible with OpenWrt musl libc;
- Flash-friendly: logs go to RAM ring buffer (`logread -e ange-panel`) by default with zero local log file writes;
- In-app one-click hot upgrade (**Settings → About**) & graceful `SIGTERM` shutdown with SQLite `WAL checkpoint(TRUNCATE)`.

```sh
# One-line install (recommended for OpenWrt 25.x apk and 21.02–24.10 opkg)
wget -qO /tmp/install-openwrt.sh https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-openwrt.sh
sh /tmp/install-openwrt.sh --port 8080 --data-dir /etc/ange-panel

# Or install .ipk packages from GitHub Releases (OpenWrt 21.02–24.10 opkg)
opkg install ange-panel_*_*.ipk luci-app-ange-panel_*_all.ipk

# Change custom port via UCI (or in LuCI under Services -> AnGe-Panel)
uci set ange-panel.main.port='8080' && uci commit ange-panel && /etc/init.d/ange-panel restart
```

---

## ⚙️ CLI Flags & Environment Variables

Port precedence (highest to lowest): **`-port` > `ANGE_PORT` > `conf/conf.ini` (`http_port`) > `3005`**.

| Flag | Env Var | Description | Default |
| :--- | :--- | :--- | :--- |
| `-port` | `ANGE_PORT` | Custom HTTP listen port (1–65535) | `3005` (or `conf.ini`) |
| `-host` | `ANGE_HOST` | Custom bind IP/host (e.g. `127.0.0.1`, `192.168.1.1`) | empty (all interfaces) |
| `-data-dir` | `ANGE_DATA_DIR` | Data root storing `conf/`, `database/`, `uploads/`, `runtime/` | current working dir |
| `-web-dir` | `ANGE_WEB_DIR` | Optional external frontend directory overriding embedded assets | `./web` or embedded |
| `-log-file` | `ANGE_LOG_FILE` | Enable rotating file log (`false` = stdout only) | `true` (`false` in service units) |
| `-version` | — | Print version and architecture and exit | — |
| `-password-reset` | — | Reset first admin password (works with `-data-dir`) | — |

---

## 🔐 First Login

Open `http://[YOUR_SERVER_IP]:3005` in your browser:

- **Default Admin Username**: `admin`
- **Default Admin Password**: `admin`

> ⚠️ **Security Note**: Please change the default administrator password immediately after your first login under `Settings → Profile`.

---

## 📋 Documentation & Changelog

- [中文文档](./README.md)
- [English Documentation](./README_EN.md)
- [Changelog (UPDATELOG.md)](./UPDATELOG.md)
- [Software License (LICENSE)](./LICENSE)
- [Third-Party Open Source Licenses (THIRD_PARTY_LICENSES.md)](./THIRD_PARTY_LICENSES.md)

---

## 🏖️ Community & Ecosystem

- [Telegram Group](https://t.me/angeworld2024)
- [AnGe Market (VPS / Residential IP / Accounts)](https://blog.angeworld.cc/market)
- **OPENDOOR**: [Pay-as-you-go AI API](https://ai.opendoor.sbs)
- **DownMan**: [High-Speed Downloader](https://downman.sbs)
- **TOPIP**: [Clean Residential IP](https://topip.sbs)

---

## ❤️ License & Credits

- **Distribution & License**: This repository hosts official prebuilt releases, installation scripts, and documentation for **AnGe-Panel** (proprietary closed-source software; free to download and self-host for personal/internal use). See [LICENSE](./LICENSE) for details.
- Built upon open-source [Sun-Panel v1.3.0](https://github.com/hslr-s/sun-panel) (MIT License, `Copyright (c) 2023 红烧猎人`) — huge thanks to the original author!
- Online icon search powered by [igoutu.cn](https://igoutu.cn/icons) and [Iconify](https://iconify.design/). Complete third-party notices are listed in [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md).

---

[![Star History Chart](https://api.star-history.com/svg?repos=liandu2024/AnGe-Panel&type=Date)](https://star-history.com/#liandu2024/AnGe-Panel&Date)
