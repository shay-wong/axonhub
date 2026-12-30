# Codex 集成指南

---

## 概览
AxonHub 可以作为 OpenAI 接口的直接替代方案，使 Codex 能够通过您自己的基础设施连接。本文将介绍配置方法，并说明如何结合 AxonHub 的模型配置文件功能实现灵活路由。

### 关键点
- AxonHub 支持多种 AI 协议/格式转换。你可以配置多个上游渠道（provider/channel），对外提供统一的 OpenAI 兼容接口，供 Codex 使用。
- 你可以开启 `server.trace.codex_trace_enabled`（使用 `Session_id`）或配置 `server.trace.extra_trace_headers` 将 Codex 同一次对话的请求聚合到同一条 Trace。
- Codex App 使用缺少 `call_id` 的 `automation_update` 输出启动定时任务时，AxonHub 也能兼容处理。

### Codex 请求头

Codex Responses、原生 Images 和 alpha-search 请求默认使用 AxonHub 的 Codex User-Agent，只有开启渠道的 User-Agent 透传开关时才使用客户端值。这些出站请求会过滤客户端归属字段（`Http-Referer`、`X-Title`、`X-Platform`、`X-Zcode-*`、`X-Os-*`），但保留原始请求头，供重试切换到需要这些字段的其他提供商时使用。调用方显式选择的 Responses Lite 和会话身份保持不变。原生 Images 在最终规范化会话头时仍保持 JSON 协议。

### 页面上下文与工具结果命名空间

部分 Codex 版本将页面上下文作为 `function_call_output` 发送，名称为 `codex_apps_open_page` 或 `codex_apps_selected_page_part_N_of_M`，带有 `namespace: "agent"` 且没有 `call_id`。HTTP 转发会将这些已识别的页面输出转换为普通 user input，让上游无需匹配工具调用即可接收；WebSocket 转发继续保留 namespace、name、output 和原有 call ID 状态。无需额外设置。带 call ID 的真实工具结果（包括 `custom_tool_call_output`）在两种传输中都保留命名空间。

WebSocket 上游仍需支持这种页面上下文格式，或具备相应兼容处理，例如 Sub2API PR #8622。保留 namespace 能让该处理识别页面上下文，但不代表所有 Responses 服务都接受没有 call ID 的工具结果。

### 选择接入方式

HTTP 和 WebSocket Responses 请求都会保留显式 Fast/Ultrafast 档位，用于转发、请求日志和计费。WebSocket 连接隔离不会替换规范化的 Codex 会话头。输出内容前，上游结构化错误可以进入已配置的重试流程；拒绝内容和工具搜索结果也视为有效输出。响应完成后立即结束，不等待上游连接关闭，并保留最终用量。

使用 `/codex` 兼容入口可通过 Codex personal access token（PAT）认证，并读取实时原生模型目录。已有自定义 provider 配置可继续使用 `/v1` 和 API Key。两种 Codex 模型发现入口共用选定的目录来源；普通 `/v1` 推理请求不要求开启 `/codex` 开关或选择目录来源。

### PAT 前置要求与 AxonHub 设置
- 开发机可以访问 AxonHub 实例。
- 拥有项目访问权限的 AxonHub API Key。
- 可以使用 Codex（OpenAI 兼容工具）。
- AxonHub 中已有一个 Codex 渠道。该渠道提供上游地址、凭据和 HTTP 传输配置。

配置 Codex 前，请在 AxonHub 的 **Codex 兼容**设置页中：

1. 开启兼容开关。
2. 选择用于原生模型目录的 Codex 渠道。
3. 点击渠道的**测试**按钮，确认其 `/models` 接口可访问。测试不会保存设置、启用渠道或修改渠道状态。

兼容开关默认关闭。保存开启的配置时必须选择一个现存 Codex 渠道。即使开关关闭，也可以执行目录测试；测试失败不会阻止保存。目录结果只会过滤为当前调用者可见的模型；这不等于允许手工指定该模型，推理请求仍由现有权限链路检查。

### 选择模型目录使用的客户端版本

在 Codex 渠道的请求头覆盖中，添加一条无条件的 `set` 操作，把 `Version` 设为 `0.160.0` 之类的版本号，即可固定目录查询所用的版本。没有合法的 `Version` 覆盖时，AxonHub 依次尝试从可识别的 Codex `User-Agent` 覆盖提取版本，再使用自动版本。客户端访问 `/codex/models` 时，如果显式传入合法的 `client_version`，本次请求优先使用该值。

