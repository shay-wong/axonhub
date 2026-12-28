# 快速入门指南

## 概述

本指南介绍如何在一个已经运行并完成初始化的 AxonHub 实例中配置渠道、创建 API 密钥并发出第一个请求。

准备一个有效的 AI 提供商 API 密钥（例如 OpenAI 或 Anthropic）。

Release 构建可由拥有 `write_settings` 权限的用户在**系统设置 > 关于**中安装更新，或回滚到最近 3 个兼容的旧版本之一；前提是进程由 systemd 等 supervisor 托管，且运行用户能够写入可执行文件所在目录。前台直接运行的进程不会自动重启；Windows 构建仍需手工替换。**包含 Beta 版本**会在切换系统设置标签时保留，刷新页面后重置。

在 `/axonhub` 等 URL 前缀下部署时，设置 `server.base_path: /axonhub`，并让反向代理保留完整请求路径。密码/OIDC 登录后的返回地址会在权限检查后保留此前缀；更新或回滚后的健康检查也使用 `/axonhub/health`。

设置页拆分后，已有 `/system?tab=…` 书签和登录返回链接会打开对应的新页面。如果升级前隐藏了系统设置，偏好会迁移一次，使新增设置入口也保持隐藏；此后仍可单独显示或隐藏每个入口。

AxonHub 部署在反向代理后时，必须先将代理 IP 或 CIDR 配置到 `server.trusted_proxies`，再依赖转发的客户端 IP 执行访问控制。该配置默认是空列表，此时忽略 `X-Forwarded-For` 和 `X-Real-IP`；配置文件和环境变量语法见 `config.example.yml`。

## Fork Docker 发布

只有推送新的 `<上游版本>-fork.<N>` 格式的 Git 标签才会触发打包发布。向 `beta` 或 `stable` 分支推送提交不再自动创建标签或发布版本。

Docker 镜像保留完整版本标签。正式版（如 `v1.2.3-fork.1`）同时更新 `latest`，Beta 和 RC 版（如 `v1.2.3-rc.1-fork.1`）同时更新 `beta`。每日 `unstable` 构建已取消，仍在使用 `unstable` 或日期标签的部署请改用完整版本标签或对应的发布通道。

## Fork 桌面端发布

桌面打包与服务端使用同一个 fork 发布 tag。仓库未配置 `MYGO_UPDATER_PUBLIC_KEY` 变量时跳过自动桌面发布；发布还需要匹配的 `MYGO_UPDATER_PRIVATE_KEY` Secret。未配置桌面凭据不影响服务端和 Docker 发布。本 fork 当前尚未配置这对凭据。

GitHub Release 的下载表按实际资产列出服务端压缩包和可用的桌面安装包；跳过桌面发布时，仍提供服务端下载链接。Docker Hub 链接跟随配置的镜像仓库，fork 发布不指向上游 Homebrew tap。更新下载表会保留其他发布说明。

本地桌面构建未提供公钥时没有更新源；配置公钥后，检查更新及上传均使用 fork 仓库，构建时可用 `AXONHUB_RELEASE_REPOSITORY` 覆盖。内嵌管理页不会把服务端 ZIP 安装到桌面程序上。本 fork 尚未验证签名桌面制品和自动更新安装。

## 第一步

重新登录后的返回地址除了同源校验，还须通过所选项目的权限检查；无权访问时回退到安全落地页。

密码和 OIDC 登录会按项目权限选择落地页。如果该页面已在侧栏中隐藏，AxonHub 会选择在所选项目中有权限访问的可见页面；没有合适候选时，保留原来的安全落地页。隐藏菜单项不会改变访问权限。

### 1. 配置您的第一个渠道

1. 登录到 Web 界面
2. 导航到 **Channels（渠道）**
3. 点击 **Add Channel（添加渠道）**
4. 选择您的提供商（例如，OpenAI）
5. 输入您的 API 密钥和配置
6. 测试连接
7. 启用渠道

