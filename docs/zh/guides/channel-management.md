# 渠道配置指南

本指南介绍如何在 AxonHub 中配置 AI 服务提供商（如 OpenAI、Anthropic、DeepSeek 等）。

## 什么是渠道？

**渠道**是 AxonHub 连接 AI 提供商的通道。你可以把渠道理解为"供应商连接线"——每个渠道对应一个 AI 服务商（如 OpenAI、Claude、DeepSeek）。

通过渠道，你可以：
- 同时连接多个 AI 服务商
- 设置模型名称转换规则
- 启用或暂停某个服务商
- 配置多个 API Key 实现负载均衡

## 渠道模型映射在请求流程中的位置

渠道模型映射是三层流水线中的**最后一步**。完整说明请参阅 [请求处理流程](../getting-started/request-processing.md#核心概念三层模型设置)。

简单来说：**API Key Profile 改模型名 → 模型关联选渠道 → 渠道改模型名 → 发给上游**

## 创建渠道

### 基本步骤

1. 进入 AxonHub 管理界面 → **渠道管理**
2. 点击 **新建渠道**
3. 填写基本信息：
   - **名称**：给渠道起个名字（如"OpenAI 主账号"、"DeepSeek 国内"）
   - **类型**：选择服务商类型（OpenAI、Anthropic、DeepSeek 等）
   - **Base URL**：API 地址（一般使用默认值即可）
   - **API Key**：服务商提供的密钥

默认模型列表跟随上游；仍可拉取或手动添加其他受支持模型。默认列表更新不会改变已有渠道保存的模型。

### 配置示例

**OpenAI 渠道：**

| 字段 | 值 |
|------|-----|
| 名称 | OpenAI 主账号 |
| 类型 | openai |
| Base URL | https://api.openai.com/v1 |
| API Key | sk-your-openai-key |
| 支持模型 | gpt-4o, gpt-4o-mini, gpt-5 |

**DeepSeek 渠道：**

| 字段 | 值 |
|------|-----|
| 名称 | DeepSeek 国内 |
| 类型 | deepseek |
| Base URL | https://api.deepseek.com/v1 |
| API Key | sk-your-deepseek-key |
| 支持模型 | deepseek-chat, deepseek-reasoner |

## 配置多个 API Key

多个 API Key 可以配置到同一个渠道中，按所选策略分配请求。

在渠道编辑界面的 **API Key** 区域，逐行添加多个 Key 即可，例如：
- `sk-key-1`
- `sk-key-2`
- `sk-key-3`

### Key 选择策略

请求日志的 Key 列与执行详情优先显示请求执行时记录的别名；没有别名时显示 `keyN`，详情仍显示安全尾号。需要渠道编辑权限才能查看这些身份信息。历史记录没有别名快照时不会按当前 Key 顺序反查，因此后来新增或修改别名不会改写旧记录。

渠道编辑页使用一个策略选择器，配置字段为 `settings.apiKeyStrategy`：

| 策略 | 行为 |
|---|---|
| `sticky`（默认） | 同一 Trace 尽量保持同一 Key；无 Trace 时随机选择 |
| `weighted_sticky` | 按权重分配新 Trace，并保持粘性；无 Trace 时按权重随机 |
| `failover` | 优先最高权重的可用 Key，同权重按 Trace 或随机选择；高权重 Key 恢复后优先使用 |
| `random` | 每次均匀随机选择，不保持 Trace 粘性 |
| `round_robin` | 按列表顺序，每调用 N 次换下一把，失败也计数 |
| `round_robin_success` | 每成功 N 次换下一把，失败不计数 |
| `priority` | 优先列表中第一把可用 Key；前序 Key 恢复后优先使用 |
| `fixed` | 保持当前 Key，禁用或删除后向后切换；前序 Key 恢复不抢回 |

轮询次数由 `settings.apiKeyRoundRobinSwitchAfter` 配置，最小为 1。权重只影响 `weighted_sticky` 和 `failover`。上游粘性、轮询、成功轮询和固定策略的状态跨渠道缓存重载保留，但不跨服务重启。

按上游字段契约，只读取和保存 `settings.apiKeyStrategy`。旧 `settings.apiKeySelectionStrategy` API 字段已删除；旧数据库和备份 JSON 中的同名字段直接忽略，不自动迁移。没有统一字段的渠道使用 `sticky`。旧渠道如需继续使用加权粘性或故障转移，请重新选择策略并保存；API 调用方需改用 `apiKeyStrategy`。所有策略共用结构化 Key、禁用过滤及请求内失败 Key 排除；固定/成功轮询的临时替补不改变其持久到下次请求的游标。

从渠道编辑器切换到模型别名设置时，未保存的 Key 别名、权重及**按 Key 重试**修改都会触发丢弃确认。取消后保留编辑；确认后丢弃，再次打开编辑器时恢复渠道已保存的值。

### 按 Key 重试

渠道的 **单渠道重试次数** 留空时继承全局次数，0 表示不进行普通同渠道重试。首次调用不计入重试次数：5 把可用 Key 需要至少 4 次重试，才有机会逐一尝试。关闭 **按 Key 重试** 且预算不足时，页面会提示可能遗漏部分 Key；读取不到全局设置时会说明无法计算，不猜测次数。

**按 Key 重试**（`settings.retryPerAPIKey`）默认关闭，包括未配置此字段的旧渠道。开启后，有效预算为 `max(渠道或全局重试次数, 可用 Key 数量 - 1)`，因此即使渠道填写 0 也会尝试其他可用 Key。相比旧 fork 的自动增加预算，升级后需要显式开启此选项来保留遍历所有 Key 的机会。

两种模式都排除当前请求中失败的 Key，成功后立即停止；所有 Key 都失败后不循环重试。全局关闭重试时此开关不生效；取消请求、不可重试错误及已开始交付的流不会为遍历 Key 而重新发送。连接故障按既有规则直接换渠道。更多边界见[负载均衡](load-balance.md)。

在渠道的 **可重试状态码** 手动加入 `429`，也不会重复调用当前请求中已失败的 Key：仍先换其他可用 Key，耗尽或预算用完后换渠道。只有无法进入 Key 轮换的渠道路径才按显式 `429` 配置进行普通同渠道重试。

启用配额背压时，接近额度上限的渠道会留作备用，只有首选渠道失败且仍有换渠道预算时才会尝试；额度耗尽的渠道不进入备用队列。已在首选队列中的渠道不会作为备用再次调用。备用渠道仍保留相同 API 格式下的模型回退，受背压限制的模型不会提前到首选渠道之前。

Gemini Vertex 凭据将每把 Key 与项目、区域绑定。编辑或重排 Key 保留已有别名和权重；删除禁用 Key 时若需保留最后一把，也会保留其项目绑定。模型发现跳过禁用 Key，只在失败时尝试下一把，首次成功即停止；项目目录查询使用当前 Key 对应的项目和区域，服务商公共目录可能优先使用。

Vertex 渠道可以混用 API Key 和服务账号，两者共同参与凭据选择、禁用/到期恢复和请求内失败排除。服务账号使用权重 100，已有 API Key 别名及自定义权重保持不变；所有凭据均不可用时报告无可用凭据。密钥管理分别显示服务账号和 API Key，计数包含两类凭据，禁用服务账号不会重复显示为 API Key。

Claude Code OAuth 模型获取用于交互预览，跳过已禁用的已保存 OAuth 凭据。使用多把 Key 时，某个候选回退到预设列表后仍会尝试下一把；全部候选均回退时，结果继续标记为预设。手动和定时同步保留已有模型，不会用这个预览目录或回退列表覆盖它们。

### 统一密钥管理

渠道名称旁的禁用密钥图标、禁用密钥菜单和 **密钥管理** 菜单打开同一个弹窗。点击后立即显示弹窗，渠道详情和禁用状态在弹窗内加载；加载失败时可重试，未加载完成前不能修改凭据。

同一列表提供导入、测试、复制、禁用、恢复和删除，并显示别名、禁用原因、错误码及恢复倒计时。可恢复单个、选中或全部禁用凭据；临时禁用到期后刷新状态。OAuth 凭据可以恢复，但不能作为 API Key 复制、测试或删除；API Key 操作保留最后一把密钥及 Vertex 项目绑定保护。入口和操作继续要求渠道写权限。

插件收到的凭据恢复事件使用保存后的真实渠道状态。恢复 Key 后渠道已启用时，事件报告 `enabled`；渠道仍手动停用时，事件保留 `disabled`。

对于支持逐 Key 配额的渠道，额度耗尽的 Key 会被禁用，后续额度检查确认恢复后再启用；其他可用 Key 继续服务。混有配额禁用和手工禁用 Key 的渠道仍会检查额度，让恢复的 Key 重新服务。手工停用的渠道保持停用。

密钥管理中的**保持禁用**可将配额禁用改为手工禁用。手工、插件和 HTTP 错误规则产生的禁用不会被额度恢复撤销，临时规则保留至其到期；Key 别名和权重保持不变。

## 自动禁用策略兼容

重试设置中的全局规则与 fork 的渠道/API Key 独立状态码策略分别配置。先检查渠道自定义规则，再检查全局规则；一旦匹配，该规则就拥有本次失败的计数，即使尚未达到阈值也不再交给其他策略处理。未匹配时回退到独立状态码策略，Key 策略优先于渠道策略。渠道模式设为 **关闭** 时跳过全部自动禁用。

升级保留已有临时禁用时长和 429 **Retry-After** 设置。网络故障不会禁用单个 Key，但仍可由独立渠道策略处理。旧配置迁移不会重新开启已明确关闭的策略。

渠道自定义规则和全局规则按 Key、按规则独立累计。穿插其他错误不清零，该 Key 自己请求成功后才清零；同渠道其他 Key 成功不会影响它的计数。

## Codex Responses 参数

`codex` 和 `fenno` 渠道已移除**使用 Codex 风格 Responses**预设。需要设置可选参数时，请由客户端显式发送 `prompt_cache_key`、`tool_choice` 和 `text.verbosity`。原有 Codex 转换、会话请求头和共享会话缓存行为继续生效。

已有数据库和备份 JSON 中的 `codexStyleResponses` 字段会被忽略。GraphQL 输入和输出已删除该字段：请刷新缓存页面，并从外部 GraphQL 查询和 mutation 中移除该字段。

速度档位仍由调用方通过 `service_tier` 选择，未指定时沿用上游默认；显式 `service_tier: ultrafast` 继续保留。计费规则及限制见[成本追踪](cost-tracking.md#服务档位价格)。

## 模型重命名

AxonHub 在渠道层面提供多种模型重命名和别名机制。当请求到达时，渠道按以下优先级链解析请求模型到实际上游模型：

1. **直接匹配** — 请求模型直接在支持模型列表中
2. **额外模型前缀** — 为所有支持模型添加前缀别名
3. **自动裁剪模型前缀** — 从支持模型中去除已知前缀，创建精简别名
4. **模型映射** — 显式 `from → to` 别名配对

> **注意**：如果多个机制产生了相同的请求模型名，则第一个匹配生效（按上述顺序）。

### 模型映射

**什么时候需要模型映射？**

当你想让客户端用一个名称请求，但实际发给上游的是另一个名称时。

**常见场景：**

1. **客户端用简化的名称**：客户端请求 `gpt-4`，实际发给 OpenAI 的是 `gpt-4o`
2. **统一不同渠道的模型名**：让 `claude-sonnet` 和 `gpt-4` 都指向同一个实际模型
3. **旧版兼容**：客户端请求旧版模型名，自动映射到新版

**配置方法：**

在渠道的 **Settings** → **模型映射** 中添加 `from → to` 配对：

| 客户端请求的模型名 (from) | 实际发给上游的模型名 (to) |
|--------------------------|--------------------------|
| gpt-4o-mini | gpt-4o |
| claude-3-sonnet | claude-3.5-sonnet |

**注意**：目标模型（`to`）必须在支持模型列表中。如果目标模型不在列表中，该映射将被静默忽略。

### 额外模型前缀（Extra Model Prefix）

为支持模型列表中的每个模型添加**带前缀的别名**，允许客户端使用带前缀或不带前缀的格式请求模型。

**使用场景**：你想将渠道中的所有模型归入统一前缀命名空间（如 `deepseek/`）。

**示例：**
- 支持模型：`deepseek-chat`、`deepseek-reasoner`
- 额外模型前缀：`deepseek`

渠道现在**同时**接受以下两种请求格式：
- `deepseek-chat` → 发送 `deepseek-chat` 给上游
- `deepseek/deepseek-chat` → 发送 `deepseek-chat` 给上游

当不同渠道存在同名模型时，客户端可以通过前缀来区分来源渠道。

### 自动裁剪模型前缀（Auto-Trimmed Model Prefixes）

自动**去除支持模型名中的指定前缀**，创建精简别名。这是额外模型前缀的反向操作。

**使用场景**：像 OpenRouter、SiliconFlow 等供应商会在模型名前加上供应商前缀（如 `openai/gpt-5.4`）。你想让客户端直接使用短名 `gpt-5.4` 请求，而不必为每个模型手动创建映射。

**示例：**
- 支持模型：`openai/gpt-5.4`、`anthropic/claude-sonnet-4`、`deepseek-ai/deepseek-chat`
- 自动裁剪模型前缀：`openai`、`anthropic`、`deepseek-ai`

渠道同时接受原始名和精简名：
- `gpt-5.4` → 发送 `openai/gpt-5.4` 给上游
- `claude-sonnet-4` → 发送 `anthropic/claude-sonnet-4` 给上游
- `deepseek-chat` → 发送 `deepseek-ai/deepseek-chat` 给上游
- `openai/gpt-5.4` → 作为直接匹配仍然有效

> **提示**：对于使用供应商前缀模型 ID 的供应商，推荐使用此功能。它可以批量重写模型 ID，无需逐个创建模型映射。

### 模型名称转小写（Lowercase Model Name）

启用后，模型名称的匹配键会转为小写，在渠道下发模型名包含大写字母时开启，可实现与其他小写模型名共同负载均衡。发送给提供商的模型名保留原始大小写。

**示例**：将 `GLM-5.1` 转换为 `glm-5.1`，使该渠道可与其他下发 `glm-5.1` 的渠道共同负载均衡。

> **注意**：启用此选项后，仅大小写不同的模型名（如 `GPT-4` 和 `gpt-4`）会被视为同一个模型。冲突时保留优先级最高的条目（direct > auto_trim > mapping > prefix）。

### 可见性控制

两个选项控制哪些模型名在模型列表中可见（例如客户端调用 `/v1/models` 接口时）：

| 选项 | 效果 |
|------|------|
| **隐藏原始模型** | 隐藏原始（直接匹配）的模型名。仅显示经过转换的名称（来自前缀、自动裁剪或映射）。 |
| **隐藏映射模型** | 隐藏模型映射的 `from` 名称。仅显示原始模型名。 |

**示例 — 隐藏原始模型：**
- 支持模型：`openai/gpt-5.4`
- 自动裁剪前缀：`openai`
- 隐藏原始模型：启用

`/v1/models` 响应只显示 `gpt-5.4`，不显示 `openai/gpt-5.4`。两个名称都可用于请求。

**示例 — 隐藏映射模型：**
- 支持模型：`gpt-4o`
- 模型映射：`gpt-4` → `gpt-4o`
- 隐藏映射模型：启用

`/v1/models` 响应显示 `gpt-4o` 但隐藏 `gpt-4`。两个名称都可用于请求。

## 测试和启用渠道

### 测试连接

在启用渠道前，建议先测试连接：

1. 在渠道列表中找到刚创建的渠道
2. 点击 **测试** 按钮
3. 等待测试结果
4. 如果显示成功，说明配置正确

### 启用渠道

测试通过后，点击 **启用** 按钮，渠道状态变为 **活跃**，即可开始接收请求。

## Base URL 特殊配置

### 默认地址

| 服务商 | 默认 Base URL |
|-------|--------------|
| OpenAI | `https://api.openai.com/v1` |
| Anthropic | `https://api.anthropic.com` |
| DeepSeek | `https://api.deepseek.com/v1` |
| Gemini | `https://generativelanguage.googleapis.com/v1beta` |

### 自定义地址

如果使用代理或私有化部署，可以修改 Base URL。

**禁用版本号自动追加**：在 URL 末尾加 `#`
```
https://custom-proxy.example.com/api#
# 实际请求: /api/messages（不会自动加 /v1）
```

如果 Gemini 兼容上游使用无版本段的路径，可以把 Base URL 设为 `https://gateway.example.com/api/google#`，端点 Path 留空。AxonHub 会把渠道选出的上游模型填入 `/api/google/models/{model}`，再按请求拼接 `:generateContent` 或 `:streamGenerateContent?alt=sse`。

**完全原始模式**：在 URL 末尾加 `##`
```
https://custom-gateway.example.com/api##
# 实际请求: /api（不会加版本号和端点路径）
```

## 多协议端点与模型协议覆盖

一个渠道可以同时配置多个出站端点（Endpoint），覆盖 chat、responses、messages 等协议，使不同客户端以原生协议直连。

### 端点配置

在渠道的 **端点** 对话框中管理：

- 每个 endpoint 由 `api_format`、可选 `base_url`（留空继承渠道 Base URL）和可选 `path`（替换该协议的默认路径，配置后跳过版本号追加）组成。
- 各渠道类型自带默认端点（如智谱提供 `openai/chat_completions`、`zhipu_anthropic` 提供 `anthropic/messages`），自定义端点可补充其他格式或覆盖同名格式。

### 端点自动探测

**端点** 对话框可以探测上游是否支持三种透传协议（`openai/chat_completions`、`openai/responses`、`anthropic/messages`）；若渠道三者都支持，基本可以让所有客户端协议原生透传。

- 在 **当前端点** 区域点击 **自动探测**，后端会用渠道的 Base URL、凭证和默认测试模型，对每种协议发送一次轻量探测请求。
- 探测到支持的协议会自动加入自定义端点列表（不会自动保存，确认后点击 **保存** 生效）。
- 上游返回非 `404`/`405` 即视为该路由存在；`401`/`403` 归类为鉴权失败，`5xx` 或连接失败归类为错误。
- 渠道列表的 **端点** 列用四个图标展示已配置的透传协议（包括原生 Gemini Contents 端点）：已配置高亮，未配置置灰。

### 模型协议覆盖（ModelProtocols）

在 **模型协议覆盖** 区块为单个模型强制可用的出站协议：

```json
{ "model": "glm-5.3-flash", "apiFormats": ["openai/responses", "openai/chat_completions"], "enabled": true }
```

- `apiFormats` 按配置顺序表达优先级；客户端入站协议在列表中时优先直连，否则使用列表中的第一个协议并经统一转换管线转换。
  如果上游只支持 Responses HTTP，且模型协议覆盖允许该出站协议，来自 WebSocket 的 Responses 请求也会优先走这个 HTTP 端点。
- 启用的覆盖只能引用渠道已具备的 `api_format`（默认端点或自定义端点），保存时校验；模型被移出渠道支持列表时自动清理对应覆盖。
- 端点与协议覆盖在同一次保存中原子提交。

### Responses HTTP 与 WebSocket 端点

Responses 有两种独立的端点格式：

| `api_format` | 传输方式 | 默认请求路径 |
|---|---|---|
| `openai/responses` | HTTP | `/v1/responses` |
| `openai/responses-ws` | WebSocket | `/v1/responses` |

当一个渠道同时支持两种传输方式时，请在同一渠道中配置这两种格式。
端点格式是出站传输方式的唯一依据。旧配置中的 WebSocket scheme 会归一化为
`openai/responses-ws`；旧的 HTTP Responses 端点仍归一化为
`openai/responses`。已经明确配置为仅 HTTP 或仅 WebSocket 的端点集合，在使用新配置
保存前仍保持单模式。

对于入站格式与所选渠道中允许的端点格式相同的请求，AxonHub 会先选择完全匹配的
格式。如果没有同格式端点，则按配置顺序选择第一个允许的端点，并在 HTTP 与
WebSocket 之间转换 Responses 请求、响应或事件封装。此回退不会改变渠道排序，也不会
把 Images 或 Models 请求变成 Responses 请求。

WebSocket 上游错误会保留原始 `request_id`，转换为 HTTP 响应时也一样，可用该 ID 排查问题。

模型协议覆盖应列出模型可以使用的确切格式：

```json
{
  "model": "gpt-5",
  "apiFormats": ["openai/responses", "openai/responses-ws"],
  "enabled": true
}
```

覆盖只能引用该渠道已经提供的端点格式。Responses 连续对话应尽量保持在同一渠道。
如果切换传输方式或渠道时无法确认此前的完整输入，AxonHub 会在发送上游请求前拒绝，
不会带着不完整历史继续请求。

### Responses 连续对话与有界恢复

如果 HTTP 客户端每轮都发送完整历史，可在同时提供两种 Responses 传输方式的渠道上
开启“优先使用 Responses WebSocket”，减少向上游重复上传的数据。复用同一条上游
连接时，AxonHub 会核对输入指纹和上一轮的输出。匹配成功后，只发送新增内容和
`previous_response_id`。回传部分类型的输出时，客户端可以省略服务端生成的条目 ID、
已完成状态以及空的文本注释或对数概率列表。核对上一轮的函数调用时，AxonHub 会忽略
`arguments` 中 JSON 标记之间的空白。字符串内的空白、键的顺序和数字的写法仍须一致。
新建连接、修改历史或切换模型时，AxonHub 会发送完整输入。请求使用服务端会话、
已存储的提示词或上下文管理设置时，也会发送完整输入。若上游拒绝续接，则按下文的规则恢复。

即使输入超过 16 MiB，指纹大小也固定不变。上一轮输出仍受原有的保留预算限制。
连接官方 Codex WebSocket 时，AxonHub 还会协商 `permessage-deflate` 压缩，
各条消息独立压缩。若服务端拒绝压缩，连接仍可正常传输。这些优化只影响发往上游的
数据量，客户端上传的数据量和模型的令牌限制保持不变。

`previous_response_id` 会绑定到生成它的渠道、端点来源、模型、认证身份和 WebSocket
连接代次。原生 WebSocket 续接会在匹配的上游会话中发送下一轮增量内容。过期、缺失、
失效或超出预算的上下文不会被静默发送到其他端点或渠道。

当完整上下文不可用时，AxonHub 返回 HTTP 400，或返回带有
`previous_response_not_found` 代码的 WebSocket 错误，并要求客户端删除
`previous_response_id`、重新发送完整输入。此恢复错误不会进入普通渠道故障转移。
同一个下游连接上的其他 WebSocket lane 不会因某一个 lane 的恢复错误而关闭。

当前有界默认值为：单条 HTTP 保留记录或流捕获 16 MiB、保留载荷总量 64 MiB、单个
下游连接的单帧或排队帧 128 MiB。超过保留预算时，只会移除可选的回放历史；如果提供商
会话仍可继续，则保留有效的原生 response identity。后续请求如果需要已被移除的历史，
客户端必须重新发送完整输入。

**示例**（GLM Coding Plan 渠道，三个端点 + 覆盖）：

| endpoint | api_format | base_url |
|---|---|---|
| 1 | `openai/chat_completions` | `https://open.bigmodel.cn/api/coding/paas/v4` |
| 2 | `openai/responses` | `https://open.bigmodel.cn/api/v1` |
| 3 | `anthropic/messages` | 继承渠道 Base URL（`https://open.bigmodel.cn/api/anthropic`） |

| 客户端 | 入站协议 | 选中出站协议 | 是否转换 |
|---|---|---|---|
| Claude Code | `anthropic/messages` | `anthropic/messages` | 否 |
| Codex | `openai/responses` | `openai/responses` | 否 |
| OpenAI SDK | `openai/chat_completions` | `openai/chat_completions` | 否 |
| Codex（覆盖仅含 chat 时） | `openai/responses` | `openai/chat_completions` | 是 |

### Provider 家族路由

自定义 chat 端点按渠道家族选择原生 transformer，而非通用 OpenAI transformer（通用 transformer 按 `/v1` 约定拼接 URL，对非 `/v1` 上游会产生错误地址）：

| 渠道类型 | Transformer | URL 版本 |
|---|---|---|
| zhipu / zai（含 `*_anthropic`） | zai | v4 |
| xiaomi（含 `xiaomi_anthropic`） | zai | v1 |
| doubao / volcengine（含 `*_anthropic`） | doubao | v3 |

家族 transformer 同时应用 provider 方言处理：剥离 `metadata`、按 6–128 字符约束裁剪 `user_id`、将 `reasoning_effort` 转换为 `thinking.type`。

## 思考等级（Reasoning Effort）

统一思考等级取值：`none`、`minimal`、`low`、`medium`、`high`、`xhigh`、`max`。

### 渠道级映射（ReasoningEffortMapping）

在渠道 **转换选项** 中配置 `{from, to}` 列表，第一个命中的 `from` 生效。映射在 outbound 转换前统一应用，对所有客户端与所有出站协议（chat / responses / messages）生效，并同步覆盖 Anthropic 元数据中的原生 effort。

### 协议转换规则

- Anthropic messages：优先保留客户端原生表达（`adaptive` / `budget_tokens` 原样回环）；显式 effort 原样透传（含 `max`、`xhigh`）；`minimal` 归一为 `low`（唯一自动互转）。
- OpenAI chat / responses：`reasoning_effort` / `reasoning.effort` 原样透传。
- 上游不支持某等级时，原始报错直接透传给客户端；不兼容等级可通过渠道映射兜底。

## 常见问题

### Q: 测试连接失败怎么办？

- 检查 API Key 是否正确（复制时是否有多余空格）
- 确认 Base URL 是否可访问
- 检查服务商账户是否有余额/额度

### Q: 请求时提示"模型未找到"？

- 确认模型已在渠道的 `supported_models` 中
- 检查模型映射配置是否正确
- 确认渠道已启用

### Q: 如何设置多个 API Key？

在渠道编辑页逐行添加 Key，再选择上面的 Key 策略；如需失败时尝试全部可用 Key，开启 **按 Key 重试**。

### Q: API Key 被禁用了怎么恢复？

进入渠道详情，在 **禁用列表** 中找到该 Key，点击 **恢复**。

## 相关文档

- [模型管理指南](model-management.md) - 配置模型与渠道的关联关系
- [API Key Profile 指南](api-key-profiles.md) - 配置模型映射和访问权限
- [请求处理流程](../getting-started/request-processing.md) - 了解完整请求链路