AxonHub 启动时会访问 `registry.npmjs.org`，查询 `@openai/codex` 的 `latest` 元数据，即使尚未配置 Codex 渠道也是如此。对可以查询目录的渠道，点击**获取模型**或手动发起模型同步时会再次检查。npm 请求仅读取包元数据，不携带渠道凭据。npm 不可用时，AxonHub 仍可用缓存中的稳定版本或内置版本查询上游账号目录。

### 配置 Codex 认证与 `/codex` 路由
1. 编辑 `${HOME}/.codex/auth.json`，在两个支持的字段中都填入 AxonHub API Key。保留双字段可以兼容不同 Codex 客户端版本，避免认证字段变化导致不可预期的问题：
   ```json
   {
     "personal_access_token": "ah-***",
     "OPENAI_API_KEY": "ah-***"
   }
   ```
2. 编辑 `${HOME}/.codex/config.toml`，让 provider 和认证 API 都指向同一个 `/codex` 兼容入口：
   ```toml
   model = "gpt-6.1-sol"
   model_provider = "openai"
   openai_base_url = "https://your-axonhub-host/codex"
   chatgpt_base_url = "https://your-axonhub-host/codex"
   web_search = "live"

   [features]
   fast_mode = true
   context_management = true
   ```
3. 在 macOS/Linux 启动 Codex 的同一个 shell 中设置必需的认证 API 地址：
   ```bash
   export CODEX_AUTHAPI_BASE_URL=https://your-axonhub-host/codex
   ```
   Windows 用户请在**系统环境变量**中添加 `CODEX_AUTHAPI_BASE_URL=https://your-axonhub-host/codex`。不要设置独立的目录 URL；whoami、models 和 Responses 请求都使用 `/codex` 入口。
4. 重启 Codex 以加载配置。

本指南使用的兼容入口如下：

- `GET /codex/v1/user-auth-credential/whoami`：本地 API Key 身份信息。
- `GET /codex/api/codex/accounts/check`：Codex 账户选择所需的账户元数据。
- `GET /codex/models`：选定渠道的原生目录与调用者可见模型 ID 的交集。
- `POST /codex/images/generations`：通过普通模型/渠道路由调用原生图片生成接口。
- `POST /codex/images/edits`：通过普通模型/渠道路由调用原生图片编辑接口。
- `POST /codex/responses`：Responses HTTP/SSE 推理。
- `GET /codex/responses`：Responses WebSocket 推理。

`/codex/models` 会从选定渠道获取目录，只保留与调用者可见模型 ID 完全一致的条目。它保留上游元数据与显示状态，不为别名或未知模型补充条目。目录没有持久缓存或内置回退。即使推理渠道可用，目录来源不可用也可能导致刷新失败。拉取使用选定渠道的凭据，不转发调用者的 API Key。

### 既有 `/v1` 自定义 provider 配置

使用 API Key 自定义 provider 时，单独配置 `${HOME}/.codex/config.toml`：

```toml
model = "gpt-5"
model_provider = "axonhub-responses"

[model_providers.axonhub-responses]
name = "AxonHub using Responses"
base_url = "http://127.0.0.1:8090/v1"
env_key = "AXONHUB_API_KEY"
wire_api = "responses"
query_params = {}
```

在启动 Codex 的 shell 中导出 Key，然后重启 Codex：

```bash
export AXONHUB_API_KEY="<your-axonhub-api-key>"
```

#### 模型目录刷新

Codex 使用 `GET /v1/models?client_version=0.169.1` 发现模型。AxonHub 将非空的 `client_version` 查询参数视为请求 Codex 的 `{"models":[{"slug":"…",…}]}` 目录格式，复用 `/codex/models` 的实时处理逻辑。普通 `/v1/models` 请求仍返回 OpenAI 的 `data/id` 格式；单独使用 `include=all` 不会切换到 Codex 格式。

使用 Codex 模型发现前，请在**系统设置 > Codex 兼容**中选择一个 Codex 渠道作为目录来源。此前使用 `/v1` 内置目录的实例升级后需要选择来源。`/v1` 入口只要求选定来源，无需开启兼容开关；来源渠道可保持禁用，不参与推理路由。未配置或来源无效时返回 HTTP 503；上游失败或目录格式无效时返回 HTTP 502。