### 2. 创建 API 密钥

1. 导航到 **API Keys（API 密钥）**
2. 点击 **Create API Key（创建 API 密钥）**
3. 给出一个描述性名称
4. 选择适当的范围
5. 复制生成的 API 密钥

### 3. 发出您的第一个 API 调用

AxonHub 支持 OpenAI 聊天补全和 Anthropic 消息 API，允许您使用首选的 API 格式访问任何支持的模型。

#### 使用 OpenAI API 格式

```python
from openai import OpenAI

client = OpenAI(
    api_key="your-axonhub-api-key",
    base_url="http://localhost:8090/v1"
)

# 调用 OpenAI 模型
response = client.chat.completions.create(
    model="gpt-4o",
    messages=[
        {"role": "user", "content": "Hello, AxonHub!"}
    ]
)
print(response.choices[0].message.content)

# 使用 OpenAI API 调用 Anthropic 模型
response = client.chat.completions.create(
    model="claude-3-5-sonnet",
    messages=[
        {"role": "user", "content": "Hello, Claude!"}
    ]
)
print(response.choices[0].message.content)
```

#### 使用 Anthropic API 格式

```python
import requests

# 调用 Anthropic 模型
response = requests.post(
    "http://localhost:8090/anthropic/v1/messages",
    headers={
        "Content-Type": "application/json",
        "X-API-Key": "your-axonhub-api-key"
    },
    json={
        "model": "claude-3-5-sonnet",
        "max_tokens": 512,
        "messages": [
            {
                "role": "user",
                "content": [{"type": "text", "text": "Hello, Claude!"}]
            }
        ]
    }
)
print(response.json()["content"][0]["text"])

# 使用 Anthropic API 调用 OpenAI 模型
response = requests.post(
    "http://localhost:8090/anthropic/v1/messages",
    headers={
        "Content-Type": "application/json",
        "X-API-Key": "your-axonhub-api-key"
    },
    json={
        "model": "gpt-4o",
        "max_tokens": 512,
        "messages": [
            {
                "role": "user",
                "content": [{"type": "text", "text": "Hello, GPT!"}]
            }
        ]
    }
)
print(response.json()["content"][0]["text"])
```

#### 统一 API 的主要优势

- **API 互操作性**：使用 OpenAI API 调用 Anthropic 模型，或使用 Anthropic API 调用 OpenAI 模型
- **零代码更改**：继续使用您现有的 OpenAI 或 Anthropic 客户端 SDK
- **自动翻译**：AxonHub 自动处理 API 格式转换
- **提供商灵活性**：使用您首选的 API 格式访问任何支持的 AI 提供商

### 4. 高级渠道配置

#### 模型映射

模型映射允许您将特定模型的请求重定向到不同的上游模型。这对于以下情况很有用：

- **成本优化**：将昂贵的模型映射到更便宜的替代品
- **遗留支持**：将已弃用的模型名称映射到当前模型
- **提供商切换**：将模型映射到不同的提供商
- **故障转移**：配置具有不同提供商的多个渠道

**模型映射配置示例：**

```yaml
# 在渠道设置中
settings:
  modelMappings:
    # 将产品特定的别名映射到上游模型
    - from: "gpt-4o-mini"
      to: "gpt-4o"

    # 将遗留模型名称映射到当前模型
    - from: "claude-3-sonnet"
      to: "claude-3.5-sonnet"

    # 映射到不同的提供商
    - from: "my-company-model"
      to: "gpt-4o"

    # 成本优化
    - from: "expensive-model"
      to: "cost-effective-model"
```

**使用示例：**

```python
# 客户端请求 "gpt-4o-mini" 但获得 "gpt-4o"
response = client.chat.completions.create(
    model="gpt-4o-mini",  # 将被映射到 "gpt-4o"
    messages=[
        {"role": "user", "content": "Hello!"}
    ]
)
```

#### 覆盖参数

