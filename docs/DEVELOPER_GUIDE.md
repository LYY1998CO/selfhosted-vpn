# 开发者指南（Developer Guide）

本文档面向参与开发、二次定制或移植多平台客户端（macOS / Linux / Android / Wails 原生窗口）的开发者。

---

## 一、架构总览

本项目采用 **“控制面（Go）与数据面（`sing-box`）分离 + 前后端解耦”** 设计，所有业务逻辑集中在 `internal/app` 中，确保桌面端、CLI 与未来移动端共用同一套核心模型与配置渲染逻辑。

```text
┌─────────────────────────────┐      ┌──────────────────────────┐
│  cmd/vpn-desktop (GUI)      │      │  cmd/vpnctl (Headless)   │
│  internal/server (REST API  │      │  自动化 / 服务端脚本      │
│  + go:embed web/index.html) │      └────────────┬─────────────┘
└──────────────┬──────────────┘                   │
               ▼                                  ▼
      ┌──────────────────────────────────────────────────┐
      │   internal/app (Service, 进程生命周期, 日志环缓冲) │
      │   internal/control (X25519 密钥, UUID, CRUD, IO) │
      │   internal/config (DeploymentConfig 模型与校验)   │
      └────────────────────────┬─────────────────────────┘
                               ▼
              ┌─────────────────────────────────┐
              │ internal/dataplane.Adapter 接口 │
              └────────────────┬────────────────┘
                               ▼
              ┌─────────────────────────────────┐
              │ internal/dataplane/singbox      │
              │ (VLESS+Reality JSON & URI 导出) │
              └─────────────────────────────────┘
```

### 目录职责
| 目录 | 职责 |
| :--- | :--- |
| `cmd/vpn-desktop/` | 桌面端入口：启动 `127.0.0.1` HTTP 服务并自动打开浏览器窗口 |
| `cmd/vpnctl/` | 无头命令行入口：适合服务器、脚本、CI 调用 |
| `internal/config/` | 声明式配置结构与严格校验（`RealityConfig`、`RoutingRules`、`User`） |
| `internal/control/` | `crypto/ecdh` X25519 密钥生成、`short_id`、UUIDv4、用户增删改查、`0600` 文件读写 |
| `internal/dataplane/` | 可插拔数据面接口 `Adapter`（`RenderServer` / `RenderClient` / `ExportURI`） |
| `internal/dataplane/singbox/` | 默认 `sing-box` 适配器实现 |
| `internal/app/` | 线程安全的核心服务层：状态管理、`sing-box` 子进程启停、日志缓冲 |
| `internal/server/` | 本地 REST API 及 `go:embed` 内嵌的单页前端 (`web/index.html`) |
| `deploy/` | Docker Compose 部署模板与 `install.sh` 脚本 |
| `clients/windows/` | Windows 使用与多端演进说明 |

---

## 二、本地开发与构建

### 环境要求
- Go **1.24+**（核心目前**零外部依赖**，仅使用标准库）
- （可选）`sing-box` 可执行文件，用于本地端到端连通测试

### 常用命令
```bash
# 运行全部单元测试
make test

# 静态检查
make vet

# 编译当前平台二进制到 bin/ (vpnctl + vpn-desktop)
make build

# 启动桌面端（无头模式不自动弹窗）
./bin/vpn-desktop --no-open --addr 127.0.0.1:17890 --config config.local.json

# 交叉编译 5 个平台发版产物到 dist/ 并生成 checksums.txt
make release VERSION=0.2.0
```

---

## 三、本地 REST API 参考

所有接口默认仅监听 `127.0.0.1:17890`，供内嵌 UI 或未来的原生壳（Wails / Flutter / Android）调用：

| 方法 | 路径 | 说明 |
| :--- | :--- | :--- |
| `GET` | `/api/status` | 获取连接状态、运行模式、端口、内核检测结果 |
| `POST` | `/api/connect` | 启动本地 `sing-box`（请求体：`user`, `listen_port`, `enable_tun`） |
| `POST` | `/api/disconnect` | 停止本地 `sing-box` 进程 |
| `GET` | `/api/config` | 获取服务端摘要信息（含 Reality 公钥，**不暴露私钥**） |
| `POST` | `/api/config` | 更新 VPS 地址/端口/SNI/日志级别，或 `regen_keys: true` 重生成密钥对 |
| `GET` | `/api/routing` | 获取分流规则 |
| `PUT` | `/api/routing` | 更新并持久化分流规则 |
| `GET` | `/api/users` | 获取用户列表 |
| `POST` | `/api/users` | 新增用户（请求体：`{"name": "device-1"}`） |
| `DELETE` | `/api/users/{name}` | 吊销用户（保护：不允许删除最后一个用户） |
| `GET` | `/api/users/{name}/uri` | 导出标准 `vless://` 分享链接 |
| `GET` | `/api/users/{name}/client-config` | 下载客户端 `sing-box` JSON（支持 `?tun=true&port=10808`） |
| `GET` | `/api/server-config` | 下载服务端 `sing-box-server.json` |
| `GET` | `/api/logs` | 获取近期内存日志（最多 200 条） |
| `DELETE` | `/api/logs` | 清空日志缓冲 |

---

## 四、扩展指南

### 1. 新增其他数据面（例如 `Xray` 或 `WireGuard`）
1. 在 `internal/dataplane/<name>/` 下实现 `dataplane.Adapter` 接口：
   ```go
   type Adapter interface {
       Name() string
       RenderServer(cfg *config.DeploymentConfig) ([]byte, error)
       RenderClient(cfg *config.DeploymentConfig, userName string, opts ClientOptions) ([]byte, error)
       ExportURI(cfg *config.DeploymentConfig, userName string) (string, error)
   }
   ```
2. 添加对应单元测试，覆盖服务端/客户端配置渲染与异常分支。
3. 在 `internal/app` 与 CLI 中根据配置字段选择对应适配器即可。

### 2. 封装原生桌面窗口（Wails）
- 可直接复用 `internal/app.Service` 暴露给 Wails Bindings，前端继续使用 `internal/server/web/index.html`（只需把 `fetch('/api/...')` 替换为 Wails 调用即可获得无浏览器边框的原生窗口 + 系统托盘）。

### 3. 扩展 Android 客户端
- Android 无法由普通进程直接创建全局 TUN 网卡，必须使用系统 `VpnService`。
- 推荐做法：使用 `gomobile` 打包 `sing-box` `libbox`（或复用本项目的配置生成逻辑导出 JSON），由极薄的 Kotlin `VpnService` 壳加载配置并托管隧道生命周期。

---

## 五、CI 与发版流程

仓库已配置 `.github/workflows/ci.yml`：
- 每次推送 `main` 或发起 PR 会自动执行：`go vet ./...` → `go test -v ./...` → `go build ./...`。
- 每次推送形如 `v*` 的标签时，会自动执行 `make release VERSION=<tag>` 并创建 **GitHub Release** 上传全部 10 个平台二进制及 `checksums.txt`：

```bash
git tag -a v0.2.1 -m "Release v0.2.1"
git push origin main --tags
```