两个入口都使用目录来源渠道的凭据。AxonHub 向来源传递客户端的 `Originator` 和 `X-Codex-Beta-Features`，缺省时分别使用 `axonhub` 和 `remote_compaction_v2`。来源渠道可通过无条件的请求头覆盖设置或删除这两个值。目录查询默认使用 `codex_cli_rs/<版本>`，渠道指定的 `User-Agent` 优先。调用方的 Key、Cookie、账号 ID、会话信息和原始 `User-Agent` 不会转发。仅来源、版本和这两个协商头都相同的并发请求可以共享一次查询。

两个入口都保留来源的默认推理强度、已有档位及其顺序、提示词、上下文限制、服务档位、显示状态和扩展字段。

Codex 通过 `supported_reasoning_levels` 显示推理选项。需要补充档位时，在 **模型管理 → 编辑模型 → 模型卡片 → 思考等级** 中勾选并保存，确认该模型已启用。两个入口都会在下次查询时按模型 ID 精确匹配，只在列表末尾追加上游缺少的勾选项。上游未提供这个字段、返回 `null` 或空数组时，列表使用卡片中勾选的等级。没有匹配的已启用卡片或未勾选任何等级时，沿用上游结果。取消勾选不会隐藏上游已有选项。

例如，`gpt-6.3-astra` 的上游列表只到 `max`，在卡片中只额外勾选 `ultra`，目录就只追加 `ultra`。只有这个精确 ID 的卡片可以勾选并补齐 `persistent`。升级后，原有卡片保持已保存的选择。以前依赖 24 小时预算自动补出 `persistent` 的用户，需要手动勾选并保存该项。勾选只影响目录展示，实际可用性仍取决于推理渠道和账号权限。

响应只包含与当前 API Key 可见模型 ID 精确匹配的条目，匹配区分大小写，沿用普通列表的项目、配置文件权限和模型列表设置。来源目录中没有的模型或别名会被省略，不再为未知模型、日期后缀或 provider 前缀名称合成描述。请让暴露的模型 ID 与来源目录一致。来源可用但没有交集时返回 `models: []`。

可使用现有 Key 检查响应：

```bash
curl -fsS 'http://127.0.0.1:8090/v1/models?client_version=0.169.1' \
  -H "Authorization: Bearer $AXONHUB_API_KEY"
```

此变更更新 Codex 发起目录请求后的响应，不会强制客户端刷新。刷新行为取决于客户端版本和 provider 认证方式；已有本地 `model_catalog_json` 配置仍会使用本地目录。手动指定模型后发送聊天请求仍是独立路径。

#### Persistent 推理