覆盖参数允许您强制执行渠道特定的默认值，而不受传入请求负载的影响。这对于以下情况很有用：

- **安全性**：强制执行安全的参数值
- **一致性**：确保跨应用程序的一致行为
- **合规性**：满足组织要求
- **优化**：为特定用例设置最佳参数

**覆盖参数配置示例：**

```yaml
# 在渠道设置中
settings:
  overrideParameters: |
    {
      # 基本参数
      "temperature": 0.3,
      "max_tokens": 1024,
      "top_p": 0.9,

      # 强制 JSON 响应
      "response_format": {
        "type": "json_object"
      },

      # 安全参数
      "presence_penalty": 0.1,
      "frequency_penalty": 0.1,

      # 提供商特定参数
      "stop_sequences": ["\nHuman:", "\nAssistant:"]
    }
```

**高级覆盖示例：**

```yaml
# 为生产环境强制执行确定性响应
overrideParameters: |
  {
    "temperature": 0.1,
    "max_tokens": 500,
    "top_p": 0.95
  }

# 创意写作渠道
overrideParameters: |
  {
    "temperature": 0.8,
    "max_tokens": 2000,
    "frequency_penalty": 0.5
  }

# 代码生成渠道
overrideParameters: |
  {
    "temperature": 0.2,
    "max_tokens": 4096,
    "stop": ["```", "\n\n"]
  }
```

#### 组合示例：模型映射 + 覆盖参数

```yaml
# 完整的渠道配置
name: "openai-production"
type: "openai"
base_url: "https://api.openai.com/v1"
credentials:
  api_key: "your-openai-key"
supported_models: ["gpt-4o", "gpt-4", "gpt-3.5-turbo"]
settings:
  modelMappings:
    - from: "chat-model"
      to: "gpt-4o"
    - from: "fast-model"
      to: "gpt-3.5-turbo"
  overrideParameters: |
    {
      "temperature": 0.3,
      "max_tokens": 1024,
      "response_format": {
        "type": "json_object"
      }
    }
```

#### 最佳实践

1. **模型映射**
   - 仅映射到 `supported_models` 中声明的模型
   - 使用描述性的映射名称以提高清晰度
   - 在生产使用前彻底测试映射
   - 为团队成员记录您的映射策略

2. **覆盖参数**
   - 从保守值开始，根据用例进行调整
   - 考虑对成本和性能的影响
   - 使用不同类型的请求测试覆盖
   - 监控使用模式以优化参数

3. **安全注意事项**
   - 避免在开发渠道中覆盖敏感参数
   - 为不同的安全要求使用单独的渠道
   - 定期审查和更新覆盖配置

## 下一步

### 理解请求流程
- [请求处理流程](request-processing.md)：理解请求从入口到上游执行的完整链路，以及模型映射、模型关联、渠道选择之间的区别

### 探索功能
- **追踪**：设置请求追踪以实现可观测性
- **权限**：配置基于角色的访问控制
- **模型配置文件**：创建模型映射规则
- **使用分析**：监控 API 使用和成本

### 集成指南
- [Claude Code 集成](../guides/claude-code-integration.md)
- [OpenAI API](../api-reference/openai-api.md)
- [Anthropic API](../api-reference/anthropic-api.md)
- [Gemini API](../api-reference/gemini-api.md)

## 故障排除

### 常见问题

**API 密钥身份验证失败**
- 验证 API 密钥是否正确配置
- 检查渠道是否已启用
- 确保提供商 API 密钥有效

### 获取帮助

- 查看 [GitHub Issues](https://github.com/looplj/axonhub/issues)
- 查看 [架构文档](../development/erd.md)
- 加入社区讨论

## 下一步是什么？

现在您已经运行了 AxonHub，探索这些高级功能：

- 设置多个渠道以实现故障转移
- 配置模型映射以优化成本
- 实施请求追踪以进行调试
- 设置使用配额和速率限制
