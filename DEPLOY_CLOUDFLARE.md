# AnGe-Panel 部署到 Cloudflare Workers 免费版

所有命令均在**仓库根目录**执行。下面提供两种部署方式：

- **方式 A（推荐）**：通过 Cloudflare Dashboard 连接 GitHub 仓库自动构建部署（Workers Builds），无需本地配置 Wrangler。
- **方式 B**：通过本机 Wrangler CLI 手动部署。

不要在 `wrangler.toml` 里写 `limits.cpu_ms`。那是付费版才能提高 CPU 的配置，免费版固定 10 ms。

## 方式 A：Cloudflare Dashboard 连接 GitHub 部署（Workers Builds）

### A1. 创建 D1、KV、R2 资源

在 Cloudflare 控制台提前创建以下 3 个资源，并记下 D1 与 KV 的 ID：

1. **存储和数据库 → D1 SQLite 数据库**：创建名为 `ange-panel` 的数据库，记下 `database_id`（免费版最多 10 个 D1 数据库）。
2. **存储和数据库 → Workers KV**：创建名为 `ange-panel-kv` 的命名空间，记下命名空间 `id`。
3. **存储和数据库 → R2 对象存储**：创建名为 `ange-panel-uploads` 的存储桶。

### A2. 连接仓库并配置构建参数

进入 **计算 → Workers 和 Pages → 创建应用程序 → Continue with GitHub**，选择本仓库并按如下要求配置：

- **项目名称**：默认即可（例如 `ange-panel`，需与下方构建命令里替换的 `name` 保持一致）。
- **构建变量**（展开「高级设置」添加，**必填**）：
  - `NODE_VERSION` = `22`
  - `SKIP_DEPENDENCY_INSTALL` = `true`（**必须设置**：仓库根目录是旧版前端工程，`pnpm-lock.yaml` 与 `package.json` 不一致；不跳过根目录自动安装会直接报 `ERR_PNPM_OUTDATED_LOCKFILE` 导致构建失败）
- **构建命令**（**不要**使用 Cloudflare 自动检测填入的 `pnpm run build`，否则会用旧前端覆盖 `dist/` 并删掉 `dist/_headers`）：

```bash
sed -i 's/^name = "ange-panel"/name = "<你的Worker名称>"/; s/00000000-0000-0000-0000-000000000000/<你的D1_DATABASE_ID>/g; s/00000000000000000000000000000000/<你的KV_NAMESPACE_ID>/g' wrangler.toml && pnpm --dir worker install --no-frozen-lockfile
```

> 这样仓库里的 `wrangler.toml` 可以一直保留全 `0` 占位符，无需把个人 D1/KV ID 提交到公开仓库。

- **部署命令**：

```bash
pnpm --dir worker exec wrangler deploy --config ../wrangler.toml
```

### A3. 配置运行时密钥（建议在首次访问面板前完成）

Worker 创建后，进入 **设置 → 运行时变量和密钥**，为生产环境添加加密密钥：

- `ADMIN_USERNAME`：管理员账号（例如 `admin`）
- `ADMIN_PASSWORD`：管理员密码
- `SESSION_SECRET`：可选，建议填写 32 字节随机十六进制字符串

> `ADMIN_USERNAME` 和 `ADMIN_PASSWORD` 必须成对设置，且需在首次 `/api/*` 请求初始化数据库前配置；否则会先创建默认账号 `admin` / `admin`。

### A4. 初始化数据库并验证登录

1. 推荐在 D1 数据库 `ange-panel` 的 **控制台** 中执行 `worker/migrations/0001_init.sql` 完成建表（新版 `worker/src/init.ts` 也已改为 `db.batch()` 自动建表兜底）。
2. 确认 Worker **设置 → 绑定** 中已关联 `DB`、`KV`、`BUCKET`，打开 `https://<你的Worker名称>.<子域>.workers.dev/` 登录验证。
3. 验证通过后，可在 Worker 的 **域** 页面绑定自定义域名。

---

## 方式 B：本地 Wrangler CLI 部署

### 1. 先准备这些

- Node.js 22。Wrangler 4 不支持 Node.js 16。
- pnpm。
- 一个 Cloudflare 账号（Workers 免费版）。
- 本仓库里的 Wrangler，不要用机器上全局安装的 Wrangler 3。

```bash
node --version
pnpm --dir worker install
pnpm --dir worker exec wrangler --version
```

最后一行应打印 `4.171.0`（`worker/package.json` 里是 `wrangler@^4.171.0`）。如果打印的是 3.x，说明用错了 Wrangler。

### 2. 登录

```bash
pnpm --dir worker exec wrangler login
```

浏览器里确认登录的是你要部署的那个账号。

### 3. 准备配置

仓库已内置含全 `0` 占位符的 `wrangler.toml`（供本地 `--dry-run` 使用）；如需重置可重新复制模板：

```bash
cp wrangler.toml.example wrangler.toml
```

模板里的 D1 `database_id` 和 KV `id` 全是 0，不能直接发布。**不要把真实 ID、密码或 API key 提交到公开仓库。**

