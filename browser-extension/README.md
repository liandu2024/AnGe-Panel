# AnGe-Panel 浏览器扩展（Edge / Chrome）

面向自托管 **AnGe-Panel** 的轻量级 Manifest V3 浏览器扩展，支持：

- **零配置自动连接**：无需在扩展中手动填写地址与账号密码；在浏览器打开并登录你的 AnGe-Panel 网页，自动完成安全配对。
- **快捷添加当前网页**：支持一键添加到「网站导航」（默认自动精简为根地址）或「网页收藏」（保留完整 URL），支持 `提取域名前缀 | 域名`、原地新建分组与页面右键菜单。
- **自动图标与文字降级**：默认自动获取网站本身图标并离线落盘至面板，获取不到自动降级为原生文字图标，后续可在 AnGe-Panel 面板自由修改。
- **分目录同步浏览器书签**：支持按 `书签栏 / 其他书签 / 移动设备` 切换来源，多级嵌套子目录自动合并为第一级目录，统一同步至「网站导航」并按完整域名自动去重。

## 构建与打包

```bash
cd browser-extension
pnpm install
pnpm test
pnpm type-check
pnpm pack:zip
```

构建完成后：
- 可直接加载的解压目录：`browser-extension/dist/`
- 可直接分发的压缩包：`browser-extension/ange-panel-extension-v<版本>.zip`（同时自动同步至仓库 `public/ange-panel-extension.zip` 与 `dist/ange-panel-extension.zip`）

## 在 Chrome / Edge 中安装测试

1. 打开 `chrome://extensions/` 或 `edge://extensions/`；
2. 开启右上角/左侧的 **开发人员模式（Developer mode）**；
3. 点击 **加载已解压的扩展程序（Load unpacked）**，选择 `browser-extension/dist/`；
4. 在浏览器中打开并登录你的 AnGe-Panel 页面（如 `http://192.168.1.10:3005`），看到页面右上角提示「已自动连接浏览器扩展」后即可开始使用（快捷键 `Alt+S`）。
