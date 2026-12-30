# AxonHub 中文文档索引

欢迎来到 AxonHub 中文文档中心！本文档索引将帮助您快速找到所需的指南和参考资料。

## 📚 文档导航

### 🚀 快速入门

| 文档 | 描述 |
|------|------|
| [快速入门指南](getting-started/quick-start.md) | 配置 AxonHub、按权限选择登录落点、URL 前缀、旧设置链接兼容、fork 更新、版本标签与发布下载表、Docker 发布通道、桌面签名配置与代理边界 |
| [请求处理流程](getting-started/request-processing.md) | 了解 AxonHub 如何处理 API 请求 |

### 📖 使用指南

| 文档 | 描述 |
|------|------|
| [渠道管理](guides/channel-management.md) | 统一密钥管理、Key 策略、未保存编辑保护、日志别名、429 换 Key、重试预算、配额备用渠道去重、Vertex Key 身份、自动禁用与 Codex 预设移除 |
| [模型管理](guides/model-management.md) | 模型卡片的思考等级、模型映射、关联和优先级配置 |
| [API Key 配置文件](guides/api-key-profiles.md) | 创建和管理 API Key 配置文件 |
| [权限管理](guides/permissions.md) | 企业级 RBAC 访问控制配置 |
| [负载均衡](guides/load-balance.md) | 智能路由、故障转移、Key 重试预算与指定 Key 诊断隔离 |
| [成本追踪](guides/cost-tracking.md) | 有界精确时间分析、插件权限隔离、实际模型统计、Fast/Ultrafast 与端点同步价格、缓存写入变体、交付状态与最终用量计费、Key 身份可见性 |
| [请求追踪](guides/tracing.md) | 完整请求追踪、正文共享去重、保留策略与备份兼容 |
| [请求覆盖](guides/request-override.md) | 动态修改请求参数 |
| [安全功能](guides/security.md) | IP 访问控制、IP 黑名单和 API Key IP 限制 |
| [提示词保护规则](guides/prompt-protection-rules.md) | 敏感信息过滤和保护 |

### 🤖 AI 编程工具集成

| 文档 | 描述 |
|------|------|
| [Claude Code 集成](guides/claude-code-integration.md) | 配置 Claude Code 使用 AxonHub |
| [Codex 集成](guides/codex-integration.md) | 配置 Codex、请求头、页面上下文命名空间、实时模型目录、按模型卡片补齐推理档位、Persistent 请求配置、原生 Images 兼容性 |
| [OpenCode 集成](guides/opencode-integration.md) | 配置 OpenCode 使用 AxonHub |

### 🔌 API 参考

| 文档 | 描述 |
|------|------|
| [OpenAI API](api-reference/openai-api.md) | OpenAI 兼容接口、首个 token 前的心跳及 Responses 流式错误截断标记 |
| [Anthropic API](api-reference/anthropic-api.md) | Anthropic 兼容 API 接口文档 |
| [Gemini API](api-reference/gemini-api.md) | Gemini 兼容 API 接口文档 |
| [图像生成 API](api-reference/image-generation.md) | 图像生成接口文档 |
| [嵌入 API](api-reference/embedding-api.md) | 向量嵌入接口文档 |
| [重排序 API](api-reference/rerank-api.md) | 重排序接口文档 |
| [Realtime API](api-reference/realtime.md) | WebSocket 入口、示例和渠道配置 |
| [System One API](api-reference/systemone-api.md) | 原生决策推理接口文档 |

### 🛠️ 开发文档

| 文档 | 描述 |
|------|------|
| [开发指南](development/development.md) | 本地开发环境搭建和贡献指南 |
| [请求正文回放](development/request-body-replay.md) | 复现存储、字节复用和写入延迟测量 |
| [Git 工作流](development/git-workflow.md) | 项目的 Git 分支和提交规范 |
| [实体关系图](development/erd.md) | 数据库模型关系图 |
| [转换流程](development/transformation-flow.md) | 请求/响应转换流程详解 |
| [授权编码规范](development/authz-coding-guidelines.md) | 权限相关代码编写规范 |
| [插件开发](development/plugins.md) | 编写插件包、钩子和页面 |

### ❓ 常见问题

| 文档 | 描述 |
|------|------|
| [FAQ](faq/faq.md) | 常见问题解答 |

---

## 🔗 相关链接

- [GitHub 仓库](https://github.com/looplj/axonhub)
- [DeepWiki 文档](https://deepwiki.com/looplj/axonhub)
- [Zread AI](https://zread.ai/looplj/axonhub)

## 🌐 多语言文档

- [English Documentation](../en/index.md)

---

> 💡 **提示**: 如果您是新用户，建议从[快速入门指南](getting-started/quick-start.md)开始，然后阅读[渠道管理](guides/channel-management.md)和[模型管理](guides/model-management.md)来了解核心功能。
