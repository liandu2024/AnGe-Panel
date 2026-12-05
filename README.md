[[ 简体中文 ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README.md) |
[[ English ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README_EN.md)

<div align="center">

<img src="./doc/images/main-preview.jpg" width="100%" alt="AnGe-Panel v2.20 主界面浅色预览" />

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

## ✨ 界面预览与核心亮点（v2.20）

### 1) 亮暗双主题、5px 同心圆角与智能动态壁纸

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/main-preview.jpg" width="100%" alt="浅色模式首页" /><br />
      <sub>浅色模式（薄荷蓝壁纸 + 5px 同心圆角顶栏 + 全局网络切换与折叠）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/dark-preview.jpg" width="100%" alt="深色模式首页" /><br />
      <sub>深色模式（独立 60% 暗色遮罩 + 柔和低眩光磨砂控件）</sub>
    </td>
  </tr>
</table>

- **亮/暗主题与纯净画布自适应**：支持「跟随系统 / 亮色 / 暗色」三态切换，壁纸遮罩按亮暗主题独立配置（默认浅色 `10%`、深色 `60%`），并根据可视区壁纸亮度自动适配前景字色；深色模式柔化悬停光晕消除过曝，无壁纸纯净画布模式强化前背景分层对比并全局去除边缘暗角渐变。
- **全站 5px 边距与精确同心圆角**：首页顶栏（分类页签、搜索框、右侧工具栏）、搜索引擎弹出条与系统设置/编辑弹窗全部分段页签统一 `5px` 外边缘内边距（外高 `42px` / 内高 `32px`），外圆角跟随全局圆角（上限开放至 `30px`），内块同步按 `R - 5px` 保持全区间精确同心几何；全站实心主按钮统一深松石绿 `#0F766E`。
- **单行一体化顶栏与原生标题体验**：集成品牌标题（支持**原生鼠标拖拽划选复制**，并保留**双击原位无框改名**）、时钟与日期、「网站导航 / 网页收藏」切换、多引擎搜索框（支持 `/` 快捷键与中文输入法安全回车）以及主题、网络切换、设置与全局一键折叠 `^` 入口，悬停不透明度柔和增强 `20%`。
- **开箱即用种子库**：首次启动自动预置精选分组与站点（网站导航 6 组、网页收藏 3 组共 `117` 项，以及 `61` 项离线高清图标与壁纸），部署即享完整视觉体验。

---

### 2) 网站导航 + 网页收藏双模式 & 分组快捷交互

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/webbookmarks.jpg" width="100%" alt="网页收藏模式预览" /><br />
      <sub>网页收藏模式（置顶徽章 + 无框悬停快捷操作 + 分组行内工具）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/sidebar-nav.jpg" width="100%" alt="左侧分组目录轨" /><br />
      <sub>左侧分组目录轨（悬停预览分组气泡，点击一键平滑定位）</sub>
    </td>
  </tr>
</table>

- **网站导航 & 网页收藏双模式**：网站导航支持「小图标宫格 / 详情卡片」双布局、原生 `<a>` 链接（`Ctrl / Cmd / Shift` 修饰键新标签打开）与**长按 `350ms` 组内/跨组原子拖拽排序**；网页收藏支持**一键置顶/取消置顶**（标题后方精致「置顶」徽章）与无框悬停快捷编辑/删除；桌面端**双击站点图标或收藏条目**可直接弹出「修改项目」编辑弹窗。
- **首页分组行交互全面升级**：分组名称左侧新增 **6 点拖拽把手**，直接按住即可整组重排并自动持久化；悬停分组行动态显现修改名称图标与 `+` 号，点击或**鼠标双击分组名**即可无框零位移原位行内改名；行尾新增 `^` 箭头支持点击整行平滑折叠/展开并记忆状态，配合顶栏右上角 `^` 一键全部折叠或展开当前页签全部分组。
- **左侧分组目录轨与实时检索**：悬停目录圆点即刻预览分组名并一键跳转，布局间距变化时自动重算坐标；切换模式保留搜索关键词，实时检索标题、网址、描述与多行备注。

---

### 3) 全局网络切换 & 多链接右键菜单

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/network-switch.jpg" width="100%" alt="全局网络切换下拉菜单" /><br />
      <sub>全局网络切换（拓扑节点图标 + 数字角标 + 动态探测多级链接）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/context-menu.jpg" width="100%" alt="多链接右键菜单与级联移动" /><br />
      <sub>增强右键菜单（主链接与多附加链接一键复制 + 「移动到 >」级联分组）</sub>
    </td>
  </tr>
</table>

- **全局网络切换（多链接一键切换）**：顶栏「主题 ⌄」与「设置」之间新增拓扑节点图标「网络切换 ⌄」下拉按钮，自动全局检查全部项目的链接数量——仅存在单链接时自动置灰禁点防误触，配置第 2、第 3 及更多链接后自动激活并动态展示「默认链接 / 第2链接 / 第3链接…」并持久化记忆；切换非默认链接时图标显示清晰数字角标，未配置对应额外链接的站点自动回退默认链接。
- **增强右键菜单**：完整展示主链接（支持自定义简短说明）及任意多条附加链接（如内网入口、备用镜像、API 控制台），右侧对齐一键复制图标；内置 **「移动到 >」级联分组菜单**，一键跨组移动并原子持久化排序。

---

### 4) 三页签项目编辑 & 五源图标生态

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/edit-item-modal.jpg" width="100%" alt="三页签修改项目弹窗" /><br />
      <sub>三页签「修改项目」弹窗（5px 同心分段：链接 / 图标 / 备注）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/icon-editor.jpg" width="100%" alt="五源图标管理工作区" /><br />
      <sub>五源在线图标搜索、自动离线落盘与 ±20px 像素级微调</sub>
    </td>
  </tr>
</table>

- **清晰三页签弹窗**：右上角紧凑集成 `分类 > 分组` 面包屑选择器，正文分为 **链接 / 图标 / 备注** 三页签；内置一键「获取域名前缀 / 获取域名 / 获取标题」、URL 去重校验、主链接简短说明与多附加链接管理；独立「备注」支持最多 `4000` 字多行文本并纳入首页搜索与备份。
- **五源图标管理体系**：支持 **站点图标智能探测**、**igoutu 在线图标**、**Iconify 图标库**（服务端批量聚合预热缓存，规避限流破图）、**本地上传 / 外链** 与 **文字图标**；所有选中的在线图标自动下载落盘至本地复用，支持 `±20px` 像素级居中缩放微调与背景色自定义。

---

### 5) 重构系统应用、外观与顶栏时钟深度定制

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/settings-appearance.jpg" width="100%" alt="系统应用详细设定" /><br />
      <sub>重构侧边栏与详细设定（圆角开放至 30px + 滑块右侧可编辑数字框）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/settings-topbar-style.jpg" width="100%" alt="顶栏文字与时钟样式独立自定义" /><br />
      <sub>顶栏文字与时钟样式（标题/分隔符/时间/日期字号、颜色与加粗自定义）</sub>
    </td>
  </tr>
</table>

- **系统应用信息架构重构**：侧边栏独立拆分「主题与语言」为首页签，外观设置升级为「详细设定」，管理员专属「账号管理」置底独立分隔，左侧底部精简为 `昵称（角色）+ 退出 >`；「我的信息」改为页面内联直接改密；「分组管理」新增 6 点拖拽把手支持直接拖拽即排。
- **顶栏文字与时钟样式独立定制**：「详细设定 → 顶栏、时钟与搜索栏」拆分「显示顶部标题」与「显示顶部时钟和日期」独立开关，新增「顶栏文字与时钟样式」配置区，支持分别调整标题、时间、日期字号，以及独立定义标题、中间分隔 `|`、时间、日期的颜色（含透明度与一键恢复默认自动）和加粗状态。
- **全面外观、壁纸与 8 项间距精调**：全局圆角放宽至 `0px–30px`（6 档快捷预设）、控件背景透明度（`0%` 实色 → `100%` 全透 + 5 档预设）、壁纸模糊最高 `40px`、「选择已上传壁纸」弹窗升级 `960px` 四列宽屏预览；新增「图标列间距」组成 **8 项间距体系（上限 `100px`）**，全站 **13 处滑块右侧全部改为可编辑数字文本框**，默认宽屏布局最大宽 `1300px` 且老用户自定义值升级无损保留。

---

### 6) 上传文件防误删管理 & 一键清理未使用素材

<img src="./doc/images/file-manager.jpg" width="100%" alt="上传文件管理与防误删保护" />

- **分类管理与防误删保护**：「图标素材」与「背景壁纸」分栏管理，支持 **全部 / 使用中 / 未使用** 状态筛选与按文件名/关联站点检索；实时统计导航卡片图标与当前桌面壁纸引用情况，正在使用中的素材自动锁定**防误删保护**。
- **未使用一键批量清理 & 统一分页**：在「图标素材」与「背景壁纸」的「未使用」筛选下统一新增**「一键删除」**按钮，二次确认后分批清理未引用素材；底部接入全局统一分页组件 `AppPagination`（范围摘要、等高页码与每页条数选择器），同步应用于「账号管理」与「上传文件管理」。

---

### 7) 无刷新三语切换、亮暗重构登录页与移动端专属体验

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/login-preview.jpg" width="100%" alt="浅色登录页预览" /><br />
      <sub>浅色登录页（同步公开壁纸与圆角 + 内置主题与简/繁/英三语切换）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/login-dark-preview.jpg" width="100%" alt="暗色重构登录页预览" /><br />
      <sub>暗色重构登录页（深石墨半透明卡片 + 1px 细边框 + 无包边透明 Logo）</sub>
    </td>
  </tr>
</table>

<table>
  <tr>
    <td width="33.3%" align="center">
      <img src="./doc/images/mobile-1.jpg" width="100%" alt="移动端网站导航" /><br />
      <sub>移动端网站导航（精简 <code>&lt; ^</code> 胶囊）</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/mobile-3.jpg" width="100%" alt="移动端顶栏对称展开" /><br />
      <sub>移动端顶栏展开（<code>&gt; 主题 网络 设置 ^</code>）</sub>
    </td>
    <td width="33.3%" align="center">
      <img src="./doc/images/mobile-2.jpg" width="100%" alt="移动端网页收藏" /><br />
      <sub>移动端网页收藏（置顶徽章 + 分组折叠）</sub>
    </td>
  </tr>
</table>

- **简 / 繁 / 英三语无刷新即时切换**：原生完整对齐简体中文、繁體中文与 English（默认跟随系统），全站统一单线矢量主题图标与无包边字标（`简` / `繁` / `EN`）；在系统设置中切换语言**不再刷新整页或关闭弹窗**，标题、表单、表格与时钟日期实时同步生效。
- **亮暗重构登录页**：未登录态自动同步公开壁纸、主题遮罩与全局圆角；暗色登录页采用深石墨半透明卡片、`1px` 细边框与无包边透明 Logo，对比克制且彻底消除浏览器自动填充色块撕裂。
- **移动端对称展开顶栏与逐级退出**：右侧工具胶囊精简为 `< ^`，点击 `<` 向左对称展开 `> 主题 网络切换 设置 ^` 五图标；搜索框新增 `>` 收起按钮；展开态下轻点外部任意区域逐级关闭菜单并拦截底层误触，完美兼容 iOS Safari；配合四列均分 `64×64px` 图标宫格、长按二级菜单与 `16px` 防缩放输入框。

---

### 8) 原子备份、真实骨架屏与全栈安全加固

- **全链路原子导入导出**：支持完整 JSON 备份导出与「追加 / 覆盖」双模式导入，完整保留分组图标、描述与展示顺序，兼容旧版裸域名与 `lanUrl` 历史格式；覆盖导入走后端单事务全量校验与 `10MB` 保护，异常自动整批回滚，绝不损坏原有数据。
- **真实对齐骨架屏 & 持久化无限会话**：首页骨架屏按当前模式与布局结构本地记忆对齐，大幅减轻刷新与切页视觉跳动；登录会话升级为**持久化无限期**（仅主动退出登录、修改密码或停用账号时即时失效）；系统设置异步分包自带加载态与升级失效自动恢复兜底。
- **全栈安全与性能优化**：用户密码全面升级 `bcrypt` 哈希（老版本三重 MD5 登录无感自动升级），具备 IP + 账号双维度防爆破限流、基于 `encoding/xml` 的严格 SVG 净化、内网/CGNAT SSRF 防护、默认不信任伪造反代头（支持 `conf.ini` 显式配置 `trusted_proxies`）、同源 `iframe` 隔离及全站安全响应头（`CSP` / `COOP` / `CORP` / `X-Frame-Options` / `Permissions-Policy`）；前端按需分包懒加载，后端入口强 `ETag` `304` 协商缓存并保留 `bfcache`。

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