### 4. 创建 D1、KV、R2，并把 id 填回去

```bash
pnpm --dir worker exec wrangler d1 create ange-panel
pnpm --dir worker exec wrangler kv namespace create ange-panel-kv
pnpm --dir worker exec wrangler r2 bucket create ange-panel-uploads
```

免费版账号最多 **10** 个 D1 数据库，不要多建。

打开 `wrangler.toml`，只改这两处：

- `database_id = "00000000-0000-0000-0000-000000000000"` 换成 `d1 create` 打印的 `database_id`。
- `id = "00000000000000000000000000000000"` 换成 `kv namespace create` 打印的 `id`。

R2 不用填 id。保持 `bucket_name = "ange-panel-uploads"`，和上面创建的桶名一致即可。

`database_name` 保持 `ange-panel`。后面的迁移和重置命令用的就是这个名字。

### 5. 执行迁移

Wrangler 4 的 D1 命令默认打到**本地**库。要对着你的账号执行，必须加 `--remote`：

```bash
pnpm --dir worker exec wrangler d1 migrations apply ange-panel --remote --config ../wrangler.toml
```

这会应用 `worker/migrations/0001_init.sql`。只想在本机看一眼时，把 `--remote` 换成 `--local`。

### 6. 设置密钥

每条 `wrangler secret put` 都会立刻发布一个新版本。可以先做完第 8 步的 dry-run，再回来执行这里。

```bash
pnpm --dir worker exec wrangler secret put ADMIN_USERNAME
pnpm --dir worker exec wrangler secret put ADMIN_PASSWORD
pnpm --dir worker exec wrangler secret put SESSION_SECRET
```

`ADMIN_USERNAME` 和 `ADMIN_PASSWORD` 必须成对设置。库里还没有用户时，用这一对创建管理员。

两个都不设置时，第一次有 API 请求会创建 `admin` / `admin`，并要求登录后改密码。再次初始化不会把已经改过的密码改回去。

`SESSION_SECRET` 可选。不设置也能登录。设置后，会话仍然是 `v2|{unix}|{bToken}`，另外用这个密钥做 HMAC。

邮件是可选的。不需要就跳过下面两条。任一未设置时，不会访问 `api.resend.com`：

```bash
pnpm --dir worker exec wrangler secret put RESEND_API_KEY
pnpm --dir worker exec wrangler secret put RESEND_FROM
```

### 7. 前端静态文件

直接用仓库根目录里已经提交的 `dist/`。部署读的就是这个目录。

不要为了部署去跑 `pnpm run build`。`src/` 里的 Vite 工程和当前界面不是同一套，构建可能用旧界面覆盖 `dist/`，并且丢掉 `dist/_headers`。`dist/_headers` 给静态文件补安全响应头。如果确实重新构建了，把 `dist/_headers` 放回去再部署。

`seed/` 不要打进 Worker。种子数据大约 26 MB，图标和上传文件走 R2。

### 8. 检查，然后发布

仍在仓库根目录：

```bash
pnpm --dir worker exec tsc --noEmit -p tsconfig.json
pnpm --dir worker test
WRANGLER_SEND_METRICS=false pnpm --dir worker exec wrangler deploy --dry-run --config ../wrangler.toml
```

`--dry-run` 只打包，不会发布。看输出里有这些即可：

- `Total Upload` 远小于 64 MiB（大约 200 KiB）
- 绑定有 `KV`、`DB`、`BUCKET`、`ASSETS`
- `run_worker_first` 仍是 `[ "/api/*", "/uploads/*" ]`，不要改成 `true`。`true` 会让每个静态文件都变成一次 Worker 请求

确认没问题后，由你自己执行：

```bash
pnpm --dir worker exec wrangler deploy --config ../wrangler.toml
```

发布成功后，Wrangler 会打印 Worker 的 URL。Workers 上不能在线升级二进制，`system/update/apply` 会固定失败。登录请求头是 `token`，不是 `Authorization`。

### 9. 发布后立刻改密码

打开上一步打印的 URL，登录。

如果用的是默认的 `admin` / `admin`，登录后马上改密码。`POST /api/user/getInfo` 里会带 `passwordChangeRequired: true`，直到改完。

## 10. 从旧版 Go 应用迁 bcrypt 账号

旧库如果是 bcrypt（`$2a$`、`$2b$`、`$2y$`），登录不会去算这个哈希。接口返回 **HTTP 200**，正文里 **`code` 为 `1008`**。密码列不会被改掉。

三重 MD5 的旧密码可以正常登录，登录成功后会升级成新的 PBKDF2，不需要这一节。

在本机生成一个新哈希。不要把明文密码写进仓库。把下面的「在这里写新密码」换成真正的新密码：

```bash
pnpm --dir worker exec node --experimental-strip-types --input-type=module -e "import { hashPassword } from './src/password.ts'; console.log(await hashPassword(process.argv[1]))" -- '在这里写新密码'
```

