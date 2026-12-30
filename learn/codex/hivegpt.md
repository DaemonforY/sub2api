---
title: 接入 HiveGPT
description: 在 HiveGPT 创建 OpenAI 类分组的 Key，用「使用密钥」弹窗生成 config.toml、auth.json 和模型目录，让 Codex CLI、IDE 扩展和桌面端都走 HiveGPT 调用 gpt-6.1-sol。
---

# 接入 HiveGPT

这是本站推荐的接入方式：Codex 本身照常安装，模型调用改走 [HiveGPT](https://hivegpt.cn) 的接口。配好之后，CLI、IDE 扩展、桌面端用的是同一份配置，默认模型是 `gpt-6.1-sol`。

## 最快：一键安装

不想手动改文件的话，用「使用密钥」弹窗最上面的 **「一键安装」**：Windows 打开 PowerShell、Mac 打开「终端」，粘贴一行命令。它会从国内镜像装好 Codex（没有 Node.js 也会一起装），写好下面这些配置和模型目录；已经用 ChatGPT 账号登录过、或配过 DeepSeek 的也没关系，原配置会先备份，可以一键恢复。步骤见 [一键安装 Claude Code 和 Codex](/connect/one-click)。

一键安装写入的是 API Key 模式的配置（Key 写在 `config.toml` 的 `experimental_bearer_token`，不改 `auth.json`）。下面是手动配置的完整步骤，想弄清楚每一项是干什么的，或者想自己控制配置，就接着往下看。

## 手动配置

整个过程大约五分钟，核心是让 HiveGPT 的「使用密钥」弹窗替你生成配置文件，你只负责把内容放到正确的位置。还没装 Codex 的话，先看 [安装与登录](/codex/install)。

## 为什么用 HiveGPT

- **国内网络可以直接访问**，不需要额外的网络工具。
- **不需要海外账号和海外支付方式**，在 HiveGPT 充值后按实际用量从余额扣费，用量明细在「使用记录」里可查。
- **接口兼容 Codex 使用的 Responses API**，Codex 的读写文件、运行命令、审查代码、压缩上下文等功能都能正常使用。

需要说明的是：通过 HiveGPT 调用和用 ChatGPT 账号登录是两种计费方式，ChatGPT 套餐里的 Codex 额度不会用在这里。具体价格以 HiveGPT 站内显示为准。

## 第一步：创建 Key

1. 登录 [HiveGPT](https://hivegpt.cn)，打开左侧「API 密钥」页，点「创建密钥」。
2. **分组**必须选 OpenAI 类的分组，例如「GPT-按量」。Codex 只能调用这类分组下的模型，选错分组是「模型不可用」最常见的原因。
   买了订阅也不用换 Key：同一个 Key 会先用订阅额度，用完或到期后自动从余额扣费；订阅和按量怎么选，见 [价格页](https://hivegpt.cn/pricing)。
3. 名称随意，建议写清用途，比如「codex-笔记本」。以后哪台设备丢了，可以单独删除对应的 Key。

## 第二步：打开「使用密钥」弹窗

在 Key 列表里找到刚建的 Key，点「使用密钥」。弹窗里依次选择：

1. **客户端**：选「Codex CLI」。IDE 扩展和桌面端也用这一份配置，不用另外找选项。另一个「Codex CLI (WebSocket)」会额外开启 WebSocket 传输，一般用户选普通的「Codex CLI」即可。
2. **认证方式**：两个选项，区别见下表。
3. **系统**：「macOS / Linux」或「Windows」，决定生成的路径写法。

| 认证方式 | 生成的文件 | Key 存在哪 | 适合 |
|---|---|---|---|
| API Key 模式（默认，推荐） | 只有 `config.toml` | `config.toml` 里的 `experimental_bearer_token` | 大多数人；和控制台「三步开始使用」下载的是同一份配置，图片生成可用，也不影响 ChatGPT 登录 |
| 兼容模式 | `config.toml` + `auth.json` | `auth.json` 的 `OPENAI_API_KEY` 字段 | 旧版 Codex |

::: warning API Key 模式需要彻底重启
选 API Key 模式并保存配置后，要**完全退出** Codex 桌面端或 CLI 再重新打开，然后新建一个任务（会话），客户端才会重新注册工具。只是开个新会话不够。
:::

## 第三步：获取模型目录（可选）

不下载也能启动 Codex，想跳过就直接看第四步。

弹窗里有一块「Codex 模型目录」。点「获取目录」，它会用当前 Key 拉取你这个分组下可用的模型列表，显示「已获取 N 个模型」后点「下载目录」，得到一个 `codex-models.json`。

把它保存到：

- macOS / Linux：`~/.codex/codex-models.json`
- Windows：`%USERPROFILE%\.codex\codex-models.json`

这个文件告诉 Codex 每个模型的名字、上下文窗口、支持哪些推理强度等信息，`/model` 里的列表就来自它。文件里只有模型元数据，没有 Key。

::: tip 先获取目录，再复制配置
获取目录后，弹窗生成的 `config.toml` 会根据目录里默认模型的档位自动补上 `model_reasoning_effort`；点了「下载目录」后，还会加上引用目录文件的 `model_catalog_json`。所以顺序是：先获取并下载目录，再复制下一步的配置。没有下载文件就不要手动加 `model_catalog_json`，指向的文件不存在时 Codex 会打不开。
:::

## 第四步：写入 config.toml

先确保配置目录存在：

```bash
mkdir -p ~/.codex
```

Windows 按 `Win + R`，输入 `%USERPROFILE%\.codex` 回车；提示找不到就先手动建这个文件夹。

然后按弹窗内容创建或修改文件。生成的 `config.toml` 大致如下（**仅作示意，以弹窗里的内容为准**，地址和模型都由弹窗填好）：

```toml
model_provider = "OpenAI"
model = "gpt-6.1-sol"
review_model = "gpt-6.1-sol"
model_reasoning_effort = "medium"   # 获取目录后才会出现，档位以弹窗为准
model_catalog_json = "codex-models.json"   # 下载目录后才会出现
disable_response_storage = true
network_access = "enabled"
windows_wsl_setup_acknowledged = true

[model_providers.OpenAI]
name = "HiveGPT"
base_url = "https://hivegpt.cn"
wire_api = "responses"
requires_openai_auth = false
experimental_bearer_token = "你的 HiveGPT Key"
http_headers = { "x-openai-actor-authorization" = "local-image-extension" }

[features]
goals = true
```

选了兼容模式的话，Key 不写在 `config.toml` 里，而是放在 `auth.json`，它只有一项：

```json
{
  "OPENAI_API_KEY": "你的 HiveGPT Key"
}
```

几个关键字段的含义：

| 字段 | 作用 |
|---|---|
| `model_provider = "OpenAI"` | 使用下面 `[model_providers.OpenAI]` 这一段定义的提供方。注意大写的 `OpenAI` 是自定义名字，和 Codex 内置的小写 `openai` 不是一回事 |
| `base_url` | HiveGPT 的接口地址 |
| `wire_api = "responses"` | 使用 Responses API。新版 Codex 只支持这一种 |
| `experimental_bearer_token` | 你的 Key（API Key 模式） |
| `requires_openai_auth` | `false`：不需要 ChatGPT 登录；兼容模式下是 `true`，从 `auth.json` 读取 Key |
| `model_catalog_json` | 指向上一步下载的模型目录 |
| `review_model` | `/review` 代码审查使用的模型 |

::: warning 已有 config.toml 时怎么合并
弹窗提示「请确保以下内容位于 config.toml 文件的开头部分」。原因是 TOML 里，写在某个 `[表名]` 之后的键都属于那张表，把 `model = ...` 这类顶层键贴到文件末尾，会被当成上一张表的字段而失效。正确做法：

1. 先备份：`cp ~/.codex/config.toml ~/.codex/config.toml.bak`
2. 把弹窗里 `[model_providers.OpenAI]` 之前的顶层键放到文件最开头，删掉原文件里同名的旧键（比如旧的 `model`、`model_provider`）。
3. `[model_providers.OpenAI]` 和 `[features]` 两段放在后面；原文件已有 `[features]` 的话，把 `goals = true` 合并进去，不要出现两个同名表。
4. 原有的 `[mcp_servers.*]`、`[projects.*]` 等配置保持不动。
:::

弹窗生成的 `disable_response_storage`、`network_access`、`windows_wsl_setup_acknowledged` 是为兼容不同版本保留的字段，新版 Codex 会忽略不认识的键，不影响使用。只有在你主动用 `--strict-config` 启动时，才会因为这些键报错。

## 第五步：启动验证

进入任意一个项目文件夹（或新建一个空文件夹）启动：

```bash
mkdir -p ~/codex-hello && cd ~/codex-hello
codex
```

第一次在这个目录启动会问是否信任该文件夹，选信任并继续。然后先问一个不改文件的问题：

```text
用两句话介绍你能在这个文件夹里帮我做什么。
```

能正常回复，就说明 Codex 已经通过 HiveGPT 调用到模型。再做两个检查：

- 输入 `/status`，确认模型是 `gpt-6.1-sol`、提供方是 OpenAI（即 HiveGPT 地址）。
- 输入 `/model`，能看到模型目录里的模型和推理强度选项。

到 HiveGPT 的「使用记录」里，应该能看到刚才这次调用。

## 在 IDE 扩展和桌面端使用

不需要额外配置。IDE 扩展和 ChatGPT 桌面端里的 Codex 都读取同一个 `~/.codex/config.toml`，打开后就会使用 HiveGPT。如果它们之前已经打开着，改完配置后完全退出再打开一次；用 API Key 模式的话，记得按前面的提示彻底重启并新建任务。

## 和 ChatGPT 登录并存

有的人既有 ChatGPT 套餐，又想用 HiveGPT 按量补充。兼容模式下 HiveGPT 的 Key 和 ChatGPT 登录凭据都写在 `auth.json` 里，互相覆盖，频繁切换不方便。推荐用**配置档（profile）**把两套设置分开：主配置保持 ChatGPT 登录，HiveGPT 单独放一个文件。

新版 Codex 的配置档是一个独立文件 `~/.codex/名字.config.toml`，用 `-p 名字` 启动时叠加在主配置之上。创建 `~/.codex/hivegpt.config.toml`：

```toml
model_provider = "hivegpt"
model = "gpt-6.1-sol"
review_model = "gpt-6.1-sol"
model_catalog_json = "~/.codex/codex-models.json"

[model_providers.hivegpt]
name = "HiveGPT"
base_url = "https://hivegpt.cn/v1"
wire_api = "responses"
env_key = "HIVEGPT_API_KEY"   # 从环境变量读取 Key，不写进文件
```

使用时：

```bash
export HIVEGPT_API_KEY="你的 HiveGPT Key"   # 可以写进 ~/.zshrc
codex -p hivegpt                             # 走 HiveGPT
codex                                        # 走 ChatGPT 登录
```

::: warning 旧写法已经不支持
早期教程里在 config.toml 中写 `[profiles.xxx]` 表和顶层 `profile = "xxx"` 的做法，新版本不再支持：顶层 `profile = ...` 会直接报错，要改成上面这种独立文件。更多用法见 [高级配置](/codex/config-advanced)。
:::

另一种更彻底的隔离办法是给 HiveGPT 单独一个配置目录：`CODEX_HOME=~/.codex-hivegpt codex`，两套配置、登录、会话完全分开。缺点是 IDE 扩展和桌面端默认只读 `~/.codex`。

## 常见报错

| 现象 | 常见原因 | 处理 |
|---|---|---|
| 401 Unauthorized | Key 复制不完整、多了空格，或 Key 已被删除 | 重新从弹窗复制；兼容模式下确认 `auth.json` 是合法 JSON |
| 「无法加载 ChatGPT 配置」「系统找不到指定的路径 (os error 3)」 | `config.toml` 里的 `model_catalog_json` 指向的文件不存在，或写成了 Codex 不认识的 `%userprofile%` 路径 | 删掉 `model_catalog_json` 这一行，保存后重新打开 Codex |
| 充值或买订阅后不知道要不要改配置 | 不用改 | 原来的 Key 和配置继续用；配置坏了就到控制台点「重新配置」下载一份新的 |
| 403 Forbidden | Key 被禁用、设置了 IP 白名单而当前 IP 不在其中 | 到「API 密钥」页检查 Key 状态和限制 |
| 模型不可用 / model not found | Key 的分组不是 OpenAI 类；`model` 写了分组里没有的模型 | 换 OpenAI 类分组的 Key；用 `/model` 从目录里选 |
| 提示余额或额度不足 | 账户余额用完 | 在 HiveGPT 充值后重试 |
| 仍然弹出 ChatGPT 登录界面 | 顶层 `model_provider` 没生效，通常是被放到了某个表后面 | 把顶层键挪到文件开头 |
| `wire_api = "chat"` 相关报错 | 用了旧教程的配置 | 改成 `wire_api = "responses"` |

更多问题见 [常见问题排查](/codex/troubleshooting)。也可以运行 `codex doctor` 让它检查配置和连接。

## Key 安全

- `auth.json` 和 API Key 模式下的 `config.toml` 都含有明文 Key，只放在用户目录下，**不要复制进项目文件夹，不要提交到 Git**。
- 不要把 Key 贴进给 Codex 的消息、截图或公开的聊天记录里。
- 每台设备、每个用途单独建 Key；怀疑泄露就到「API 密钥」页删除，新建一个并重新生成配置。
- 团队共用机器时，考虑用 `env_key` 从环境变量读取，或者用各自的 `CODEX_HOME`。

## 小结

- 在 HiveGPT 用 OpenAI 类分组（如「GPT-按量」）创建 Key，点「使用密钥」选「Codex CLI」。
- 把弹窗里的 `config.toml` 放到 `~/.codex`；想要完整模型列表，就先下载 `codex-models.json` 再复制配置。
- 顶层配置放在 config.toml 开头；`wire_api` 只能是 `responses`。
- 同一份配置在 CLI、IDE 扩展、桌面端通用；要和 ChatGPT 登录并存，用 `hivegpt.config.toml` 配置档加 `codex -p hivegpt`。

下一步：[第一个任务](/codex/first-task)，或者跟着 [C 路线](/c/) 用 Codex 做一个完整项目。
