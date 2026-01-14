# 🎲 Feishu Dice Bot (Go)

> **🤖 你的飞书（国际版：Lark）TRPG 掷骰机器人。轻量、全能、纯粹。**

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go)
![Podman](https://img.shields.io/badge/Deploy-Podman_Quadlet-892CA0?style=flat-square&logo=podman)

不再需要繁琐的网页工具。直接在飞书群聊中，用最硬核的方式决定命运。
基于 **Go** 编写，通过 **WebSocket** 连接，无需公网 IP、域名、备案，部署即用。

---

## ✨ Features (功能特性)

支持复杂的掷骰表达式，满足 D&D、CoC、FATE、DLE 等主流规则需求。

| 玩法 | 指令示例 | 说明 |
| :--- | :--- | :--- |
| **基础掷骰** | `d20` | 经典的 20 面骰 |
| **多骰累加** | `3d6` | 投掷 3 个 6 面骰并求和 |
| **优势/劣势** | `4d6^3` / `2d20v` | `^n` 取最大 n 个，`vn` 取最小 n 个 (n 省略时默认为 1) |
| **混合运算** | `2d10 + 1d6 + 5` | 武器伤害计算？没问题 |
| **FATE/Fudge**| `4dF` | **New!** 支持 FATE 系统 (`+`, `-`, `_`) |

## 🚀 Quick Start (极速上手)

### 1. 准备飞书机器人

前往 [飞书开放平台](https://open.feishu.cn/) 创建一个企业自建应用：

1.  **权限开启**:
    *   `im:message.group_at_msg:readonly` (获取群聊消息)
    *   `im:message.p2p_msg:readonly` (获取私聊消息)
    *   `im:message:send_as_bot` (发送消息)
2.  **获取凭证**: 拿到 `App ID` 和 `App Secret`。

### 2. 本地运行 (Dev Mode)

适合开发者或想尝鲜的用户。

```bash
# 1. 克隆项目
git clone https://github.com/nirvam/feishu-dice-bot-go.git
cd feishu-dice-bot-go

# 2. 配置环境变量
cp .env.example .env
# 编辑 .env 填入你的 APP_ID 和 APP_SECRET

# 3. 启动！
go run .
```

---

## 🛠 Deployment (生产级部署)

推荐使用 **Podman** + **Quadlet**。无需 Docker Daemon，无需 Root 权限。

> 优雅，真是太优雅了！

### 方式 A: 标准 Docker/Podman 命令

```bash
# 1. 构建镜像
podman build -t feishu-dice-bot .

# 2. 运行容器
podman run -d --name my-dice-bot \
  --env-file .env \
  --restart always \
  feishu-dice-bot
```

### 方式 B: The "Quadlet" Way (推荐 Linux 玩家) ✨

将容器作为 Systemd 服务管理，配置即代码。

1.  **构建镜像 (必选)**:
    Quadlet 配置依赖本地镜像 `localhost/feishu-dice-bot:latest`。
    ```bash
    podman build -t feishu-dice-bot .
    ```

2.  **准备配置目录**:
    ```bash
    mkdir -p ~/.config/containers/systemd
    mkdir -p ~/.config/feishu-dice-bot
    ```

3.  **放置配置文件**:
    *   将 `.env` 放入 `~/.config/feishu-dice-bot/env`（`feishu-dice-bot.container` 默认读取的路径）
    *   将 `feishu-dice-bot.container` 放入 `~/.config/containers/systemd/`

4.  **激活服务**:
    ```bash
    systemctl --user daemon-reload
    systemctl --user start feishu-dice-bot
    systemctl --user status feishu-dice-bot

    # （可选）允许用户登出后服务仍保持运行
    sudo loginctl enable-linger $YOUR_USER
    ```

    *搞定。现在你的机器人已经是一个标准的 Systemd 服务了。*

## 📝 Dice 指令速查

在飞书群里 **@*机器人名称* *指令***（需要先将机器人添加至群中）或直接 **私聊** 发送指令：

*   `3d6` -> 掷 3 个 6 面骰。
*   `4d6^3` -> 掷 4 个 6 面骰，取**最大**的 3 个求和 (D&D 属性生成)。
*   `2d20v` -> 掷 2 个 20 面骰，取**最小**的一个 (劣势投掷，默认为 v1)。
*   `1d100` -> COC 跑团必备。
*   `1d20+1-2d6^` -> 掷 1 个 20 面骰，加上 1 点，减去 2 个 6 面骰取最大（魔王之影【SotDL】带 +1 属性调整值和 2 阻挠的检定）。
*   `4dF + 1` -> FATE 跑团专用，输出如 `([+ - _ +] + 1) = 2`。

> 📚 详细的规则定义请参考: [EBNF 文档 (中文)](README_EBNF_CN.md) | [EBNF Docs (English)](README_EBNF.md)

## ☕ Buy me a coffee

如果这个项目对你有帮助，欢迎请作者喝一杯咖啡！

| Platform | Link |
| :--- | :--- |
| **Ko-Fi** | [☕ Ko-Fi](https://ko-fi.com/nirvam) |
| **Buy me a coffee** | [☕ Buy me a coffee](https://www.buymeacoffee.com/nirvam) |
| **BTC** | `bc1qfu9l9en5f97m80jkw6w909qjeha7j06f79vvtf` |

## 🤝 Contributing

1.  Fork it
2.  Create your feature branch (`git checkout -b feature/cool-new-dice`)
3.  Commit your changes (`git commit -m 'feat: Add Cthulhu summoning ritual'`)
4.  Push to the branch (`git push origin feature/cool-new-dice`)
5.  Open a Pull Request