使用 [OpenAI Responses API 的 Persistent 模式](https://developers.openai.com/api/docs/guides/persistent-reasoning)时，在支持该模式的模型上设置 `reasoning.experimental.persistent.deadline` 为 `"24h"`，提供 `{"type":"clock"}` 工具并省略 `reasoning.effort`。AxonHub 在 HTTP 和 WebSocket 之间重建 Responses 或 Codex 请求时会保留显式传入的 Persistent 配置和时钟工具。实际可用性由推理渠道决定，24 小时预算不会改变网关的请求超时。

#### 按对话聚合 Trace（重要）
开启内置 Codex 追踪提取后，AxonHub 会将 `Session_id` header 作为 trace ID 使用：

```yaml
server:
  trace:
    codex_trace_enabled: true
```

若 Codex 还会携带其他稳定的对话标识 header（例如 `Conversation_id`），可在 `config.yml` 中将其加入 `extra_trace_headers`，用于在主 trace header 缺失时进行聚合：

```yaml
server: 
  trace:
    extra_trace_headers:
      - Conversation_id
```

**提示**：开启此功能后，AxonHub 会将同一个 Trace 的请求优先转发到同一个上游渠道，从而大幅提高提供商端的缓存命中率（例如 Anthropic 的 Prompt Caching）。

#### 验证
- 发送测试 Prompt；PAT 配置应请求 `/codex/responses`，API Key 自定义 provider 应请求 `/v1/responses`。
- 使用 PAT 时，确认模型列表从 `/codex/models` 加载，且有可用的推理渠道。目录来源和推理渠道不必相同。
- 如果 Codex 客户端使用账户发现功能，请确认使用同一 API Key 可以访问 `/codex/api/codex/accounts/check`。
- 图片生成和编辑分别使用 `/codex/images/generations` 与 `/codex/images/edits`；实际路由到的推理渠道不一定是目录渠道，但必须提供对应的原生图片端点和模型。
- 启用 AxonHub 的追踪功能可查看提示词、回复及延迟信息。

当前版本的远程 compaction-v2 复用普通 Responses 路径：向 `/codex/responses` 发送 `compaction_trigger`，再把返回的压缩项用于后续 Responses 请求。不实现 history/notes API，也不新增独立的 `/codex/responses/compact` 路由；这些未支持路径返回 JSON 404。`context_management` 会启用 Codex 的 Responses 压缩流程，history notes 仍属于后续兼容工作范围。`fast_mode` 会让客户端请求 Responses 的 `service_tier`；该等级是否可用由上游模型目录和响应决定。当前没有独立的 `ultrafast` 接口或本地能力探测。既有 `/v1` 路由保持不变。

### 使用模型配置文件
AxonHub 的模型配置文件支持将请求模型映射到具体提供商模型：
- 在 AxonHub 控制台创建配置文件并添加映射规则（精确名称或正则）。
- 将配置文件绑定到 API Key。
- 切换活动配置文件即可更改 Codex 的行为，无需调整本地工具设置。

<table>
  <tr align="center">
    <td align="center">
      <a href="../../screenshots/axonhub-profiles.png">
        <img src="../../screenshots/axonhub-profiles.png" alt="Model Profiles" width="250"/>
      </a>
      <br/>
      Model Profiles
    </td>
  </tr>
</table>

#### 示例
- 请求 `gpt-4` → 映射到 `deepseek-reasoner` 以获取更准确的回复。
- 请求 `gpt-3.5-turbo` → 映射到 `deepseek-chat` 以降低成本。

### 常见问题
- **经过中转后 Codex 看不到工具**：升级到包含 `additional_tools` 转发修复的版本。Responses、Codex 和 Compact 转发均保留此类输入条目，不按域名删除，也无需额外开关；不支持它的目标服务可能拒绝请求。转换到非 Responses 协议时明确返回 HTTP 400，不再静默丢工具，也不会重试或切换渠道。
- **API Key 自定义 provider 认证失败**：确保在启动 Codex 的同一 shell 会话中设置了 `AXONHUB_API_KEY`。
- **PAT 认证失败**：确认 `${HOME}/.codex/auth.json` 的 `personal_access_token` 是有效的 AxonHub API Key，并确认 `CODEX_AUTHAPI_BASE_URL`、`openai_base_url` 和 `chatgpt_base_url` 指向同一个 `/codex` 入口。
- **Codex 模型列表为空或不可用**：确认已选择 Codex 渠道，且该渠道的 `/models` 接口通过设置页测试；`/codex` 入口还需要开启兼容开关。模型 ID 必须与调用者可见 ID 完全一致。目录过滤不代替推理授权。`/v1` 的目录来源和客户端刷新要求见上文。
- **模型结果异常**：检查 AxonHub 控制台中当前启用的配置文件映射，必要时禁用或调整规则。
- **定时任务提示 `function_call_output` 缺少 `call_id`**：升级到包含 Codex 定时任务启动项兼容修复的 AxonHub 版本。

### 原生图片生成与编辑

Codex Images 请求现在直接使用原生 `/images/generations` 和 `/images/edits` 端点，保留请求的图片模型（如 `gpt-image-2`），不再选择外层文本主模型。默认生图主模型控件及全局/渠道 `codexImageMainModel` API 字段均已按上游契约删除。升级后请刷新缓存页面，并从外部 GraphQL 查询和输入中移除旧字段。旧持久化 JSON 值直接忽略，无需手工清理数据库。

上游必须支持原生 Images 端点。仅支持 Responses 生图工具的中转不能再通过已移除的桥接承接 Images API 请求；非 Codex 渠道需已有原生生图支持或显式配置 Images 端点。Images 只支持非流式请求，`stream: true` 会被拒绝。原生 `/responses` 请求中的 `image_generation` 工具继续沿用原有行为。参数和端点配置见[Images API](../api-reference/image-generation.md)。

### 相关文档
- [追踪指南](tracing.md)
- [OpenAI API 文档](../api-reference/openai-api.md)
- README 中的 [使用指南](../../../README.md#使用指南--usage-guide)
