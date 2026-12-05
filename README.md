[[ 简体中文 ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README.md) |
[[ English ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README_EN.md)

<div align="center">

<img src="./doc/images/v2.20/main-preview.jpg" width="100%" alt="AnGe-Panel 主界面浅色预览" />

# AnGe-Panel

[![GitHub Release](https://img.shields.io/github/v/release/liandu2024/AnGe-Panel?color=0F766E&label=Release)](https://github.com/liandu2024/AnGe-Panel/releases)
[![GitHub](https://img.shields.io/badge/GitHub-AnGe--Panel-242424?logo=github)](https://github.com/liandu2024/AnGe-Panel)
[![Docker](https://img.shields.io/badge/GHCR-Docker-1c7aed?logo=docker&logoColor=fff)](https://github.com/liandu2024/AnGe-Panel/pkgs/container/ange-panel)
[![Telegram](https://img.shields.io/badge/Telegram-安格视界群-229ED9?logo=telegram&logoColor=fff)](https://t.me/angeworld2024)

**高颜值、轻量级、开箱即用的个人网站导航与网页收藏面板。**

*A modern, lightweight website navigation & webpage bookmarks panel.*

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

### 2) 网站导航 + 网页收藏双模式，交互直觉顺手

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

### 3) 全局网络切换 & 多链接右键菜单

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

- **一键全局切换线路**：适合同时维护外网、内网、备用镜像或 API 控制台的场景。顶栏网络切换按钮会自动识别全站多链接配置，一键在「默认链接 / 第 2 链接 / 第 3 链接…」间全局切换并记忆状态；处于非默认线路时显示清晰角标，未配置对应线路的站点自动沿用默认地址。
- **增强右键菜单**：右键即可直达主链接（可自定义简短说明）及任意多条附加链接，右侧一键复制网址；内置 **「移动到 >」级联分组菜单**，无需打开弹窗即可快速跨组归类。

---

### 4) 清爽项目编辑 & 五源图标生态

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

### 5) 高自由度外观与版面定制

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

- **所见即所得的外观掌控**：全局圆角（`0–30px`）、控件背景透明度（`0%–100%`）、壁纸模糊度（最高 `40px`）与亮暗遮罩全部支持滑块拖动及数值直改，自带宽屏已上传壁纸库随心切换。
- **精细化顶栏与版面排版**：品牌标题、时间与日期可独立开关，并分别定制字号、颜色（含透明度）与粗细；画布最大宽度、各方向边距、分组间距以及图标行列间距等 8 项排版参数均可自由调节，兼顾极简留白与高密度看板需求。
- **清爽有序的设置中心**：主题与语言、详细设定、分组拖拽管理、素材库、备份导入导出与账号管理一目了然，个人信息页支持内联改密，操作轻快零负担。

---

### 6) 素材资产管理与防误删保护

<img src="./doc/images/v2.20/file-manager.jpg" width="100%" alt="上传文件管理与防误删保护" />

- **图标与壁纸集中管理**：「图标素材」与「背景壁纸」分栏管理，支持按使用状态（**全部 / 使用中 / 未使用**）筛选、按文件名或关联站点检索及分页浏览。
- **引用保护 & 一键清理**：实时追踪卡片图标与桌面壁纸的引用关系，使用中的素材自动锁定防误删；筛选「未使用」素材支持二次确认后一键批量清理，轻松保持存储整洁。

---

### 7) 丝滑多语言、亮暗同步登录页与移动端体验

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

### 8) 可靠备份、长效会话与全栈安全

- **原子级导入导出**：完整 JSON 备份支持「追加 / 覆盖」双模式，保留分组图标、描述与展示顺序；覆盖导入走服务端单事务全量校验，异常自动整批回滚，绝不损坏原有数据。
- **轻量极速与长效在线**：前后端按需分包加载、与真实布局一致的骨架屏过渡、强 `ETag` 协商缓存与升级自动清缓存；登录会话持久有效，退出登录或修改密码即时失效。
- **全栈安全防线**：采用 `bcrypt` 密码哈希、IP 与账号双维度防爆破限流、严格 SVG 净化、SSRF 内网防护、可配置反代信任白名单、同源 `iframe` 隔离及完备的安全响应头（`CSP` / `COOP` / `CORP` / `X-Frame-Options` / `Permissions-Policy`）。

---

## 🐳 Docker 部署（推荐）

在支持 Docker 的设备上执行以下命令即可一键启动：

```bash
docker run -d --name ange-panel --restart=unless-stopped \
  -p 3005:3005 \
  -v /root/ange-data:/data \
  ghcr.io/liandu2024/ange-panel:latest
```

> 说明：`/root/ange-data` 会持久化 `conf`、`database`、`uploads`、`runtime` 全部数据，后续升级只需保留该目录即可**无损升级**。也可使用仓库根目录的 [docker-compose.yml](./docker-compose.yml) 启动。

### 无损升级

```bash
docker pull ghcr.io/liandu2024/ange-panel:latest
docker stop ange-panel && docker rm ange-panel
docker run -d --name ange-panel --restart=unless-stopped \
  -p 3005:3005 \
  -v /root/ange-data:/data \
  ghcr.io/liandu2024/ange-panel:latest
```

---

## 🔐 首次登录

访问地址：`http://[部署设备的IP]:3005`

- **默认管理员账号**：`admin`
- **默认管理员密码**：`admin`

首次启动会自动初始化示例分组、网站/网页链接及离线高清图标壁纸。

> ⚠️ **安全提醒**：首次登录后请尽快在「系统应用 → 我的信息」中修改默认管理员密码！

---

## 📋 文档与更新日志

- [中文文档](./README.md)
- [English Documentation](./README_EN.md)
- [完整更新日志（UPDATELOG.md）](./UPDATELOG.md)

---

## 🏖️ 交流与生态

- [安格视界 Telegram 群](https://t.me/angeworld2024)
- [安格超市（VPS / 住宅 IP / 账号等）](https://blog.angeworld.cc/market)
- **OPENDOOR**：[按需付费 AI 接口](https://ai.opendoor.sbs)
- **DownMan**：[极速下载工具](https://downman.sbs)
- **TOPIP**：[纯净住宅 IP](https://topip.sbs)

---

## ❤️ 致谢

- 本项目基于 [Sun-Panel v1.3.0 开源版](https://github.com/hslr-s/sun-panel) 二次开发，感谢原作者的辛勤付出！
- 在线图标检索生态接入 [igoutu.cn](https://igoutu.cn/icons) 与 [Iconify](https://iconify.design/)。

---

[![Star History Chart](https://api.star-history.com/svg?repos=liandu2024/AnGe-Panel&type=Date)](https://star-history.com/#liandu2024/AnGe-Panel&Date)