把打印出的整行（形如 `pbkdf2$sha256$10000$...`）贴进 SQL。整段 SQL 用双引号包住，哈希本身用单引号，避免 shell 把 `$` 吃掉。必须加 `--remote`，并且把 `token` 清掉，旧会话才会失效：

```bash
pnpm --dir worker exec wrangler d1 execute ange-panel --remote --config ../wrangler.toml --command "UPDATE user SET password = '这里粘贴 pbkdf2 哈希', token = '' WHERE username = 'admin';"
```

然后用新密码登录。用户名不是 `admin` 时，改 WHERE 里的用户名。

## 11. 出了问题先看这里

- **Cloudflare Git 构建报 `ERR_PNPM_OUTDATED_LOCKFILE`。** Cloudflare 默认在根目录执行了旧前端的 `pnpm install --frozen-lockfile`。在 Workers 构建变量中添加 `SKIP_DEPENDENCY_INSTALL=true` 并在构建命令使用 `pnpm --dir worker install --no-frozen-lockfile` 即可。
- **首次打开面板提示「数据库出错」（`code: 1200`）。** D1 数据库尚未完成建表（或旧版 `init.ts` 中 `DB.exec()` 在生产 D1 上不支持多行 DDL）。在 D1 控制台执行 `worker/migrations/0001_init.sql` 或运行 `pnpm --dir worker exec wrangler d1 migrations apply ange-panel --remote --config ../wrangler.toml` 后刷新即可。
- **还是全 0 的 id。** `wrangler.toml` 里的 `database_id` 或 KV `id` 仍是占位符。回到第 4 步（或方式 A 的构建命令），换成创建命令打印的值。
- **改了密码但线上没变。** 多半忘了 `--remote`。Wrangler 4 不加这个参数只改本机数据库。
- **Error 1102。** Worker 超出免费版 10 ms CPU。把 `worker/src/password.ts` 里的 `PBKDF2_ITERATIONS` 再调低，然后重新跑第 8 步的测试和 dry-run，再自己部署。
- **Error 1027。** 当天请求超过免费版 10 万次，UTC 午夜重置。静态页面本身不应计入这个数；不要把 `run_worker_first` 改回 `true`。
- **家里的网址抓不到图标。** Workers 版会拒绝回环、链路本地、元数据地址和 RFC1918 私网。Go 版故意保留私网，方便访问家里的 NAS。这里请改用公网图标。失败时是 HTTP 200、`code: -1`，不是 500。

## 附录：免费版限额和密码取舍

限额来自 [Workers Limits](https://developers.cloudflare.com/workers/platform/limits/) 和 [D1 Limits](https://developers.cloudflare.com/d1/platform/limits/)。路由数组的要求见 [Worker script routing](https://developers.cloudflare.com/workers/static-assets/routing/worker-script/)（Wrangler 4.20+）。Wrangler 4 和 3 的差别见 [从 v3 升级到 v4](https://developers.cloudflare.com/workers/wrangler/migration/update-v3-to-v4/)。

| 项目 | Workers Free |
| --- | --- |
| 每次 HTTP 请求的 CPU | 10 ms。等待 D1、KV、R2、`fetch` 的时间不算 |
| 请求数 | 100,000 / 天，UTC 午夜重置。超出是 Error 1027 |
| 子请求 | 50 / 请求。`fetch`、D1、KV、R2 都算 |
| D1 查询 | 50 / 请求。一次 `db.batch()` 只算 1 次 |
| 内存 | 128 MB |
| Worker 体积 | 64 MiB 未压缩。gzip 只是参考，不再是限额。2026-09-04 之前的 3 MB 压缩上限已经取消 |
| 启动时间 | 1 秒 |
| 静态资源 | 20,000 个文件，单个 25 MiB |
| D1 | 最多 10 个数据库，单个最大 500 MB |

新密码格式是 `pbkdf2$sha256$10000$<salt>$<hash>`，迭代次数写在哈希里。2026-12-06 在开发机上测了 8 次：10,000 次迭代中位数 1.64 ms，最大 1.82 ms。按边缘 CPU 最多慢 3 倍估计，大约 5 ms，留在 10 ms 以内。这比 OWASP 建议的 600,000 次弱很多。数据库被拷走时，离线破解更容易；在线猜测仍有登录限流。

bcrypt（`$2a$` / `$2b$` / `$2y$`）和迭代次数高于 10,000 的 PBKDF2 不会被计算。成本 10 的 bcrypt 在这台机器上单次比较大约 63–72 ms，算进去几乎一定会 1102。所以上面第 10 步是重置，不是在线升级。三重 MD5 仍然可以登录并升级。

只有 `/api/*` 和 `/uploads/*` 进入 Worker。`./dist` 里的页面和脚本由静态资源直接返回，不占那 10 万次请求。单次导入最多 1000 个分组和图标，单次最多删除 40 个账号、20 个文件。上传合计超过 24 MB、备份超过 8 MB 会拒绝。单张图片仍然最大 10 MB。
