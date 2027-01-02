[[ 简体中文 ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README.md) |
[[ English ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README_EN.md)

<div align="center">

<img src="./doc/images/v2.20/main-preview.jpg" width="100%" alt="AnGe-Panel 主界面浅色预览" />

# AnGe-Panel

[![GitHub Release](https://img.shields.io/github/v/release/liandu2024/AnGe-Panel?color=0F766E&label=Release)](https://github.com/liandu2024/AnGe-Panel/releases)
[![Docker](https://img.shields.io/badge/Docker-GHCR-1c7aed?logo=docker&logoColor=fff)](#-1-docker-部署推荐)
[![Linux](https://img.shields.io/badge/Linux-Native_Binary-E95420?logo=linux&logoColor=fff)](#-2-linux-原生部署支持自定义端口与热升级)
[![OpenWrt](https://img.shields.io/badge/OpenWrt-procd_%2F_ipk_%2F_LuCI-00B5E2?logo=openwrt&logoColor=fff)](#-3-openwrt-路由器部署procd--uci--ipk--luci)
[![Chrome Web Store](https://img.shields.io/badge/Chrome_Web_Store-在线安装-0F766E?logo=googlechrome&logoColor=fff)](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff)
[![Telegram](https://img.shields.io/badge/Telegram-安格视界群-229ED9?logo=telegram&logoColor=fff)](https://t.me/angeworld2024)

**高颜值、轻量级、开箱即用的自托管网站导航与网页收藏面板。**

**原生支持 Docker · Linux · OpenWrt 三大平台，配套官方浏览器插件（已上架 [Chrome 应用商店](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff)，Chrome / Edge 通用）。**

*A modern, lightweight, self-hosted website navigation & webpage bookmarks panel for Docker, Linux & OpenWrt, with an official [Chrome Web Store](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff) extension for Chrome & Edge.*

<p align="center">
  <a href="https://blog.angeworld.cc/market"><b>安格超市（VPS/住宅IP/账号等）</b></a> &nbsp;·&nbsp;
  <a href="https://ai.opendoor.sbs"><b>OPENDOOR（按需付费 AI 接口）</b></a> &nbsp;·&nbsp;
  <a href="https://downman.sbs"><b>DownMan 极速下载工具</b></a> &nbsp;·&nbsp;
  <a href="https://topip.sbs"><b>TOPIP 纯净住宅 IP</b></a>
</p>

</div>

---

## ✨ 界面预览与核心亮点

### 1) 高度统一的极简视觉与亮暗双主题

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/main-preview.jpg" width="100%" alt="浅色模式首页" /><br />
      <sub>浅色模式（薄荷蓝壁纸 + 通透磨砂一体化顶栏）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/dark-preview.jpg" width="100%" alt="深色模式首页" /><br />
      <sub>深色模式（独立暗色遮罩 + 柔和低眩光磨砂质感）</sub>
    </td>
  </tr>
</table>

- **全站视觉完全统一**：从首页顶栏、搜索栏、分类页签，到设置中心与各类编辑弹窗，全站采用一致的圆角几何、严谨间距、线性图标与深松石绿主题色体系，界面通透协调、告别拼凑感。
- **亮暗双主题与智能动态壁纸**：支持「跟随系统 / 亮色 / 暗色」三态切换，亮暗壁纸遮罩独立可调；智能感知可视区壁纸明暗自适应前景字色，深色模式下柔和收敛悬停光晕；亦支持一键切换「纯净画布」模式，无壁纸依然层次分明。
- **极简一体化顶栏**：单行集齐品牌标题（支持原生划选复制与双击直接改名）、实时时钟日期、模式切换、多引擎搜索（支持 `/` 快捷键与中文输入法安全回车）以及主题、网络切换、设置与一键折叠入口。
- **开箱即用**：首次启动自动预置精选导航分组、常用站点与离线高清图标壁纸，部署即享完整美学体验。

---

### 2) 动态天气主题与真实昼夜日月（免 API Key 开箱即用）

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v3.16/weather-day-sun.jpg" width="100%" alt="动态天气主题白天太阳实景" /><br />
      <sub>白天太阳实景（按当地真实日出日落运行太阳轨迹、柔和光束与顶栏晴空天气）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v3.16/weather-night-moon.jpg" width="100%" alt="动态天气主题晚上月亮实景" /><br />
      <sub>晚上月亮实景（星幕、实时天文月相、夜间灯塔光束与低眩光深色磨砂卡片）</sub>
    </td>
  </tr>
</table>

- **免 API Key 定位与真实昼夜运转**：画布模式支持「纯净画布 / 静态壁纸 / 天气主题」三选一；自动定位并按浏览器时区校正（亦可搜索手动锁定城市），按当地经纬度逐分钟推进太阳与月亮轨迹、晨昏渐明渐暗与实时天文月相；外观设为自动时随日出日落同步切换浅/深卡片，离线环境自动静默回退纯净画布。
- **四套实景风景与全页动效**：内置 **留白**（热气球）、**远山**（V 字雁群与山岚薄雾）、**潮汐**（海鸥、帆船与夜间灯塔）、**溪谷**（松林小屋与实时背光投影）四套动态风景；支持「固定 / 跟随滚动」两种平铺方式与一键「减弱动效」。
- **独立顶栏天气条与 7 日预报**：提供写实 3D / 细腻彩绘 / 通透琉璃 / 极简细线 4 套天气图标风格，搭配 1–3 列自由拖拽标题栏布局；桌面端悬停展示体感温度、风力、AQI、紫外线 UV 与 7 天高低温曲线，并支持在设置中按四季、昼夜、时段与天气实时预览。

---

### 3) 网站导航 + 网页收藏双模式，交互直觉顺手

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/webbookmarks.jpg" width="100%" alt="网页收藏模式预览" /><br />
      <sub>网页收藏模式（置顶徽章 + 极简悬停操作 + 行内分组工具）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/sidebar-nav.jpg" width="100%" alt="左侧分组目录轨" /><br />
      <sub>左侧分组目录轨（悬停预览分组名，点击平滑直达）</sub>
    </td>
  </tr>
</table>

- **双模式随心切换**：网站导航提供「小图标宫格 / 详情卡片」双布局，原生 `<a>` 链接完美支持 `Ctrl / Cmd / Shift` 修饰键打开；网页收藏专为文章、教程与资讯单页设计，支持一键置顶与快捷操作。
- **顺手自然的快捷操作**：支持站点长按拖拽跨组排序、分组直接拖拽重排、双击顶部标题或分组名原位直接改名、双击任意站点或收藏快速进入编辑；分组支持独立折叠并记忆状态，顶栏一键即可全部收起或展开。
- **左侧目录轨与跨字段实时检索**：分组较多时悬停左侧目录圆点即可预览并平滑跳转；切换模式保留搜索词，实时检索标题、网址、描述与多行备注。

---

### 4) 全局网络切换 & 多链接右键菜单

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/network-switch.jpg" width="100%" alt="全局网络切换下拉菜单" /><br />
      <sub>全局网络切换（一键切换默认 / 第 2 / 第 3 等多条线路）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/context-menu.jpg" width="100%" alt="多链接右键菜单与级联移动" /><br />
      <sub>增强右键菜单（主链接与多附加链接一键复制 + 跨组级联移动）</sub>
    </td>
  </tr>
</table>

- **一键全局切换线路 & 多链接管理**：适合同时维护外网、内网、Tailscale、备用镜像或 API 控制台的场景。顶栏网络切换按钮自动识别全站多链接配置，一键在多条线路间全局切换并记忆状态；在 **「系统设置 → 多链接管理」** 中自动汇总全部网站导航与网页收藏的链接数量，支持将「默认链接 / 第 2 链接 / 第 3 链接…」自由重命名（例如改为「内网链接」「Tailscale」），首页桌面端与移动端下拉菜单及悬停提示实时联动并同步云端。
- **增强右键菜单**：右键即可直达主链接（可自定义简短说明）及任意多条附加链接，右侧一键复制网址；内置 **「移动到 >」级联分组菜单**，无需打开弹窗即可快速跨组归类。

---

### 5) 清爽项目编辑 & 五源图标生态

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/edit-item-modal.jpg" width="100%" alt="三页签修改项目弹窗" /><br />
      <sub>三页签项目编辑（链接 / 图标 / 备注，结构清晰）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/icon-editor.jpg" width="100%" alt="五源图标管理工作区" /><br />
      <sub>五源图标中心（在线检索、离线自动缓存与像素级微调）</sub>
    </td>
  </tr>
</table>

- **三页签结构化编辑**：右上角集成 `分类 > 分组` 快捷切换，正文按 **链接 / 图标 / 备注** 清晰分区；内置一键获取域名前缀、域名与网页标题、URL 去重校验、不限数量的附加链接，以及支持最多 `4000` 字的多行备注（可搜索、可备份）。
- **五源离线图标体系**：整合 **站点图标智能探测**、**igoutu 在线搜索**、**Iconify 图标库**（服务端批量聚合缓存，稳定不破图）、**本地上传 / 外链** 与 **文字图标**；选中的在线图标自动落盘本地复用，支持 `±20px` 像素级居中缩放与背景色定制。

---

### 6) 高自由度外观与版面定制

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/settings-appearance.jpg" width="100%" alt="外观与布局设置中心" /><br />
      <sub>外观与画布定制（全局圆角、透明度、壁纸与精准数值微调）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/settings-topbar-style.jpg" width="100%" alt="顶栏文字与时钟样式自定义" /><br />
      <sub>顶栏文字与时钟样式（字号、颜色、透明度与加粗独立定制）</sub>
    </td>
  </tr>
</table>

- **所见即所得的外观掌控**：全局圆角（`0–30px`）、控件背景透明度（`0%–100%`）、壁纸模糊度（最高 `40px`）与亮暗遮罩全部配备全局统一的 **一体化加减步进滑块**（`- | 数值 单位 | +`，严格跟随全局圆角，支持拖动、点击、长按连续步进与直输数值），自带宽屏已上传壁纸库随心切换。
- **精细化顶栏与版面排版**：品牌标题、时间与日期可独立开关，并分别定制字号、颜色（含透明度）与粗细；画布最大宽度、各方向边距、分组间距以及图标行列间距等 8 项排版参数均可自由调节，兼顾极简留白与高密度看板需求。
- **清爽有序的系统设置**：主题与语言、详细设定、分组拖拽管理、上传文件管理、多链接管理、浏览器插件、导出与导入、我的信息、关于与账号管理一目了然，操作轻快零负担。

---

### 7) 素材资产管理与防误删保护

<img src="./doc/images/v2.20/file-manager.jpg" width="100%" alt="上传文件管理与防误删保护" />

- **图标与壁纸集中管理**：「图标素材」与「背景壁纸」分栏管理，支持按使用状态（**全部 / 使用中 / 未使用**）筛选、按文件名或关联站点检索及分页浏览。
- **引用保护 & 一键清理**：实时追踪卡片图标与桌面壁纸的引用关系，使用中的素材自动锁定防误删；筛选「未使用」素材支持二次确认后一键批量清理，轻松保持存储整洁。

---

### 8) 丝滑多语言、亮暗同步登录页与移动端体验

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/login-preview.jpg" width="100%" alt="浅色登录页预览" /><br />
      <sub>浅色登录页（自动同步公开壁纸、圆角与主题语言切换）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/v2.20/login-dark-preview.jpg" width="100%" alt="深色登录页预览" /><br />
      <sub>深色登录页（深石墨半透明卡片，柔和克制）</sub>
    </td>
  </tr>
</table>

<table>
  <tr>
    <td width="33.3%" align="center">
      <img src="./doc/images/v2.20/mobile-1.jpg" width="100%" alt="移动端网站导航" /><br />
      <sub>移动端网站导航</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/v2.20/mobile-3.jpg" width="100%" alt="移动端顶栏对称展开" /><br />
      <sub>顶栏对称展开工具栏</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/v2.20/mobile-2.jpg" width="100%" alt="移动端网页收藏" /><br />
      <sub>移动端网页收藏</sub>
    </td>
  </tr>
</table>

- **简 / 繁 / 英三语无感切换**：原生完整支持简体中文、繁體中文与 English（自动跟随系统语言），设置中切换语言即时生效、无需刷新页面。
- **高颜值亮暗登录页**：未登录态自动同步面板公开壁纸、遮罩与全局圆角风格，卡片顶部内置主题与语言切换，兼顾浅色通透与深色质感。
- **移动端专属打磨**：顶栏工具默认精简收纳，轻点对称展开主题、网络切换、设置与全局折叠，点空白逐级退出防误触；搭配四列均衡宫格、长按二级菜单与防缩放输入框，手机端同样顺手流畅。

---

### 9) 可靠备份、公开空间、站内热升级与全栈安全

- **完整 ZIP 备份与多源迁移**：支持一键导出包含全部图标、壁纸、分组站点与外观样式的完整 ZIP 备份包，导入支持「追加 / 覆盖」双模式（服务端单事务全量校验，异常整批回滚）；同时支持直接导入浏览器收藏夹 HTML 与从原 Sun-Panel 无缝迁移。
- **公开访客空间 & 私密分组隔离**：管理员可按分组灵活标记「公开 / 私密」，未登录访客可直接浏览公开导航与自定义多链接名称，私密内容严格隔离保护。
- **Linux / OpenWrt 站内一键原地热升级**：无需手动登录终端，在 **「系统设置 → 关于」** 点击「检查新版本」即可自动校验下载并原地平滑重启升级，同时直观展示当前运行平台（Docker / Linux / OpenWrt）、架构与系统详情。
- **轻量极速与全栈安全防线**：前后端按需分包、骨架屏过渡与升级自动清缓存；采用 `bcrypt` 密码哈希、IP 与账号双维度防爆破限流、严格 SVG 净化、SSRF 内网防护、可配置反代信任白名单、同源 `iframe` 隔离及完备的安全响应头（`CSP` / `COOP` / `CORP` / `X-Frame-Options` / `Permissions-Policy`）。

---

## 🧩 官方浏览器插件（Chrome / Edge）

专为自托管 AnGe-Panel 打造的官方 **Manifest V3** 配套浏览器扩展，零统计、零中转服务器，浏览器与你的自建面板直连通信。

<table>
  <tr>
    <td width="33.3%" align="center">
      <img src="./doc/images/extension/ext-quick-add-zh.png" width="100%" alt="AnGe-Panel 浏览器插件快捷添加（浅色）" /><br />
      <sub>一键快捷收藏（网站导航 / 网页收藏 + 图标自动提取）</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/extension/ext-duplicate-dark-zh.png" width="100%" alt="AnGe-Panel 浏览器插件重复检测（深色）" /><br />
      <sub>实时去重提醒（深色同步 + 右上角定位所在分组）</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/extension/ext-sync-bookmarks-zh.png" width="100%" alt="AnGe-Panel 浏览器插件同步收藏夹" /><br />
      <sub>分目录同步收藏夹（子目录合并 + 自动跳过已存在）</sub>
    </td>
  </tr>
</table>

### 核心能力

- **零配置无感配对 & 外观同步**：在浏览器打开并登录你的 AnGe-Panel 页面即可自动安全配对，无需手动填地址或账号密码；支持多面板一键扫描切换，并实时同步面板的浅色/深色主题、界面语言与全局圆角。
- **快捷收藏当前网页（`Alt+S` / 页面右键）**：一键添加到「网站导航」（默认精简根域名，轻点地址可切换完整 URL）或「网页收藏」（保留完整地址）；内置 `提取标题 | 域名前缀 | 域名` 工具、自动提取图标并离线缓存至面板，同时在右上角实时提示重复链接所在分组。
- **分目录同步浏览器书签**：支持 `书签栏 / 其他书签 / 移动设备` 切换，多级嵌套子目录自动合并为一级分组，支持全选、反选、逐项勾选并自动跳过面板中已存在的域名。
- **商店自动更新与离线包并存**：现已正式上架 [Chrome 应用商店](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff)（Chrome / Edge 均可一键安装并自动更新）；同时保留独立版本发布流（`ext-v*`），在面板 **「系统设置 → 浏览器插件」** 中可查看连接状态并下载最新离线包。

### 安装与连接

1. **Chrome 应用商店一键安装（推荐，Chrome / Edge 通用）**：打开 [Chrome 应用商店 — AnGe-Panel](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff)，点击 **「添加至 Chrome」** 即可安装（Microsoft Edge 浏览器同样可直接打开该链接一键安装，并随商店自动更新）。
2. **离线安装包手动安装（备用，无法访问商店或体验最新包时）**：
   - 登录你的 AnGe-Panel，进入 **「系统设置 → 浏览器插件」** 点击 **「下载安装包 (.zip)」**，或前往 [GitHub Releases](https://github.com/liandu2024/AnGe-Panel/releases) 下载最新 `ext-v*` 发布中的 `ange-panel-extension.zip` 并解压到本地固定目录；
   - 打开 `chrome://extensions/` 或 `edge://extensions/`，开启 **「开发人员模式」**，点击 **「加载已解压的扩展程序」** 并选择解压后的文件夹。
3. **自动配对**：安装完成后，回到已登录的 AnGe-Panel 网页刷新一次（或在 **「系统设置 → 浏览器插件」** 点击 **「自动连接」**），即完成绑定。

> 官方商店地址：[Chrome Web Store](https://chromewebstore.google.com/detail/ange-panel/bkhlfjcacmhiiodgmjibkmfomnamlmff)（扩展 ID：`bkhlfjcacmhiiodgmjibkmfomnamlmff`）。

---

## 🚀 三平台部署指南（Docker / Linux / OpenWrt）

AnGe-Panel 全面支持 **Docker 容器**、**Linux 原生单二进制** 与 **OpenWrt 路由器** 三种部署形态，全部支持自定义监听端口与无损升级：

| 部署平台 | 适用环境 | 支持架构 | 部署方式 | 升级方式 |
| :--- | :--- | :--- | :--- | :--- |
| **Docker**（推荐） | NAS / 云服务器 / 群晖 / 飞牛 / 极空间 | `amd64` / `arm64` | `docker run` / `docker-compose.yml` | 保留 `/data` 卷拉取新镜像无损升级 |
| **Linux 原生** | Ubuntu / Debian / CentOS / Alpine / Armbian / PVE | `amd64` / `arm64` / `armv7` / `386` / `riscv64` | 一键安装脚本（systemd，纯 Go 零依赖单二进制） | **站内一键原地热升级** 或 `--upgrade` |
| **OpenWrt 路由器** | OpenWrt 21.02–25.x / ImmortalWrt / iStoreOS | `x86_64` / `aarch64` / `armv7` / `i386` / `riscv64` | 一键脚本（兼容 `opkg`/`apk`）或 `.ipk` + LuCI 界面 | **站内一键原地热升级** 或 `--upgrade` |

### 🐳 1. Docker 部署（推荐）

在支持 Docker 的设备上执行以下命令即可一键启动：

```bash
docker run -d --name ange-panel --restart=unless-stopped \
  -p 3005:3005 \
  -v /root/ange-data:/data \
  ghcr.io/liandu2024/ange-panel:latest
```

> 说明：`/root/ange-data` 会持久化 `conf`、`database`、`uploads`、`runtime` 全部数据，后续升级只需保留该目录即可**无损升级**。也可使用仓库根目录的 [docker-compose.yml](./docker-compose.yml) 启动。

#### 无损升级

```bash
docker pull ghcr.io/liandu2024/ange-panel:latest
docker stop ange-panel && docker rm ange-panel
docker run -d --name ange-panel --restart=unless-stopped \
  -p 3005:3005 \
  -v /root/ange-data:/data \
  ghcr.io/liandu2024/ange-panel:latest
```

> 提示：如需自定义访问端口，Docker 桥接模式可直接修改宿主机映射 `-p 8080:3005`；使用 `--network host` 模式时可通过 `-e ANGE_PORT=8080` 直接指定容器监听端口。

---

### 🐧 2. Linux 原生部署（支持自定义端口与热升级）

提供零依赖纯 Go 静态单二进制（内嵌前端资源，无需 Node/Docker），原生支持 **Ubuntu / Debian / CentOS / Rocky / Fedora / Arch / Alpine / Armbian / PVE** 等发行版，覆盖 `amd64`、`arm64`、`armv7`、`386`、`riscv64` 架构；支持在 **「系统设置 → 关于」** 直接一键原地热升级。

#### 一键安装（交互或参数指定自定义端口）

```bash
# 默认安装（端口 3005，数据目录 /opt/ange-panel）。交互安装请下载脚本后执行 sudo sh install-linux.sh。
curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh

# 或非交互直接指定自定义端口与数据目录（示例：8080 端口）
curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh -s -- --port 8080 --data-dir /opt/ange-panel
```

> 国内网络可前置镜像加速变量：`GH_PROXY=https://gh-proxy.com/ curl -fsSL ...`

#### 常用维护（改端口 / 无损升级 / 卸载 / 日志）

```bash
# 随时修改监听端口并自动重启
curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh -s -- --set-port 8888

# 保留数据目录与自定义端口无损升级（也可在「系统设置 → 关于」一键热升级）
curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh -s -- --upgrade

# 卸载服务与程序（默认保留数据目录；加 --purge 可一并清除数据）
curl -fsSL https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-linux.sh | sudo sh -s -- --uninstall

# 查看服务状态与实时日志 / 重置管理员密码
sudo systemctl status ange-panel
sudo journalctl -u ange-panel -f
sudo /usr/local/bin/ange-panel -data-dir /opt/ange-panel -password-reset
```

---

### 📡 3. OpenWrt 路由器部署（procd + UCI + `.ipk` + LuCI）

专为 OpenWrt 21.02–25.x / Snapshot（同时兼容 `opkg` 与 `apk`）/ ImmortalWrt / iStoreOS 优化：
- **零 CGO 全静态运行**，直接兼容 OpenWrt musl 环境；
- **闪存友好**：默认关闭本地日志文件（日志直进内存 `logread`），且首次安装自动检测目标分区剩余空间（大于 64MB 自动初始化完整默认书签与壁纸种子包，小闪存路由器自动跳过大体积种子包以防写满 Flash，支持 `--with-seed` / `--no-seed` 手动控制）；
- **站内热升级 & 优雅停机**：支持在 **「系统设置 → 关于」** 一键原地热升级；收到 `SIGTERM` 自动排空请求并执行 SQLite `WAL checkpoint`，降低路由器重启丢数据风险。

#### 方式一：一键安装脚本（推荐，自动识别架构并同步配置 procd / UCI / LuCI）

```sh
# 默认端口 3005 安装
sh -c "$(wget -qO- https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-openwrt.sh)"

# 指定自定义端口（如 8080）与外挂存储数据目录（适合内置 Flash 较小的路由器）
wget -qO /tmp/install-openwrt.sh https://raw.githubusercontent.com/liandu2024/AnGe-Panel/main/scripts/install-openwrt.sh
sh /tmp/install-openwrt.sh --port 8080 --data-dir /mnt/sda1/ange-panel
```

#### 方式二：安装 Release 中的 `.ipk` 软件包（OpenWrt 21.02–24.10 `opkg`）

> OpenWrt 25.x / iStoreOS 25.x 已切换为 `apk` 包管理器，推荐使用上方「方式一」一键脚本；OpenWrt 21.02–24.10（`opkg`）两种方式均可。

从 [GitHub Releases](https://github.com/liandu2024/AnGe-Panel/releases) 下载对应架构的 `ange-panel_<版本>_<架构>.ipk` 及架构无关的 `luci-app-ange-panel_<版本>_all.ipk`：

```sh
opkg install ange-panel_*_*.ipk luci-app-ange-panel_*_all.ipk
```

安装完成后刷新 OpenWrt 管理后台，即可在 **「服务 → AnGe-Panel」** 中可视化开关服务、修改自定义端口/数据目录并一键打开面板。

#### OpenWrt 修改端口与日常管理

```sh
# 通过 UCI 一行修改自定义端口并自动重载生效
uci set ange-panel.main.port='8080'
uci commit ange-panel
/etc/init.d/ange-panel restart

# 查看运行日志（内存循环日志，不写闪存）
logread -e ange-panel

# 无损升级（保留自定义端口与数据目录，亦可在「系统设置 → 关于」一键热升级）
sh /tmp/install-openwrt.sh --upgrade
```

---

## ⚙️ 命令行参数与环境变量参考

自定义监听端口优先级（由高到低）：**`-port` 参数 > `ANGE_PORT` 环境变量 > `conf/conf.ini` (`http_port`) > 默认 `3005`**。

| 参数 | 环境变量 | 说明 | 默认值 |
| :--- | :--- | :--- | :--- |
| `-port` | `ANGE_PORT` | 自定义 HTTP 监听端口（1–65535） | `3005`（或 `conf.ini`） |
| `-host` | `ANGE_HOST` | 自定义绑定地址（如 `127.0.0.1`、`192.168.1.1`） | 空（监听全部网卡） |
| `-data-dir` | `ANGE_DATA_DIR` | 数据根目录（存放 `conf/`、`database/`、`uploads/`、`runtime/`） | 当前目录 |
| `-web-dir` | `ANGE_WEB_DIR` | 可选外部前端目录（存在时优先覆盖内嵌前端） | 自动探测 `./web` 或内置资源 |
| `-log-file` | `ANGE_LOG_FILE` | 是否写入滚动日志文件（`false` 时仅输出 stdout） | `true`（服务脚本默认 `false`） |
| `-version` | — | 查看版本号与编译架构后退出 | — |
| `-password-reset` | — | 重置首位管理员密码（可搭配 `-data-dir` 使用） | — |

---

## 🔐 首次登录

访问地址：`http://[部署设备的IP]:3005`

- **默认管理员账号**：`admin`
- **默认管理员密码**：`admin`

首次启动会自动初始化示例分组、网站/网页链接及离线高清图标壁纸。

> ⚠️ **安全提醒**：首次登录后请尽快在「系统设置 → 我的信息」中修改默认管理员密码！

---

## 📋 文档与更新日志

- [中文文档](./README.md)
- [English Documentation](./README_EN.md)
- [完整更新日志（UPDATELOG.md）](./UPDATELOG.md)
- [软件许可协议（LICENSE）](./LICENSE)
- [第三方开源组件声明（THIRD_PARTY_LICENSES.md）](./THIRD_PARTY_LICENSES.md)

---

## 🏖️ 交流与生态

- [安格视界 Telegram 群](https://t.me/angeworld2024)
- [安格超市（VPS / 住宅 IP / 账号等）](https://blog.angeworld.cc/market)
- **OPENDOOR**：[按需付费 AI 接口](https://ai.opendoor.sbs)
- **DownMan**：[极速下载工具](https://downman.sbs)
- **TOPIP**：[纯净住宅 IP](https://topip.sbs)

---

## ❤️ 许可与致谢

- **软件发布与许可**：本仓库为 AnGe-Panel 官方预编译包发布与安装分发仓库（闭源软件，保留源代码版权，允许个人或内部自托管自由下载安装），详见 [LICENSE](./LICENSE)。
- 本项目基于 [Sun-Panel v1.3.0 开源版](https://github.com/hslr-s/sun-panel)（MIT License，`Copyright (c) 2023 红烧猎人`）二次开发，感谢原作者的辛勤付出！
- 在线图标检索生态接入 [igoutu.cn](https://igoutu.cn/icons) 与 [Iconify](https://iconify.design/)，全部第三方开源组件许可声明见 [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)。

---

[![Star History Chart](https://api.star-history.com/svg?repos=liandu2024/AnGe-Panel&type=Date)](https://star-history.com/#liandu2024/AnGe-Panel&Date)
