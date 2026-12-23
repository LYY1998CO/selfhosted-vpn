# 使用指南（User Guide）

本文档面向普通用户，手把手带你用 **免费云 VPS + `vpn-desktop` 桌面端** 搭起自己的出口 VPN，替代第三方付费 VPN 订阅。

> 适用版本：`v0.2.0`（Windows 桌面端优先；macOS / Linux 用法相同）

---

## 一、开始前需要准备什么

1. **一台有公网 IP 的出口服务器（VPS）**
   - 如果希望长期 **\$0 月租**：推荐申请 **Oracle Cloud Always Free**（提供 2 台 1 GB 内存 AMD Micro + Arm Ampere A1 2 OCPU / 12 GB + 每月 10 TB 出站流量）。
   - 注意：Oracle 注册通常需要真实信用卡做身份验证，且 Arm 机型可能缺货；如果只用 1 GB 内存微实例，本项目服务端默认限制 `128m` 内存，完全够用。
   - 也可以用任意其他支持 Docker 的 Linux VPS（Ubuntu / Debian 推荐）。
2. **放行服务器防火墙端口**
   - 在云厂商控制台安全组 **和** VPS 系统防火墙中放行 TCP `443` 端口（或你自定义的端口）。
3. **下载 `vpn-desktop` 客户端**
   - 前往 [GitHub Releases](https://github.com/LYY1998CO/selfhosted-vpn/releases) 下载对应平台的可执行文件：
     - Windows：`vpn-desktop-0.2.0-windows-amd64.exe`
     - Linux：`vpn-desktop-0.2.0-linux-amd64` / `arm64`
     - macOS：`vpn-desktop-0.2.0-darwin-amd64` / `arm64`
4. **（可选）下载 `sing-box` 内核以启用“一键连接”**
   - 从 `SagerNet/sing-box` 官方 Release 下载对应平台的可执行文件，解压后把 `sing-box.exe`（Linux/macOS 为 `sing-box`）放到 **`vpn-desktop` 同一目录** 或系统 `PATH` 中。
   - 如果不放内核，你依然可以在桌面端里完成配置、管理用户，并导出 `vless://` 链接导入 `v2rayN`、`Shadowrocket`、`NekoBox` 等第三方客户端使用。

---

## 二、快速上手（5 步完成）

### 第 1 步：启动桌面端
双击运行 `vpn-desktop-0.2.0-windows-amd64.exe`（Linux/macOS 在终端执行 `./vpn-desktop`）。
- 首次启动会自动在同级目录生成 `config.local.json`（含随机生成的 **VLESS + Reality X25519 密钥对** 和默认用户 `default`）。
- 程序会自动打开浏览器控制台：`http://127.0.0.1:17890`。

> 请妥善保管 `config.local.json`（包含私钥与用户 UUID），不要提交到公开仓库或发给他人。

### 第 2 步：填写你的 VPS 信息并导出服务端配置
1. 切换到左侧 **「🖥️ 服务端配置」**。
2. 填写：
   - **VPS 公网 IP / 域名**：你的服务器公网地址
   - **监听端口**：默认 `443`
   - **Reality SNI 域名**：默认 `www.cloudflare.com`（无需自己买域名或申请 SSL 证书）
3. 点击 **「保存服务端设置」**。
4. 点击 **「下载 sing-box-server.json」**。

### 第 3 步：在 VPS 上部署服务端
将本仓库的 `deploy/` 目录和刚才下载的 `sing-box-server.json` 上传到 VPS（确保服务器已安装 Docker 和 Docker Compose），然后执行：

```bash
chmod +x deploy/install.sh
./deploy/install.sh deploy/sing-box-server.json
```

看到容器状态为 `Up` 即表示服务端已启动。

### 第 4 步：添加多设备用户（可选）
1. 切换到 **「👥 用户与订阅」**。
2. 为每台设备单独创建一个用户名（例如 `windows-pc`、`android-phone`），点击 **「+ 添加用户」**。
3. 每个用户会分配独立 UUID；如果某台设备丢失，直接点击 **「吊销」**，重新导出并重启服务端容器即可使其失效。

### 第 5 步：连接使用
* **方式 A（在 `vpn-desktop` 内直接一键连接）**
  1. 回到 **「⚡ 连接」** 页面。
  2. 选择用户、代理模式（**本地混合代理 `10808`** 或 **系统级 TUN 接管**）和端口。
  3. 点击大圆按钮 **「点击连接」**。
* **方式 B（导入手机/其他客户端）**
  - 在 **「👥 用户与订阅」** 中点击对应用户的 **「复制 URI」**，直接粘贴到支持 `vless://` + Reality 的客户端（如 `sing-box`、`v2rayN`、`Shadowrocket`、`NekoBox`）中即可。

---

## 三、分流规则配置说明

在 **「🔀 分流规则」** 页面可以自定义流量走向：
- **默认路由策略**：
  - `proxy`（默认）：所有流量走 VPS 出口，仅命中「直连网段」的流量绕过（默认已绕过 `10.0.0.0/8`、`172.16.0.0/12`、`192.168.0.0/16` 局域网地址）。
  - `direct`：所有流量直连，仅命中「走出口域名/网段」的流量经过 VPS。
- 修改并保存后，如果当前处于连接状态，**断开重连一次** 即可生效。

---

## 四、常见问题排查（FAQ）

| 现象 | 可能原因与解决方法 |
| :--- | :--- |
| 桌面端提示「未找到 sing-box 内核」 | 下载 `sing-box.exe` 放在 `vpn-desktop.exe` 同级目录，或加入系统 `PATH` 后重启应用。 |
| 端口 `17890` 被占用 | 程序会自动切换到一个空闲本地端口，查看启动终端打印的实际 `http://127.0.0.1:<端口>` 地址。 |
| 客户端连上但打不开网页 | 1. 检查云安全组 + 系统防火墙是否放行 `443/tcp`；<br>2. 确认 VPS 上 `docker compose ps` 状态为 `Up`；<br>3. 查看「📄 运行日志」中的报错信息。 |
| 选择 TUN 模式启动失败 | Windows/Linux/macOS 开启虚拟网卡通常需要**管理员 / root 权限**；如无权限，请改用「本地混合代理 (SOCKS5 / HTTP)」。 |
| 修改用户或重新生成密钥后连不上 | 服务端配置不会自动热更新，请重新下载 `sing-box-server.json` 覆盖 VPS 上文件并执行 `./deploy/install.sh` 重启容器。 |
