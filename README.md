[[ 简体中文 ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README.md) |
[[ English ]](https://github.com/liandu2024/AnGe-Panel/blob/main/README_EN.md)

<div align="center">

<img src="./doc/images/main-preview.jpg" width="100%" alt="AnGe-Panel 主界面浅色预览" />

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

### 1) 亮暗双主题与智能动态壁纸

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/main-preview.jpg" width="100%" alt="浅色模式首页" /><br />
      <sub>浅色模式（默认清新薄荷蓝壁纸 + 10% 遮罩）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/dark-preview.jpg" width="100%" alt="深色模式首页" /><br />
      <sub>深色模式（独立 60% 暗色遮罩 + 磨砂玻璃控件）</sub>
    </td>
  </tr>
</table>

- **亮/暗主题自适应**：支持「跟随系统 / 浅色 / 深色」三态切换，壁纸遮罩按亮暗主题独立配置（默认浅色 `10%`、深色 `60%`），并根据可视区壁纸亮度自动适配前景字色与悬停松石绿/暖金光晕。
- **单行一体化顶栏**：集成品牌标题、时钟、「网站导航 / 网页收藏」切换胶囊、多引擎搜索框（支持 `/` 快捷键与中文输入法安全回车）以及主题/设置入口，悬停时控件不透明度柔和增强 `20%`。
- **开箱即用种子库**：首次启动自动预置精选分组、常用站点与离线高清图标壁纸，启动即可获得完整视觉体验。

---

### 2) 网站导航 + 网页收藏双模式

<img src="./doc/images/webbookmarks.jpg" width="100%" alt="网页收藏模式预览" />

- **网站导航模式**：适合管理站点与服务入口（AI 工具、NAS、博客、后台系统等），支持「小图标宫格」与「详情卡片」双布局、原生 `<a>` 链接（支持 `Ctrl / Cmd / Shift` 修饰键新标签打开）以及**长按 `350ms` 组内与跨组拖拽排序**（后端单事务原子保存，失败自动回滚）。
- **网页收藏模式**：专为文章、教程、新闻单页打造，支持**一键置顶/取消置顶**（标题后方精致「置顶」徽章）、悬停快捷编辑与删除，全部操作本地无刷新即时响应。
- **状态记忆与实时检索**：自动记忆上次所在模式，切换模式不丢失搜索关键词，实时匹配标题、网址、描述与多行备注。

---

### 3) 左侧分组目录轨 & 多链接右键菜单

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/sidebar-nav.jpg" width="100%" alt="左侧分组目录轨" /><br />
      <sub>左侧分组目录轨（悬停显示分组气泡，点击一键定位）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/context-menu.jpg" width="100%" alt="多链接右键菜单与级联移动" /><br />
      <sub>右键菜单（主链接 + 附加链接一键复制 + 移动到分组）</sub>
    </td>
  </tr>
</table>

- **左侧分组目录轨**：分组较多时无需长距离滚屏，悬停目录圆点即可预览分组名称，点击一键平滑跳转，布局或间距变更时自动重算位置。
- **增强右键菜单**：支持展示主链接（可自定义简短说明）及任意多条附加链接（如内网入口、备用站、API 控制台），右侧对齐一键复制图标；内置 **「移动到 >」级联分组菜单**，一键跨组移动并原子持久化排序。

---

### 4) 三页签项目编辑 & 五源图标生态

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/edit-item-modal.jpg" width="100%" alt="三页签修改项目弹窗" /><br />
      <sub>三页签「修改项目」弹窗（链接 / 图标 / 备注）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/icon-editor.jpg" width="100%" alt="五源图标管理工作区" /><br />
      <sub>五源在线图标搜索、自动离线落盘与像素级微调</sub>
    </td>
  </tr>
</table>

- **清晰三页签弹窗**：右上角紧凑集成 `分类 > 分组` 面包屑选择器，正文分为 **链接 / 图标 / 备注** 三页签；内置一键「获取域名前缀 / 获取域名 / 获取标题」、URL 去重校验、主链接简短说明与多附加链接管理；独立「备注」支持最多 `4000` 字多行文本并纳入首页搜索与备份。
- **五源图标管理体系**：支持 **站点图标智能探测**、**igoutu 在线图标**、**Iconify 图标库**（服务端批量聚合预热缓存，规避限流破图）、**本地上传 / 外链** 与 **文字图标**；所有选中的在线图标自动下载落盘至本地复用，支持 `±20px` 像素级居中缩放微调与背景色自定义。

---

### 5) 深度外观定制 & 上传文件防误删管理

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./doc/images/settings-appearance.jpg" width="100%" alt="外观与布局设置中心" /><br />
      <sub>外观与布局（全局圆角、控件透明度、壁纸模糊与间距）</sub>
    </td>
    <td width="50%" align="center">
      <img src="./doc/images/file-manager.jpg" width="100%" alt="上传文件管理与防误删保护" /><br />
      <sub>上传文件管理（分类、使用状态筛选、搜索、分页与防误删）</sub>
    </td>
  </tr>
</table>

- **全面外观与布局自定义**：全局圆角（`0px–24px` + 4 档预设）、控件背景色透明度（`0%` 实色 → `100%` 全透直观滑块 + 5 档预设）、壁纸模糊度最高开放至 `40px`、纯净画布/壁纸模式一键切换、最大宽度与各级间距精细调节，修改自动串行同步云端。
- **上传文件管理升级**：「图标素材」与「背景壁纸」分类管理，支持 **全部 / 使用中 / 未使用** 状态筛选、按文件名或关联站点检索及分页展示；实时统计卡片图标与当前桌面壁纸引用情况，正在使用中的素材自动开启**防误删保护**。
- **全站视觉一致性**：统一 Lucide `1.8px` 线性图标、四边 `16px` 弹窗内边距、关闭按钮悬停反馈与全局自定义提示 `GlobalTooltip`。

---

### 6) 三语国际化、登录页与移动端专属体验

<table>
  <tr>
    <td width="54%" align="center">
      <img src="./doc/images/login-preview.jpg" width="100%" alt="登录页预览" /><br />
      <sub>登录页（自动同步公开壁纸与圆角，内置主题与简/繁/英三语切换）</sub>
    </td>
    <td width="23%" align="center">
      <img src="./doc/images/mobile-1.jpg" width="100%" alt="移动端网站导航" /><br />
      <sub>移动端网站导航</sub>
    </td>
    <td width="23%" align="center">
      <img src="./doc/images/mobile-2.jpg" width="100%" alt="移动端网页收藏" /><br />
      <sub>移动端网页收藏</sub>
    </td>
  </tr>
</table>

- **简 / 繁 / 英三语完整对齐**：支持简体中文、繁體中文与 English（默认跟随系统），登录页卡片顶部直接内置主题与语言切换器，未登录态自动同步公开壁纸与全局圆角外观。
- **移动端精调体验**：单行等距操作顶栏、四列均分 `64×64px` 图标宫格、长按唤起二级菜单（带防误触透传保护）、输入框保底 `16px` 字号防 iOS 自动缩放。
- **原子导入导出**：支持完整 JSON 备份导出与「追加 / 覆盖」双模式导入；覆盖导入走后端单事务全量校验与替换，异常自动整批回滚，绝不损坏原有数据。

---

### 7) 性能与全栈安全加固

- **安全防护**：账号密码全面升级 `bcrypt` 哈希（老版本三重 MD5 账号登录无感自动升级），具备 IP + 账号双维度防爆破限流、持久化长会话（主动退出/改密即时失效）、基于 `encoding/xml` 的严格 SVG 净化、内网/CGNAT SSRF 防护、默认不信任伪造反代头（支持 `conf.ini` 显式配置 `trusted_proxies`）、同源 `iframe` 隔离及全站安全响应头（`CSP` / `COOP` / `CORP` / `X-Frame-Options` / `Permissions-Policy`）。
- **加载与缓存**：前端按需异步分包懒加载，后端对入口 HTML 提供强 `ETag` `304` 协商缓存并保留 `bfcache`，升级部署后自动清理旧缓存避免白屏。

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
