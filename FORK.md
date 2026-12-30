# AxonHub Fork 维护说明

本文记录本仓库相对已合入 upstream 基线仍然存在的、有意保留的功能差异。受众是维护者和 AI coding agents。

本文不是 changelog，也不重复 Git 历史。已经被 upstream 等价吸收的条目应删除；历史原因由提交记录承担。

## 维护契约

1. 只记录当前仍生效且有意保留的行为差异，不记录纯格式化、生成产物噪声、普通 merge commit 或已经完全回滚的改动。
2. 新增、修改或删除 fork 行为时，必须在同一逻辑提交或提交集中更新本文。至少同步更新意图、不变量、代码锚点、验证方式和生命周期。常规冲突解决留在 merge commit；需要新增实现才能保持不变量的兼容修复应紧接 merge 独立提交，连同测试和相关文档一起记录。
3. 合并 upstream 时，以本文的“不变量”为审核标准。不能仅按文件冲突选择 ours/theirs，也不能因为 upstream 出现同名字段就认定已经等价。
4. `长期保留` 表示这是 fork 的产品、运维或兼容性契约；除非明确改变本地策略，否则合并时必须保留。
5. `等待上游吸收` 表示这是通用修复或时效性数据；upstream 具备等价行为和回归测试后，删除本地实现和本文条目。
6. 提交锚点只用于追溯原始思路。最终审核必须检查当前代码，因为后续 merge resolution 可能扩展或移动实现。
7. 本文中的命令是验证索引。执行时仍须遵守 `AGENTS.md`，尤其是未经用户明确要求不得运行 lint 或 build。
8. 面向用户的 fork 能力应同步到仍由 upstream 维护的 `docs/en`、`docs/zh` 入口及各自索引、英文/中文 README 与 `CHANGELOG.md`；不要为了少量 fork 差异恢复 upstream 已迁出的整套部署文档。`README.ja-JP.md` 当前是链接到英文文档的入口，不视为完整日文文档树。纯 upstream 能力进入基线时不重复登记为 fork changelog。

## Upstream 基线

- Fork 分支：`beta`
- Upstream 默认分支：`unstable`
- 本次 upstream merge 的 fork parent：`b2cc1baa657442451e376f3ccec3118feae416f2`
- 本次 upstream merge 的 upstream parent，也是本文比较基线：`877525024e510bb521ba8d3cfbbb38560ecaa28e`
- 本次 merge base：`a3a36e4ee159982825b48f9763606d074d624614`
- 审计范围：`git diff 877525024e510bb521ba8d3cfbbb38560ecaa28e..HEAD`
- 本次合入 3 个上游提交。`db38b3dae` 保留以文本块列表传给 Gemini 的工具结果。`6c4b8dde4` 允许渠道统计在同一周期内失败后重试，保留 U14 的测试流量隔离回归。`877525024` 同步前后端内置模型数据，保留 U19 的目录兼容处理和 U22 的同 ID 模型卡片补档规则。
- 2026-12-30 前一次合入的 `f4448261e` 增加默认关闭的首个 token 前 SSE 心跳。`b18843ca0` 保留 Responses 消息顺序、阶段和工具调用标识，并收紧 Codex WebSocket 增量回放条件。`a3a36e4ee`（PR #3342）与 fork `05f88188a` 的连接池归还修复和竞态测试等价，移除对应的 U23 条目。保留 fork 的 Persistent、Lite、Tool Search、拒答内容、工具结果 namespace 和会话头兼容。
- 2026-12-25 合入的 14 个上游提交覆盖 Amazon Ergo 模型、请求正文大小列、配额恢复后的渠道状态、模型抓取代理、结构化 Responses 流错误、分块事务生命周期、TypeFs 原子写入、模型价格 provider 匹配、Retry-After 溢出、仅终态 web_search_call、OpenCode Console、OpenAI 视频内容下载、unstable 版本/Responses 同族匹配和 HTTP/2 ping 健康检查。保留 fork 的渠道临时禁用、统一 Key 身份、请求 execution 备份、Responses 终态/工具/拒答兼容和 WebSocket 连接池归还不变量；手工 Responses 入站兼容调整与回归测试由 `5dd99a855814c853c14192d0060cd39f09a485a2` 的独立功能提交维护。
- 2026-12-01 合入 28 个上游提交：Responses WebSocket 迁移到 coder/websocket，并修复持续读取、大上传及 turn state；新增 OpenAI/百炼 Realtime 网关、Vertex 混合 API Key/服务账号、插件任务 GraphQL/导航角标/目录检查，收紧用户与角色权限；补全 Gemini 签名、Moonshot 采样、Ollama 参数与响应格式、Codex goal 输出及依赖升级。保留 fork 的会话/工具与原始终态、计费和失败证据、统一 Key 身份、插件授权、实时 Codex 目录及 fork 发布归属。新增 schema 重新生成；Vertex、插件任务统计、Realtime 上下文价格及候选配额的兼容修复紧接 merge 独立提交，不恢复每日 Docker 构建或 Codex 风格预设。
- 2026-11-24 合入 5 个上游提交：插件定时任务、动态 SQL、托管表与页面访问、社区插件源码及发布分发、Claude Code OAuth 模型获取，以及 Ollama 的 seed/frequency_penalty/presence_penalty 参数。保留插件授权交集、Owner 管理边界、统一 Key 发现和禁用过滤、Codex 实时目录、部署前缀及 fork 发布归属；新增 schema 重新生成，不恢复每日 Docker 构建或 Codex 风格预设。模型同步和社区插件 workflow 的进一步兼容修复紧接 merge 独立提交，无整项 fork 能力等价吸收。
- 2026-11-23 合入 19 个上游提交：模型批量导入及参考价格同步、保存默认汇率、渠道定时禁用/恢复、URL 前缀、插件网关中间件和独立注册表、动态 Codex 客户端版本、Guardian 父请求关联、透传推理强度映射、手工 GC 事务修复、Ollama 工具终态及依赖升级。保留 Key 身份与配额禁用所有权、候选去重/重试预算、档位和上下文价格、实时 Codex 目录及原始响应/费用语义。URL 前缀的 fork 登录/更新兼容修复在合并后独立提交；已删除的快照、风格预设和每日 Docker 构建不恢复。
- 2026-11-19 合入 5 个上游提交：渠道模型端点价格同步及缓存写入变体价格、折叠配额的多 Key 平均用量、工具参数提示词保护、Gemini 流中错误与 Grok 4.x 参数过滤。保留 fork 的档位/上下文/定时价格、统一 Key 发现及实时 Codex 目录入口；价格同步的 fork 兼容修复在合并后独立提交。每日 unstable Docker 构建及 Codex 风格预设继续保持删除，无整项 fork 能力吸收。
- 2026-11-18 继续合入 3 个上游提交：Ollama 流按请求选择 NDJSON 解码并透出错误行；新增独立的非流式总时限、流式总时限和上游流空闲时限，支持 HTTP 与 WebSocket。保留 fork 的 transport 错误标记、终态后费用、原始诊断及会话身份；不恢复 Codex 风格预设或每日 unstable Docker 构建。沿用中英 request-processing 的超时迁移说明，无整项 fork 能力吸收。
- 2026-11-18 合入 8 个上游提交：非流式异常终态优先于工具调用、Copilot 推理签名与 Gemini 回放保真、流分块按推进次数记录、OpenRouter 推理摘要，以及前端/桌面依赖和赞助商文档更新。保留 fork 的终态错误、原始诊断、费用、Lite/session 和工具 namespace；Codex 风格预设及每日 unstable Docker 构建继续保持删除。仅异常终态优先工具调用的子语义与上游等价，无整项 fork 能力吸收。
- 2026-11-16 合入 15 个上游提交：JSONB 非法 surrogate 修复、OAuth 后台刷新退避与永久错误停刷、Codex 配额 401 分类、Anthropic 搜索工具版本/参数、内容过滤终态、stop 数组转换开关、长列表滚动，以及模型/插件目录和依赖更新。保留 Codex 显式转换、Tool Search、失败终态、1.5 execution 备份和 retained thread 保护；每日 unstable Docker 构建继续保持删除。无整项 fork 能力等价吸收。
- 2026-11-14 合入 11 个上游提交：请求正文去重、逐 Key 配额和耗尽禁用、NeuralWatt 每日额度、System One 兼容端点、Codex HTTP 启动项/页面输出规范化、JSON object 输入提示、WebSocket 错误和非流式终态映射，以及 Gemini 集成测试依赖更新。`7af565b5`（PR #2999）已等价吸收正文分块、尾部复用和写入查询优化，删除 U23；fork 的 1.5 execution 备份及 retained thread 保护分别归入 F05/F06。保留 Key 身份/路由、HTTP 与 WebSocket 工具语义及失败证据。
- 2026-11-13 合入 6 个上游提交：响应头与请求终态合并持久化、第三方 Codex HTTP 模型目录、HTTP 页面插件随机 ID 修复及赞助商说明。保留正文分块、失败终态原始证据、敏感头脱敏和流式用量计费；fork 额外终态分支同步传递响应头。无整项 fork 能力等价吸收。
- 2026-11-12 合入 4 个上游提交：共享模型查询缓存、Claude 指定重置额度、无可用 API Key 时返回错误，以及每日用量卡插件注册。保留统一 Key 选择和身份记录、模型库回退的档位计费，以及请求正文分块去重；无整项 fork 能力等价吸收。
- 2026-11-11 继续合入 `20970e0c`：请求列表新增指标颜色设置和包含首字延迟的总吞吐量显示。保留 Fast/Ultrafast 标记、Key 别名与权限、流式/非流式说明；本次没有修改计费或请求路由。
- 2026-11-11 合入 11 个上游提交：桌面端 Key/渠道/模型管理、DeepSeek 余额配额、配额背压备用渠道、HTTP/2 reset/GOAWAY 分类、Gemini 工具提示用量、OIDC 回调、插件页面权限和请求身份缓存，以及共享前端构建、发布下载表和 Go 1.27.4。保留工具结果 namespace、统一密钥身份和重试规则、邀请限流及 fork 发布归属；配额备用队列与发布链的进一步衔接按维护契约独立提交。
- 2026-11-10 合入 12 个上游提交：独立桌面端、渠道模型别名预览及别名设置入口、无 call_id 的普通工具结果名称保留、Gemini 工具结果 JSON Schema 引用保护、插件解包去除 fsync 和依赖更新。保留统一密钥管理、Key 身份及重试配置、automation_update 特例和已完成的旧字段清理；生成文件以合并后的 schema 为准，没有整项 fork 能力等价吸收。规则目录采用上游 `.agents/rules/`，Fork Workflow 约束继续保留。

本文记录固定的 merge 输入，不要求 merge commit 在自身内容中记录自身 SHA。`upstream/unstable` 后续移动不改变本文基线；尚未合入的新 upstream commit 不应被反向记录为 fork 功能。

每次完成 upstream merge 后，必须在同一提交中：

1. 将上述 fork parent、upstream parent 和 merge base 更新为新值。
2. 重新检查所有 `等待上游吸收` 条目，删除已经等价吸收的条目。
3. 检查所有 `长期保留` 不变量是否仍成立，并更新移动过的代码和测试锚点。
4. 用新的 upstream parent 重新生成最终树差异，而不是沿用旧审计结论。

常用审计命令：

```bash
git status --short --branch
git show -s --format='%H %P %s' HEAD
git diff --stat <upstream-parent>..HEAD
git diff <upstream-parent>..HEAD -- <path>
git show <commit>
git show --remerge-diff <merge-commit>
```

## Fork 发布版本

- 上游版本取已合入的 upstream parent 所包含的发布标签。当前基线包含 `v1.0.0-rc.6`（`8f550466`），源码中的 `internal/build/VERSION` 仍为 `v1.0.0-beta9`，不用于确定发布基线。
- 维护者在目标提交上创建并推送 `<upstream-version>-fork.<N>` 标签。上游版本变化时从 `fork.1` 开始，同一上游版本按已发布的最高修订号递增。发布前核对远端标签和 GitHub Releases，确认候选版本尚未占用。
- `.github/workflows/stable-fork-release.yml` 校验新标签格式，从推送事件读取版本和提交。工作流不查询上游最新版本、不计算修订号，也不创建或推送标签。

## 长期保留

### F01 Fork 发布、更新和外部资产归属

- 仅新推送的 fork 版本标签触发打包。普通分支推送、上游原版标签、标签移动或删除均不发布。Docker、服务端、可选桌面端和 Helm 只接受工作流调用，统一检出标签事件的 `github.sha`，使用 `github.ref_name` 作为版本。正式版走 stable 通道并更新 `latest`，beta/rc（兼容 `rc2` 与 `rc.6`）走 beta 通道并更新 `beta`。同通道 Docker 发布串行，修复 manifest 时可在原标签运行中重跑对应任务。合并上游时不要恢复独立分支、通用 `v*` 或手动打包入口。定位：`git log -S'Validate fork release tag' -- .github/workflows/stable-fork-release.yml`。回归：`frontend/src/config/external-urls.test.mjs`。用户说明：中英 quick-start、索引、README 和 `CHANGELOG.md`。
- 2026-11-24 社区插件源码整合：`community-plugins.yml` 在 fork 的 `beta` 推送时执行插件测试；向官方插件仓库发送发布事件仅允许 `looplj/axonhub` 的 `unstable` 推送，fork 沿用官方市场索引。此项是维护者发布边界，不新增 fork 插件发布目标或凭据。说明：中英 development/plugins；静态验证 push 分支及 dispatch 的仓库、事件和分支条件。独立修复定位：`git log -S"github.repository == 'looplj/axonhub'" -- .github/workflows/community-plugins.yml`。
- 2026-11-18 i18next 27 类型兼容：时间范围组件保留泛型 period 值，仅把动态翻译键收敛为 `string`；用量卡片的翻译函数参数复用 `TFunction`。不改翻译内容、时间范围或币种格式。代码：`frontend/src/components/time-period-selector.tsx`、`frontend/src/features/dashboard/components/token-stats-card.tsx`；定位：`git log -S'const labelKey: string' -- frontend/src/components/time-period-selector.tsx`；验证：`cd frontend && pnpm exec tsc --noEmit -p tsconfig.app.json` 与原有诊断基线比较无新增，`node --test src/lib/i18n.test.mjs` 验证既有币种格式。
- 2026-11-16 TypeScript 6 开发兼容：删除 app/root tsconfig 的冗余 `baseUrl`，`@/*` 继续按既有相对 paths 映射；密钥弹窗 VM 测试显式设定 `esModuleInterop: false`，保持原 CommonJS stub 契约。这是维护者配置，不新增用户功能。代码/验证：`frontend/tsconfig.app.json`、`frontend/tsconfig.json`、`frontend/src/features/channels/data/api-key-management-dialog.test.mjs`；定位：`git log -S'esModuleInterop: false' -- frontend/src/features/channels/data/api-key-management-dialog.test.mjs`；`cd frontend && node --test src/features/channels/data/api-key-management-dialog.test.mjs`。
- 2026-11-16 采用 `a17831df`/`42765b69` 的 artifact action 更新：共享前端上传与服务端/桌面下载同步升级，保留完整 fork tag、下载表唯一写入者、签名开关和 fork 仓库归属；不恢复独立每日镜像发布。
- 2026-11-16 维护者确认移除每日 unstable Docker 构建：删除独立 workflow 及共享构建中的 unstable 模式、日期版本和专属输入；仅保留 release/test 模式。旧 `unstable`/日期镜像标签不再刷新，正式版本及 `beta`/`latest` 镜像继续随发布更新；合并上游时不得恢复定时构建。当前变更定位：`git log --diff-filter=D -- .github/workflows/docker-unstable.yml`；用户说明：中英 quick-start；验证：`cd frontend && node --test src/config/external-urls.test.mjs`。
- 2026-11-11 整合 `7def6e43` 的共享前端构建和下载表：前端构建固定到发布标签对应的提交，保留 fork 仓库外链；`stable-fork-release.yml` 允许被调用的 artifact job 使用 `actions: write`。服务端及可选桌面上传完成后，只有 `release.yml` 更新下载表，保留原正文且重复运行不重复插入。没有桌面公钥时也提供 Server 下载表，Docker Hub 链接跟随实际镜像配置，fork 不展示 upstream Homebrew。代码/回归：`.github/workflows/release.yml`、`.github/workflows/desktop-release.yml`、`.github/workflows/stable-fork-release.yml`、`scripts/release-download-notes.py`、`scripts/release_download_notes_test.py`、`frontend/src/config/external-urls.test.mjs`；用户说明：中英 quick-start；独立修复定位：`git log -S'write-download-notes: false' -- .github/workflows/release.yml`。验证：`python3 scripts/release_download_notes_test.py`；`cd frontend && node --test src/config/external-urls.test.mjs`。未新增 GHCR 发布任务，不能仅根据旧通知文本认定镜像已发布。
- 2026-11-10 桌面端整合：采用 `16084817` 的独立模块和打包 workflow。桌面端沿用调用方的完整发布标签和共享前端产物；桌面更新及上传仓库读取 `AXONHUB_RELEASE_REPOSITORY`，缺省为本 fork，公钥只读取 `MYGO_UPDATER_PUBLIC_KEY`，不使用 upstream 的公钥。无公钥时省略整个 updates 配置并跳过自动桌面发布，不阻断原服务端/Docker 发布；启用发布还需配置匹配的 `MYGO_UPDATER_PRIVATE_KEY` Secret。当前未配置这对凭据，未发布或验证签名桌面制品。代码/回归：`.github/workflows/release.yml`、`.github/workflows/desktop-release.yml`、`cmd/axonhub-desktop/mygo.config.ts`、`frontend/src/config/external-urls.test.mjs`；用户说明：中英 quick-start。当前独立修复定位：`git log -S'vars.MYGO_UPDATER_PUBLIC_KEY' -- .github/workflows/release.yml`。不注入 server `BuildTime`，避免内嵌管理页把桌面程序当作 server ZIP 更新目标。
- 2026-10-27 独立整合：采用 upstream `docker-build.yml` 复用与分架构缓存，同时保留自定义 Docker Hub、fork 更新仓库/通道、标签提交检出、manifest 幂等重试；PR 目标为 beta 且不传凭据或推送镜像。当前变更定位：`git log -S'dockerhub_image:' -- .github/workflows/docker-build.yml`；回归 `frontend/src/config/external-urls.test.mjs`。
- 生命周期：`长期保留`
- 原始意图：fork 的 release、Docker/Helm 制品、更新检查、问题链接和 fork 自有模型目录增量必须属于当前 fork，不能静默回落到 `looplj/axonhub` 的版本、镜像或额外模型数据。
- 必须保持：`beta`/`stable` fork 发布通道独立；多架构 manifest 和 Helm 默认镜像属于 fork；版本比较识别 fork 后缀和 upstream prerelease；Docker 镜像随版本发布更新，不运行每日 unstable 构建；fork tag、二进制 Release 和多架构 Docker 发布全部成功后，通过仓库 Secrets `TELEGRAM_BOT_TOKEN`、`TELEGRAM_CHAT_ID` 发送一次非阻塞中文 Telegram 通知；通知使用 HTML、emoji 和发布 hashtag，展示版本、发布通道、提交、GHCR 与 Docker Hub 的 Bash 拉取命令及相关链接，并关闭链接预览；仓库、release 和 issues URL 可由构建环境覆盖且默认指向 `shay-wong/axonhub`；fork 自有模型增量由后端内嵌 `catalogdata/models.json` 承载，不再依赖浏览器直连仓库目录；定时模型目录同步从 fork 的 `beta` 分支运行，并将更新 PR 提交到 `beta`，不能依赖 fork 中不存在的 `unstable` 分支。
- 代码锚点：`.github/workflows/stable-fork-release.yml`、`.github/workflows/docker-publish.yml`、`.github/workflows/docker-build.yml`、`.github/workflows/helm-chart.yml`、`.github/workflows/sync-model-developers.yml`、`.goreleaser.yml`、`deploy/helm/values.yaml`、`scripts/sync/sync-model-developers.js`、`internal/build/info.go`、`internal/server/biz/version.go`、`internal/server/biz/catalog.go`、`internal/server/biz/catalogdata/models.json`、`frontend/src/config/external-urls.ts`。
- 提交锚点：`fc687607`、`de2aa90a`、`6b147cbb`、`cee45b4b`、`b77f8e5f`、`47ffb508`、`ce626e28`、`923482f8`、`a94eb373`。
- 合并审核：重点检查 workflow 中 repository owner、tag、`latest`/`beta` manifest、Chart image、Telegram 通知依赖与 Secrets 名称、模型目录同步的 checkout/base 分支、`AXONHUB_UPDATE_CHANNEL`、前端外链和后端内嵌模型增量；不要接受重新硬编码 upstream 仓库、恢复已删除的每日 unstable Docker 构建、把 fork workflow 的源码分支改回 `unstable`，或丢失 fork `catalogdata/models.json` 的变更。
- 吸收/删除条件：只有在 upstream 提供完全仓库无关的发布、更新和目录来源机制，且本 fork 不再需要本地默认值时才能删除。
- 本次上游整合：`4910da2c` 的数字 prerelease 比较替代旧正则规范化；更新、回滚和迁移器的 `CompareVersions` 必须共用 fork-aware 排序，保留同一基础版本下 fork 修订递增及 beta 通道包含 rc 的既有规则。
- 验证：`go test ./internal/server/biz -run 'TestSelectLatestGitHubRelease|Test.*Version'`；`cd frontend && node --test src/config/external-urls.test.mjs`；静态检查 workflow、模型目录同步的 checkout/base 分支、Telegram 通知依赖/Secrets 和 Helm 默认镜像。

### F02 API Key 稳定身份、别名、权重和路由

- 2026-12-01 Vertex 混合凭据兼容：服务账号稳定引用加入 fork 的统一选择集合，使用默认权重 100；普通 Key 的别名和权重保持不变。八种策略、禁用/到期恢复、请求内失败排除和重试预算共用完整凭据集合，耗尽返回无可用凭据而不 panic；管理弹窗的 API Key 与服务账号独立显示，计数/重读同步，服务账号引用不得重复作为 API Key 展示。生命周期沿用本条；上游完整支持相同权重和重试语义后可吸收。代码：`internal/server/biz/channel.go`、`channel_apikey_provider.go`、`channel_apikey_state.go`、`channel_apikey_strategies.go`（后三者同目录）及统一密钥弹窗/helper。回归及当前变更定位：`git log -S'TestVertexMixedForkSelectionPreservesIdentity' -- internal/server/biz/channel_vertex_fork_compat_test.go`；验证跨 objects/biz/orchestrator/backup/plugin 的 Vertex、Weighted、Failover、ClaudeCodeCatalog、Retry 用例及前端密钥管理/发现测试。用户说明：中英 channel-management。
- 2026-11-24 Claude Code 目录兼容：已保存的禁用 OAuth 凭据不得发起目录读取或刷新；多 Key 发现遇到预设回退继续尝试后续 Key，所有候选都回退时保留回退标记。手动/定时同步的模式贯穿逐 Key 尝试，不能因递归调用误变为交互预览而覆盖已有模型。用户文档：中英 channel-management；代码/验证：`internal/server/biz/model_fetcher.go`、`internal/server/biz/model_fetcher_claudecode_fork_test.go` 及前端模型获取回归。当前独立修复定位：`git log -S'lastFallback' -- internal/server/biz/model_fetcher.go`。
- 2026-11-10 模型别名预览整合：采用上游 `19a0984f` 的分组预览和设置跳转，保留立即加载的统一密钥弹窗。独立修复把 Key 别名/权重及 `retryPerAPIKey` 纳入离开编辑器前的未保存确认，取消保留编辑，确认丢弃后按已保存渠道重新载入。回归：`frontend/src/features/channels/components/channel-model-alias-navigation.test.mjs`；用户说明：中英 channel-management；当前独立修复定位：`git log -S'apiKeyConfigsDirty || Object.keys(dirtyFields).length > 0' -- frontend/src/features/channels/components/channels-action-dialog.tsx`。
- 2026-11-10 整合请求配置快照及 402/520 快速换渠道：每个请求沿用开始时读取的重试策略，继续先按本地规则轮换未失败 Key；不能轮换时，402/520 不再遍历同渠道模型别名。429 缺少 Retry-After 时的 20 秒渠道降权是上游路由能力，不修改本地 Key 临时禁用/恢复时间。
- 2026-11-04 统一密钥弹窗：禁用 Key 图标与菜单复用 `channels-api-key-management-dialog.tsx`，删除独立禁用弹窗；详情未返回前立即显示加载壳，加载失败可重试且禁止凭据修改。保留原因/错误码、临时恢复倒计时、单个/批量/全部恢复、OAuth 恢复但不可复制/测试/删除、Vertex 绑定和最后 Key 保护，不用旧测试结果覆盖已恢复状态。代码：`components/channels-dialogs.tsx`、`components/channels-columns.tsx`（均在 `frontend/src/features/channels/`）；回归：`frontend/src/features/channels/data/key-management-entry.test.mjs`、`api-key-management.test.mjs`、`disabled-api-key-dialog-contract.test.mjs`（后两者同目录）。用户文档：中英 channel-management 的统一密钥管理章节。当前变更定位：`git log -S'loadError' -- frontend/src/features/channels/components/channels-api-key-management-dialog.tsx`。
- 2026-11-03 整合 `9142eb6a` 的渠道响应超时：`responseTimeout` 与 `retryPerAPIKey` 独立保存、回读和复制；每次选定渠道后解析超时，不改变失败 Key 排除或重试预算。前端全局默认值从既有 `retryPolicy` 响应包装读取。
- 2026-10-27 已确认：整合 `c31867e0` 时保留请求内失败 Key 排除；渠道显式配置 `retryableStatusCodes: [429]` 仍只轮换未失败 Key，耗尽后换渠道，不重复失败 Key。仅无法进入 Key 轮换的路径沿用上游显式 429 同渠道重试；次数上限与 `retryPerAPIKey` 不变。回归：`TestExplicit429RetriesNeverReuseFailedKeys`，独立提交定位 `git log -S'TestExplicit429RetriesNeverReuseFailedKeys' -- internal/server/orchestrator/retry_per_apikey_test.go`；中英渠道指南与编辑器提示同步。
- 请求日志别名展示：列表及执行详情优先使用执行时保存的 `channelAPIKeyName`，空白/缺失时回退 `keyN`，详情保留安全尾号；列表仅向拥有 `write_channels` 的用户请求别名，不读取完整凭据或用当前 Key 顺序反查历史。旧记录缺少别名快照不回填。代码/回归：`frontend/src/features/requests/utils/execution-request-headers.ts` 及同名 `.test.mjs`、`data/requests.ts`、`components/requests-columns.tsx`、`components/request-detail-content.tsx`；当前变更定位：`git log -S'formatExecutionAPIKeyLabel' -- frontend/src/features/requests/utils/execution-request-headers.ts`。用户说明在中英文 channel-management 指南。
- 统一策略：一个 `apiKeyStrategy` 选择器，支持 upstream 六种策略及 fork `weighted_sticky` / `failover`。2026-11-10 按维护者要求采用上游字段契约，删除旧 `apiKeySelectionStrategy` 的对象、GraphQL、前端与调度回退，不新增 JSON 自动转换；旧数据库/备份中的未知字段按标准解码忽略，缺少统一字段时回到 sticky，需要继续加权/故障转移的旧渠道应重新选择并保存。所有 provider 读取同一标准化可用 Key 集、遵守请求内失败排除，不回退已禁用 Key；fixed / 成功轮询的临时替补不移动全局游标。共享状态仅跨进程内渠道缓存重载，不跨服务重启。
- 2026-10-27 重试决策替代旧自动预算下限：新增 `retryPerAPIKey`，nil/false（包括旧渠道）遵守渠道显式 `maxSingleChannelRetries` 或全局次数；true 时有效预算取配置次数与可用 Key 数减一的较大值。全局禁用始终优先，失败 Key 排除与预算开关分开，Key 耗尽不循环。UI 仅在可确定配置且 `重试次数 + 1 < 可用 Key 数` 时警告，未知全局设置不猜测。升级需显式开启才能恢复旧自动扩展预算。代码：`internal/server/biz/channel_apikey_strategies.go`、`internal/server/biz/channel_apikey_state.go`、`internal/server/biz/channel_settings.go`、`internal/server/orchestrator/outbound.go`、`llm/pipeline/pipeline.go`；真实 pipeline 回归 `internal/server/orchestrator/retry_per_apikey_test.go`。用户文档：`docs/en/guides/channel-management.md`、`docs/zh/guides/channel-management.md`、两语言 load-balance 指南/索引/README 与 `CHANGELOG.md` 同步。当前独立功能提交定位：`git log -S'RetryPerAPIKey' -- internal/objects/channel.go`。
- Vertex 凭据整合：采用 `ae491d69` 的项目/区域绑定与 `de5f9039` 的第三方 Codex 凭据、目录修复。Vertex Key 必须进入同一结构化 Key 身份集合，编辑/删除/保留最后一把 Key 时保留项目、区域、别名和权重；模型发现逐 Key 匹配绑定，跳过禁用 Key、失败才继续、首成功停止。回归：`internal/objects/channel_test.go`、`internal/server/biz/channel_apikey_test.go`、`internal/server/biz/model_fetcher_test.go`、`frontend/src/features/channels/components/channels-action-dialog-model-discovery.test.mjs`。用户文档：`docs/en/guides/channel-management.md`、`docs/zh/guides/channel-management.md`；独立兼容变更定位：`git log -S'TestChannelCredentialsVertexKeysPreserveStructuredIdentity' -- internal/objects/channel_test.go`。
- 本次上游整合：`6115ae80` 的模型发现 header overrides、`a416de23` 的 Zhipu/ZAI raw URL 与 `/v1` relay 修复保留；仍按可用 Key 顺序尝试并在首次成功后停止，不恢复全量 Key 探测。

- 本次上游整合：`65c65807` 在模型同步落库前重读渠道，保留拉取期间新保存的手动模型；此前按可用 Key 顺序发现、首个成功即停止的本地逻辑继续保留。
- 生命周期：`长期保留`
- 原始意图：一个 channel 可以管理多个 upstream API Key，并在不泄露完整 secret 的前提下识别、测试和按权重路由每个 Key。
- 必须保持：优先读取 `apiKeyConfigs`，兼容旧 `apiKey`/`apiKeys`；Key 去重且非正权重归一为 `100`；编辑、导入、删除或重排 Key 时按 Key 身份保留对应别名和权重；支持 `sticky`、`weighted_sticky` 和 `failover`；API-key quota 预检与 checker 使用同一归一化 Key 集合；日志和 UI 只显示别名及安全后缀；失败重试优先排除当前 Key 并轮换同一 channel 的其他可用 Key；模型发现允许选择一个可用 Key，并仅在该 Key 失败时按顺序尝试其他 Key，首个成功后立即停止，自动同步同样跳过已禁用 Key 且不遍历成功后的 Key。
- 代码锚点：`internal/objects/channel.go`、`internal/server/biz/channel_apikey_identity.go`、`internal/server/biz/channel_apikey.go`、`internal/server/biz/channel_apikey_provider.go`、`internal/server/biz/model_fetcher.go`、`internal/server/biz/model_fetcher_test.go`、`internal/server/biz/provider_quota.go`、`internal/server/biz/provider_quota_url_test.go`、`internal/server/orchestrator/retry.go`、`frontend/src/features/channels/data/api-key-display.ts`、`frontend/src/features/channels/data/channel-input.ts`、`frontend/src/features/channels/data/channel-config.test.mjs`、`frontend/src/features/channels/components/channels-action-dialog.tsx`、`frontend/src/features/channels/components/channels-api-key-management-dialog.tsx`。
- 提交锚点：`d6e092ba`、`2909ddaa`、`88980c6e`、`1a69f0c4`、`31b3ad18`、`d53787b1`。
- 合并审核：区分“Key 路由能力”和下文等待 upstream 吸收的“禁用/恢复修复”；upstream `1823ec34` 的统一密钥管理弹窗必须优先读取 `apiKeyConfigs`，导入或删除 Key 时保留已有别名和权重；`modelProtocols`、`apiKeyStrategy` 与 `providerQuota` 等设置共用增量 settings patch，不能互相覆盖；提交/删除边界规范化 Key 时必须按身份恢复别名与权重；ZenMux `managementApiKey` 只用于服务端配额查询，必须与结构化 inference Key 并存；不恢复已经删除的旧策略字段或双字段回退，不把结构化配置降级回无权重字符串数组，也不得把完整 Key 加入日志或 GraphQL 非敏感字段。
- 吸收/删除条件：只有 fork 明确放弃多 Key 权重策略，或 upstream 提供等价的稳定身份、路由算法、兼容迁移和脱敏展示时才能删除。
- 验证：`go test ./internal/server/biz ./internal/server/orchestrator -run 'APIKey|ProviderQuota|Weighted|Failover|Retry'`；`cd frontend && node --test src/features/channels/data/api-key-display.test.mjs src/features/channels/data/channel-input.test.mjs`。

### F04 Fast/Ultrafast tier 识别、计费、价格表和展示

- 2026-12-01 Realtime 价格兼容：复用 fork 的 `usage_context`，所有已配置模态按同一总 `PromptTokens`（含缓存）选择费率，再按各自计费量计算；输出量不参与选档。Realtime 保留上游严格正数校验，普通模型零价和 nullable 缓存聚合规则不变。基础、档位和 schedule 的 Realtime 价格码在表单中完整往返；代码：`internal/objects/price.go`、`internal/server/biz/cost_calc.go`；回归/定位：`git log -S'TestComputeRealtimeUsageCostContext' -- internal/server/biz/cost_calc_realtime_test.go`，以及 `internal/objects/realtime_price_test.go`、前端 model-price-form 测试。用户说明：中英 api-reference/realtime；验证 `go test ./internal/objects ./internal/server/biz -run 'Realtime.*Context|RealtimePrice|ComputeUsageCost_Realtime'`。
- 2026-11-19 采用 `4af46665` 的可选端点价格同步；锁内合并必须保留现有 `ServiceTierPrices`，同价同步不能创建冗余版本。缓存写入仅有 5m/1h 变体时，汇总 `Pricing.mode` 在 GraphQL 读写中为 `null`，普通项和变体本身仍必须有有效 mode；表单的档位、上下文和定时价格完整往返。代码/回归：`internal/server/biz/channel_price.go`、`channel_model_sync_test.go`、`internal/server/gql/price.graphql`、`price.resolvers.go`、`price_context_test.go`、`frontend/src/features/channels/data/model-price-form.ts` 及同名测试。当前独立修复定位：`git log -S'TestVariantOnlyPriceGraphQLRoundTrip' -- internal/server/gql/price_context_test.go`；验证：渠道价格同步、GraphQL price roundtrip 和前端 pricing/form tests。用户说明见中英 cost-tracking。

- 2026-11-23 采用 `0a08d6451` 保存默认汇率：使用浏览器已保存的有效默认值，未保存时回退 `7.14`，普通输入不自动修改默认值。统一价格 helper 继续以 `multiplier * exchangeRate` 同时缩放基础、服务档位和上下文价格，保留定时价格与缓存写入变体。汇率与系统显示币种独立；USD 原价可保存为 `1`，已有价格不自动改写。回归：`frontend/src/features/channels/data/model-price-exchange-rate.test.mjs`；用户说明见中英 cost-tracking 指南。
- 交付与计费分离：维护者确认采用 `3dcfa3ce` 至 `a946fca4` 的交付确认和最终用量证据。主 request 的 completed 需要成功写出终态；execution 完成与最终用量落库独立，不因交付失败丢失已确认费用。Chat/Responses/Anthropic 中间 usage 不计费；保留 `UsageLogEligible` 防重复与 requested/applied/override/policy 档位优先级。尾流异常同样保留原始 body、ID、tier 和最终 usage。独立兼容回归：`internal/server/orchestrator/stream_tail_fork_test.go`、`llm/pipeline/delivery_fork_compat_test.go`；定位：`git log --all -- internal/server/orchestrator/stream_tail_fork_test.go`。
- 原始响应保真整合：上游默认 Responses identity/transport 保真路径不能绕过已开启的 `InjectUsageCost`；JSON/SSE 仅回填本地费用字段，保留原始 ID、未知扩展及数值精度，继续使用实际渠道模型和相同 tier 优先级。显式 PassThroughBody 仍保留其既有原样语义。回归/当前变更定位：`git log -S'TestResponsesIdentityPreservesInjectedCost' -- internal/server/orchestrator/responses_identity_cost_test.go`。
- 原生 WebSocket 整合：新增 `openai/responses-ws` 必须同时进入 `OpenAIServiceTier` 和 orchestrator 的档位识别分支，保留出站参数、SpeedMode、requested tier 及 Codex override。回归：`TestOpenAIServiceTierWebSocketForkCompatibility`、`TestWebSocketServiceTierTracking`；当前独立变更定位：`git log -S'TestWebSocketServiceTierTracking' -- internal/server/orchestrator/service_tier_test.go`。
- 模型库兜底整合：采用 `cc1c7e5d` 的渠道无价格时查询模型库逻辑，但新增分支同样调用 `ComputeUsageCostForServiceTier`，保证 API `usage.cost` 与落库使用相同倍率和 provider tier 优先级。显式渠道价格优先；模型库目前仅提供固定输入/输出/缓存单价，不包含 context 阶梯、schedule 或独立 tier 价格。倍率仍精确匹配实际渠道模型 ID，不因去除推理后缀扩大范围。回归/独立提交定位：`git log -S'TestUsageCost_ModelLibraryFallbackServiceTier' -- internal/server/biz/usage_cost_model_library_tier_test.go`。
- 生命周期：`长期保留`
- 原始意图：准确识别 Codex/OpenAI/Anthropic 的 Fast 与 Ultrafast 请求意图和 provider 实际应用的 tier，并用正确价格计费、持久化和展示。
- 必须保持：request intent、provider-applied tier 和 request-derived pricing override 分开建模；Codex `priority`、`ultrafast` 只在 provider tier 为空或 default 时覆盖计费，且分别使用独立价格 key；OpenAI `fast` 在计费、价格导入和请求展示中等价于 `priority`；明确的非 default provider tier 优先；Anthropic `speed=fast` 使用 Fast price key；显式 `ultrafast` 原样转发；独立档位价格优先，部分覆盖中缺少的项继续继承有效基础价；已接收完整终态响应时，即使客户端随后取消或超时，也必须持久化 usage 和费用，且 completed execution 不得残留取消错误或失败状态码；定时价格表保留 prompt cache variants；请求列表分别展示 Fast 与 Ultrafast，并在移动端默认隐藏高密度列；列偏好迁移保留 v2 拆分列到 v3 合并列的既有语义，再把 v3 `usage` 等价展开为当前 `tokens`、`readCache` 和 `writeCache`。
- 官方倍率更新（2026-10-13）：依据 [OpenAI API 价格](https://developers.openai.com/api/docs/pricing)，精确匹配渠道实际模型 ID：`gpt-6-astra`、`gpt-6.1-sol` 缺少 Ultrafast 价格时使用有效 Fast × 3，Fast 也缺少时使用有效基础价 × 6；这两个模型及 `gpt-6-sol`、`gpt-6-luna`、`gpt-5.6-sol`、`gpt-5.6-terra`、`gpt-5.6-luna` 缺少 Fast 价格时使用有效基础价 × 2。不对别名、前缀、未来模型泛化。2026-11-10 取消其他模型的 Ultrafast × 2 猜价：没有显式 Ultrafast 价格时仍保存用量，但费用留空且不注入 `usage.cost`，不能伪装为零费用；显式零价仍是有效价格。不得静默覆盖自定义价格或重算历史。定时价格先选基础价，再应用上述规则。当前变更定位：`git log -S'TestComputeUsageCostForServiceTierOfficialRatios' -- internal/server/biz/cost_calc_test.go`。
- 未定价沿用现有配额语义：token 配额仍累计，费用配额不累计空费用。依赖费用限额的部署需要显式定价；回归：`internal/server/biz/usage_cost_ultrafast_test.go`。
- 长上下文计价：新增 `usage_context`，复用 `usageTiered.tiers`，以总 `PromptTokens`（含缓存）选择费率，再按该项实际用量整项计价；阈值包含边界，输出量不参与选档，原 `usage_volume`/`usage_tiered` 语义不变。基础、服务档位、schedule 和 cache-write variants 都必须走同一选择逻辑，API usage.cost 与落库费用一致。目录导入优先用明确 `cost.tiers` context 阈值，仅缺少时兼容 `context_over_200k`；Astra 的明确 272000 不能被旧字段误降为 200000。独立档位 context 价格优先，只有上述已核实 Fast 模型及 Astra/6.1 Sol Ultrafast 才可由基础逐项长/短比例补全。已有固定价格保持原样，用户重新导入保存后启用，不自动迁移历史。GraphQL enum、前端 schema/editor、form/JSON 往返、备份校验必须同步支持。代码锚点：`internal/server/gql/price.graphql`、`frontend/src/features/models/data/providers.schema.ts`、`frontend/src/features/channels/data/model-price-catalog.ts`、`frontend/src/components/model-price-editor.tsx`、`internal/server/backup/restore.go`；验证：`go test ./internal/server/biz -run 'TestComputeUsageCost_Context'` 及 catalog/form tests；当前变更定位：`git log -S'PricingModeContext' -- internal/objects/price.go`。
- 代码锚点：`llm/service_tier.go`、`internal/server/orchestrator/service_tier.go`、`internal/server/orchestrator/request.go`、`internal/server/orchestrator/outbound.go`、`internal/server/orchestrator/orchestrator_streaming_test.go`、`internal/objects/price.go`、`internal/ent/schema/request_execution.go`、`internal/ent/schema/usage_log.go`、`internal/server/biz/cost_calc.go`、`internal/server/biz/cost_calc_test.go`、`internal/server/biz/usage_log.go`、`frontend/src/features/channels/data/model-price-form.ts`、`frontend/src/features/channels/components/channels-model-price-dialog.tsx`、`frontend/src/features/requests/utils/service-tier.ts`、`frontend/src/features/requests/utils/column-visibility.ts`、`frontend/src/features/requests/components/requests-columns.tsx`、`frontend/src/features/requests/components/requests-table.tsx`、`frontend/src/features/requests-mobile-columns.test.mjs`、`frontend/src/locales/en/requests.json`、`frontend/src/locales/zh-CN/requests.json`。
- 用户文档：`docs/en/guides/cost-tracking.md`、`docs/zh/guides/cost-tracking.md`；当前用户影响记录在 `CHANGELOG.md` 的 `Unreleased`。
- 提交锚点：`d4793bf7`、`7c45f58e`、`251b8770`、`f155d3d8`、`822da75c`、`8c64997f`；相关 merge resolution：`864c15a3`、`ee209fd8`；本次 Ultrafast 支持可用 `git log -S'ServiceTierUltrafast' -- llm/service_tier.go` 定位；本次 v6 列偏好迁移可用 `git log -S'REQUEST_COLUMN_VISIBILITY_STORAGE_VERSION = 6' -- frontend/src/features/requests/utils/column-visibility.ts` 定位；本次完整流取消后的 usage 持久化修复可用 `git log -S'CanceledAfterResponsesCompletionPersistsUsage' -- internal/server/orchestrator/orchestrator_streaming_test.go` 定位；upstream 价格导入/导出与 service-tier 映射的整合可用 `git log -S'mapSaveInputsToFormData' -- frontend/src/features/channels/data/model-price-form.ts` 定位。
- 合并审核：schema、Ent、GraphQL、backup、billing 和 UI 必须作为一个行为链审核；禁止让 request-side Fast 意图覆盖 provider 明确返回的其他 tier，也不能让完整终态响应后的客户端取消撤销 usage eligibility；生成文件冲突应修改 schema 后重新生成。Upstream `5ac75028` 新增跨 API 格式的 `usage.cost` 注入，`0210b151` 又允许 object-shaped cost；两者都必须复用落库时相同的 requested/applied/override/policy 决策，不能退回无 tier 的基础价格。Upstream `359cf840` 已重构请求表布局，`d6ed9c62` 已虚拟化价格卡片，`d1140628` 和 `24145b38` 又加入 cache rate 与列排序，`48e8b714` 新增价格 JSON 导入/导出；合并后仍须保留 Fast 列、拆分 cache 列与旧列偏好迁移，并让虚拟化卡片及导入/导出完整承载 service-tier、prompt-cache 和 schedule。
- 吸收/删除条件：只有 upstream 的字段、价格键、计费优先级、备份兼容和 UI 含义全部等价时才能替换本地实现。
- 验证：`cd llm && go test ./transformer/openai ./transformer/openai/responses ./transformer/anthropic`；`go test ./internal/server/biz -run 'TestComputeUsageCostForServiceTier'`；`go test ./internal/server/orchestrator -run 'TestChatCompletionOrchestrator_Process_CanceledAfterResponsesCompletionPersistsUsage'`；`go test ./internal/server/orchestrator ./internal/server/biz ./internal/server/backup ./internal/server/gql`；`cd frontend && node --test src/features/channels/data/model-price-catalog.test.mjs src/features/channels/data/model-price-form.test.mjs src/features/requests/utils/service-tier.test.mjs src/features/requests-mobile-columns.test.mjs`。

### F05 历史 fork 备份恢复兼容和事务安全

- 2026-11-14 正文去重已由 `7af565b5` 等价吸收，但上游 1.4 只备份 request，fork 1.5 继续包含 execution。完整备份对两种 owner 展开正文，恢复到目标项目重新去重；指纹规范化保留数字精度，重复恢复不新增 execution，仅统计备份不读取正文。保留 `internal/server/backup/request_body_chunks_test.go` 的跨项目、重复恢复和事务回滚覆盖，不接受上游文档中 execution 不在备份范围的表述。
- 2026-11-03 整合 `b9415562` 的大备份上传与 `io.Reader` 解码，保留拒绝尾随数据、1.4/1.5 fork 备份、档位/Key 身份快照和事务回滚；本地恢复回归同步使用 reader，不重新引入整文件预读。
- 本次上游整合：`7ca221d8` 将旧配额执行设置迁移到全局/渠道配额路由设置；新旧备份恢复继续在同一事务中校验配置并重映射渠道 ID，非法旧 JSON、旧 mode 或新 mode 必须回滚，不能因新增迁移路径绕过本地校验。
- 生命周期：`长期保留`
- 原始意图：旧 fork 版本导出的备份必须能在当前版本安全恢复，失败时不能留下半套配置，也不能破坏未包含在恢复载荷中的现有关系。
- 必须保持：旧模型价格 code/variant 可归一化但非法 tier、重复 code 和非递增区间必须拒绝；channel ID 在 model settings、API Key profiles 等引用中正确重映射；未恢复 channel 的关联保留；无效 system config/proxy preset 导致整体回滚；storage policy 优先于旧 `storeChunks`；proxy preset 保存和删除前统一归一化。
- 代码锚点：`internal/server/backup/restore.go`、`internal/server/backup/restore_test.go`、`internal/server/backup/backup_ops.go`、`internal/server/backup/request_body_chunks_test.go`、`internal/server/backup/types.go`、`internal/server/biz/system_proxy.go`。
- 提交锚点：`41d63f9e`、`a5bac9ac`、`8d4aa21c`；相关 merge resolution：`32d0699e`、`864c15a3`。
- 合并审核：不要用当前 schema 的理想结构重写 legacy 分支；先保留旧输入解析，再验证归一化、ID 映射、冲突策略和事务回滚。对外部存储和 inline 数据都要检查。
- 吸收/删除条件：不能仅因 upstream 有新的 backup 实现就删除；必须证明仍在支持期内的历史 fork 备份可恢复，或明确结束对应兼容期。
- 验证：`go test ./internal/server/backup ./internal/server/biz -run 'Restore|ProxyPreset|ChunkedRequestBodies|RequestExecutionJSONFingerprintPreservesNumbers'`。

### F06 Thread 保留、trace 独立状态和 GC 保护

- 2026-11-14 正文去重随上游吸收后，继续使用 fork 的 `retainedTracePredicate()` 保护 retained thread 下仍为 active 的 trace；保留 `gc_chunks_test.go` 中独立的 retained trace 与 retained thread 回归，覆盖请求、执行和共享正文引用。
- 生命周期：`长期保留`
- 原始意图：保留 thread 是对整条会话的数据保护，不应覆盖用户对单个 trace 已做出的 archive/retain 选择。
- 必须保持：`Retain`/`Unretain` 只改变 thread 状态；trace 自身状态保持不变；GC 将“trace retained”或“所属 thread retained”都视为保护条件，并保护相关 request、execution 和 usage log。
- 代码锚点：`internal/server/biz/thread.go`、`internal/server/biz/thread_test.go`、`internal/server/gc/gc.go`、`internal/server/gc/gc_test.go`、`internal/server/gc/gc_bodies.go`、`internal/server/gc/gc_bodies_test.go`、`internal/server/gc/gc_chunks_test.go`。
- 提交锚点：merge resolution `3356f5bd`；本次载荷 GC 保护修复可用 `git log -S'PreservesActiveTraceUnderRetainedThread' -- internal/server/gc/gc_bodies_test.go` 定位。
- 合并审核：upstream 当前的级联状态写入语义与本地策略不同；解决冲突时不能恢复级联 retain/unretain，也不能只保护 trace 表而删除关联 request/usage 数据。请求、响应和 chunks 的独立载荷 GC 也必须复用 `retainedTracePredicate()`，不能剥离 retained thread 下 active trace 的 payload。
- 吸收/删除条件：只有本地明确改回 upstream 的级联策略，或 upstream 接受相同的父级保护和子级状态独立语义时才能删除。
- 验证：`go test ./internal/server/biz ./internal/server/gc -run 'TestThreadService_RetainPreservesTraceStatuses|TestWorker_cleanupTracesPreservesActiveTraceUnderRetainedThread|TestCleanupBodyPayloads_PreservesActiveTraceUnderRetainedThread|TestCleanupBodyChunks_Retained'`。

## 等待 Upstream 吸收

### U01 API Key/渠道禁用、恢复和状态操作

- 2026-11-14 逐 Key 配额整合：`328b27eb` 的配额禁用与 fork 手工/临时禁用共用恢复状态判断，兼容两种 all-keys 前缀且只恢复带自动禁用标记的渠道；手工或规则接管后取消配额所有权，后续额度恢复不能撤销它。恢复事件读取最终保存状态。删除禁用 Key 后先释放 Key 操作锁，再失效额度缓存，避免新 reconciler 重入同一把锁。前端额度查询包含仍有配额禁用 Key 的永久耗尽渠道，保留别名/权重和统一弹窗。额度采集、所有权刷新及实际 Key 选择按相同的规范化身份匹配旧禁用记录，避免空白差异让禁用 Key 重新参与额度路由；手工记录保持原样且优先于重复配额记录，序号跟随规范化后的统一 Key 集合。独立兼容变更定位：`git log -S'TestQuotaKeyFork_' -- internal/server/biz/channel_apikey_quota_fork_test.go`；额度身份回归：`internal/server/biz/provider_quota/apikey_quota_fork_test.go`、`ollama_checker_test.go` 及 `internal/objects/channel_test.go`。验证：`go test ./internal/server/biz ./internal/server/biz/provider_quota -run 'QuotaKey|DeleteDisabled|CredentialEnabledEvent|NormalizedDisableIdentity|OllamaAPIKey'` 及 `frontend/src/features/channels/data/channels-columns-quota.test.mjs`。用户文档：中英 channel-management。
- 2026-11-06 插件事件整合：凭据禁用/恢复事件接入本地状态机，保留稳定 Key 身份与脱敏日志；临时禁用仍要求未来到期时间。插件 GraphQL 的新增 mutation 清单纳入 `clearChannelTemporaryDisable` 并验证只读权限不能调用；回归：`channel_events_test.go`、`plugin_endpoint_test.go`。独立兼容修复让单个/选中/全部恢复和过期清理事件直接读取 `Save` 返回的实际渠道状态，避免旧前缀推断把已恢复渠道报为 disabled，或把仍手动停用的渠道报为 enabled；回归 `TestChannelCredentialEnabledEvent_ReportsPersistedChannelStatus`；当前变更定位 `git log -S'TestChannelCredentialEnabledEvent_ReportsPersistedChannelStatus' -- internal/server/biz/channel_events_test.go`。
- 预算高水位仅在显式 `retryPerAPIKey=true` 时启用；未配置或 false 时不再自动增加次数。此为 2026-10-27 维护者确认的新行为，见 F02；旧高水位回归必须显式开启开关。
- 本次上游整合：`8262e95a` 在同渠道重试前读取持久化凭据状态，停用渠道不再继续重试；这不等价吸收 fork 的错误分类、计数所有权、多 Key 遍历或诊断隔离。独立兼容修复保留当前候选的 Key 重试预算高水位，刷新后可用 Key 减少不能缩短已分配的总预算，切换候选时重新计算。代码及回归：`internal/server/orchestrator/outbound.go`、`internal/server/orchestrator/retry_channel_refresh_fork_test.go`；当前变更定位：`git log -S'retryBudgetCandidate' -- internal/server/orchestrator/outbound.go`。用户文档：`docs/en/guides/load-balance.md`、`docs/zh/guides/load-balance.md`；验证：`go test ./internal/server/orchestrator -run 'RefreshChannelBeforeRetry|RefreshRetry|RetryBudget'`。
- 已确认采用上游规则计数语义：同一渠道内按 Key 和规则独立累计，其他规则命中或未匹配失败不清零；该 Key 成功时清零自己的规则计数，其他 Key 成功不影响它。保留 `ChannelAPIKeyRuleKeepsIndependentCounters`、`CustomAndGlobalCountersAreIndependent` 回归。
- 配置迁移兼容修复独立于 merge：以 `statuses == nil` 区分未配置策略与显式关闭且空列表的策略，防止后者被旧配置重新开启。提交可用 `git log -S'TestNormalizeRetryPolicy_PreservesTemporaryLegacyPolicy' -- internal/server/biz/system_test.go` 定位。

- 本次上游整合：`ad5b5eec` 新增全局规则、批量应用和无 Key 渠道到期恢复；保留 fork 的独立渠道/Key 状态码策略及临时恢复字段。旧 `auto_disable_channel.statuses` 迁移到尚未配置的独立策略后清空，保留 duration/Retry-After，不能转成永久禁用规则，也不能覆盖显式关闭的策略。显式渠道规则、全局规则匹配后拥有本次失败计数，未匹配才回退独立策略；`off` 跳过全部自动禁用。网络失败仍只能交由旧渠道策略处理，不能禁用 Key。`48b7314a` 的系统 bypass 修复用于内部 retry policy 读取。兼容验证：`TestNormalizeRetryPolicy_PreservesTemporaryLegacyPolicy`、`GlobalRulesPreserveLegacyPolicyOwnership`。

- 生命周期：`等待上游吸收`
- 原始意图：单个坏 Key 不应误伤整个 channel，自动禁用和人工恢复必须有可解释、可授权且稳定的状态转换。
- 必须保持：Key-scoped provider 错误只累计和禁用对应 Key；transport/credential-agnostic failure 不禁用 Key；API Key policy 已处理的错误不再触发 channel 级禁用；临时禁用到期可恢复；状态图标只暴露当前状态允许且当前用户有权限的动作；倒计时、原因和安全身份显示一致。
- 代码锚点：`internal/server/biz/channel_auto_disable.go`、`internal/server/biz/channel_apikey.go`、`internal/server/biz/channel_metrics.go`、`internal/server/orchestrator/performance.go`、`frontend/src/features/channels/data/channel-status-policy.ts`、`frontend/src/features/channels/data/disabled-api-key-status.ts`、`frontend/src/features/channels/components/channels-columns.tsx`、`frontend/src/features/channels/components/channels-availability-dialog.tsx`。
- 提交锚点：`2909ddaa`、`fe7809e8`、`c9f85a35`、`fda1159c`；相关 merge resolution：`94d4f989`。
- 合并审核：upstream `783611df` 已吸收按凭据禁用、OAuth 固定身份、cron 恢复、保留凭据的永久禁用和 availability UI；`657db7f6` 仅抑制有稳定数据时的轮询报错，`7e706c0d` 仅让空字符串 error 仍可恢复，`6742293a` 仅增加 ZenMux 配额账户，`3f4f37b2` 仅增加渠道/API Key 自动禁用 webhook。这些变更不替代 fork 的 transport/credential-agnostic 错误分类、API Key policy 计数所有权、测试流量隔离、多 Key 别名/权重身份、channel 临时禁用状态和 permission gating；接入 webhook 时仍只在本地状态机实际禁用整条 channel 后通知。逐一验证这些额外语义，并让空 error 进入同一状态策略；不要把完整 Key 暴露给只读用户。
- 上游吸收条件：upstream 具备相同状态机、错误分类、权限和前端回归测试。
- 验证：`go test ./internal/server/biz ./internal/server/orchestrator -run 'DisableAPIKey|AutoDisable|CredentialAgnostic|TransportFailure'`；`cd frontend && node --test src/features/channels/data/channel-status-policy.test.mjs src/features/channels/data/disabled-api-key-status.test.mjs src/features/channels/data/disabled-api-key-dialog-contract.test.mjs`。

### U02 Codex Responses Lite 与 Persistent 推理参数保真

- Persistent 与 Lite 可以独立使用。重建 Responses/Codex 请求时，通过 `ProviderExtensions` 保留并深拷贝显式的 `reasoning.experimental.persistent`，沿用原始工具保留逻辑传递 `clock`，不自动指定固定 effort 或启用后台模式。上游覆盖 HTTP/WebSocket 转换和深拷贝后可移除此子项。回归见 `llm/transformer/openai/responses/protocol_identity_test.go`，用户文档见 `docs/en/guides/codex-integration.md` 和 `docs/zh/guides/codex-integration.md`。本次修复定位用 `git log -S'ReasoningPersistent' -- llm/provider_extensions.go`。

- 上游吸收：经维护者确认采用 `e863c6fe`，`additional_tools` 在所有 Responses/Codex/Compact 转发中保留，非 Responses 协议转换明确返回 400 并停止重试和换渠道。删除本地 `da0a97b8` 的保留开关，普通 Responses 不再过滤此条目，目标不支持时由目标服务拒绝。该工具透传修复已由上游替代，不再作为 fork 差异；本条仍记录尚未吸收的显式 Lite header/context、parallel tool calls 和 clone/retry 约束。
- 生命周期：`等待上游吸收`
- 原始意图：Codex Responses Lite 的 provider-private 字段不能在 inbound -> common model -> outbound 往返中丢失。
- 必须保持：Lite header 与 `reasoning.context=all_turns` 成对保留；`parallel_tool_calls` 约束不丢失；provider-private 数据保存在现有 `ProviderExtensions` sidecar，不污染通用 `llm.Request`；clone 和 retry 后仍存在。
- 代码锚点：`llm/model.go`、`llm/provider_extensions.go`、`llm/transformer/openai/responses/request_extensions.go`、`llm/transformer/openai/responses/model.go`、`llm/transformer/openai/responses/inbound.go`、`llm/transformer/openai/responses/outbound_convert.go`、`llm/transformer/openai/codex/outbound_executor_test.go`。
- 提交锚点：`f60fb767`、`753b2f26`。
- 合并审核：upstream `a6bfffa8` 已吸收 polymorphic `reasoning_content` 和 Responses body pass-through 时的 Codex metadata header allowlist，`c0233704` 补充 Codex identity headers，`6f9bfc5f` 又补齐缺失的 Lite reasoning context 并覆盖真实 inbound-to-Codex-outbound 路径；`49ade6f2` 支持兼容 relay 返回 completed JSON，但会删除 relay 上调用方明确发送的 Lite header；`e2b726eb` 扩展 raw request fields、HTTP/WebSocket continuation 和 pass-through 契约，但仍未覆盖 Lite header/context 对、`parallel_tool_calls` 与 clone/retry。保留 JSON fallback，同时确保显式 Lite 在官方和兼容 relay 都不丢失、缺失 context 补为 `all_turns`。必须同时比较 headers 和 JSON body；只保留 Lite header 而丢失 context 会形成 upstream 拒绝的非法组合。
- 上游吸收条件：upstream 有真实 inbound-to-Codex-outbound 测试，覆盖 context、parallel tool calls、clone 和 retry。
- 验证：`cd llm && go test ./transformer/openai/codex ./transformer/openai/responses -run 'ResponsesLiteRequirements|ConvertReasoning|TestResponsesPersistentReasoning' -count=1`。

### U03 Tool Search 和跨协议工具调用语义

- `b18843ca0` 将工具结果移到调用旁供 Chat 使用，转回 Responses 时按仍完整的分组恢复原始顺序。沿用 `convertInputFromMessagesWithError` 的错误返回，保留 Tool Search 的默认 `completed` 和工具结果 namespace。上游 `applyMessageItem` 同时负责普通和 reasoning 后的 assistant 消息，两处都要保留拒答文本。回归覆盖 `TestResponsesInputOrderAcrossToolCalls`、`TestResponsesAssistantPhaseSurvivesCodexRequestConversion` 和 `TestConvertInputFromMessages_BridgedToolSearchContinuation`。
- 2026-11-16 采用 `7be600c6` 的原生 `web_search_20260209` 版本和参数保真，保留 `allowed_callers` 与已有搜索版本；未知原生版本不猜测。与 fork `tool_search_tool_regex`/`bm25`、`DeferLoading` 和流式 ServerContent 分支组合，不视为整项 Tool Search 吸收。回归：`llm/transformer/anthropic/web_search_version_test.go`、`web_search_version_behavior_test.go` 及既有 Tool Search 测试。
- 2026-11-14 采用 `fba2d648`/`77d2f8ff` 的 HTTP bootstrap 规范化：缺少 call ID 的已识别 Codex 页面/启动输出转换成合法 user input；带 call ID 的真实工具结果及 WebSocket 路径继续保留 namespace、name、call ID 和 output。`tool_output_namespace_test.go` 分别覆盖两条 transport，不能再要求 HTTP bootstrap 保持无锚点工具输出形状。
- 2026-11-11 工具结果 namespace 保真：`function_call_output` 和 `custom_tool_call_output` 的 namespace 通过 `Message.ToolCallNamespace` 保存，Responses/Codex 出站原样还原，内部 JSON 往返与重试不能丢失。覆盖 Codex `codex_apps_open_page`、`codex_apps_selected_page_part_1_of_1` 的 `namespace=agent`/无 call_id 形状，保留 name、call_id、output，不推断或伪造命名空间。其他协议不发送此私有字段；真实 Chat wire 再解码不能恢复其未承载的 namespace。代码：`llm/model.go`、`llm/transformer/openai/responses/inbound.go`、`outbound_convert.go`；回归：`llm/transformer/openai/responses/tool_output_namespace_test.go`（普通 Responses、Codex 官方/中转、HTTP/WebSocket、JSON 往返与换渠道）。上游 `f544bbd5` 只补 name，已合入基线 `59bb6734` 及核对时最新 `c42d57de` 仍缺此路径；上游覆盖等价工具结果回归后可移除此子项。用户文档：中英 codex-integration；当前变更定位：`git log -S'ToolCallNamespace' -- llm/model.go`；验证：`cd llm && go test ./transformer/openai/responses -run '^TestToolOutputNamespace' -count=1`。
- 2026-11-10 采用 `f17e5aba` 的 Anthropic 普通 `tool_use.id` 规范化，保留结构化 Tool Search 和特殊工具 ID。上游新增测试分别验证完整内容快照恢复与本地结构化工具往返，不能要求每个 `server_tool_use` 都生成完整快照；两条路径均保留大整数精度。
- 2026-11-03 整合 Anthropic `allowed_callers` 和工具输入修复回写；`DeferLoading` 与 `AllowedCallers` 同时保留。Tool Search 分支随依赖升级改用 `jsonrepair.Repair`，复用上游块指针，避免旧值回写类型冲突。既有 Tool Search 与新增 allowed-callers/aggregation 测试共同验证。
- 2026-10-27 独立整合：Anthropic `MessageContentBlock.UnmarshalJSON` 统一使用 `tool_blocks_json.go`，保留 ToolSearch 原始 ServerContent，并接入上游 WebSearch raw results；failed/cancelled 在内容已输出时先补最终搜索来源，再发送原始终态错误。回归及定位：`git log -S'final search sources must precede the error' -- llm/transformer/openai/responses/anthropic_web_search_history_test.go`。
- 本次上游整合：`5659a526` 将工具结果移至发起调用的 assistant 消息之后，并防止重复输出；与本地 reasoning 合并、custom tool、namespace 和 Tool Search helper 组合保留，不视为整项吸收。
- 本次上游整合：`f92e69de` 的 Anthropic 并行工具控制与 `d5237439` 的 Chat allowed_tools 转换保留；这些未替代本地 Tool Search 和 deferred tools 往返。
- 本次上游整合：`411734a7` 引入 namespace 分组、跨协议函数名还原、pipeline metadata 回传和 allowed_tools 保真；保留 fork 的 Tool Search、DeferLoading、并行工具消息聚合与 done-only 参数处理，不能把 namespace 支持当作整条能力已吸收。
- 生命周期：`等待上游吸收`
- 原始意图：OpenAI Responses、Anthropic 和 Chat 转换之间必须完整传递 Tool Search、deferred tools 和工具调用参数。
- 必须保持：Tool Search 定义、调用和 output 可往返；`tool_search_output` 回放满足 upstream 必填字段；流式空参数不会生成错误调用；Responses 并行调用转 Chat 时正确聚合；Anthropic bridge 保留 deferred tools；仅在 done 事件出现的函数参数仍被保存；不同 namespace tool 不混淆。
- 代码锚点：`llm/tools.go`、`llm/metadata.go`、`llm/transformer/anthropic/`、`llm/transformer/openai/responses/`。
- 提交锚点：`e1d68898`、`8bf41241`、`5c201803`、`62edb839`、`41ba05ab`、`8a2a02c6`；相关 merge resolution：`24d949cd`。
- 合并审核：按 tool definition、call、delta、done、output 和 replay 六个阶段检查；不能只验证非流式 happy path。Upstream `2c6efdb1` 已吸收 done-only 参数、等价 JSON 和迟到 identity 处理，`a0850956` 补齐普通文件输入和更多跨格式字段，`9f310561` 保留 DeepSeek Anthropic 渠道的原生 web search，但仍没有 Tool Search 的结构化 definition/call/output、跨协议 round-trip、terminal/refusal 行为和大整数精度；这些本地语义必须独立保留并验证。
- 上游吸收条件：upstream 在 OpenAI Responses、Anthropic 和 Chat 三条转换链提供等价 round-trip 测试。
- 验证：`cd llm && go test ./transformer/openai/responses ./transformer/anthropic -run 'ToolSearch|tool_search|FunctionCall|NamespaceTool|Deferred'`。

### U04 流式响应完整性和终态错误保真

- 本次合并的手工兼容整合：以上游 `reasoningItemState` 乱序状态机为基础，恢复 fork 的 `previous_response_id`、`service_tier`、terminal metadata snapshot、拒答/Tool Search server content、typed upstream error 和精确 failed/incomplete/cancelled 终态；显式 item ID 的统一分块在输出边界按发布顺序收束，Responses wire 的无 ID done 事件仍按上游完成顺序透传。回归覆盖混合文本/拒答、Tool Search/compaction 边界、乱序 reasoning、无签名 reasoning、终态错误和 direct/aggregate 一致性。生命周期：`等待上游吸收`。代码与测试：`llm/transformer/openai/responses/inbound_stream.go`、`llm/transformer/openai/responses/inbound_stream_test.go`；当前变更定位：`git log -S'handleReasoningDelta' -- llm/transformer/openai/responses/inbound_stream.go`。
- 2026-12-25 合入 `38f325a66` 时保留 fork 对独立 `error` chunk 立即返回 typed `*llm.ResponseError` 的契约，新增 structured-error 回归按该契约断言；`response.failed` 终态继续采用上游的 failed snapshot 与 502 分类。

- 2026-11-18 采用 `ce2ba49f` 的非流式异常终态优先级，替代同范围的 fork 分支：存在部分工具调用时仍报告 failed/incomplete/canceled，completed 或无终态时才允许 tool_calls。保留 fork 的 `ProviderTerminalOutcome`、原始错误、`ServiceTier` 和输出转换错误传播。回归：`TestOutboundTransformer_TransformResponse_AbnormalStatusWithToolCall` 与 `TestResponsesNonStreamTerminalRoundTrip`；这只吸收一个子语义，不替代本条其他不变量。
- 2026-11-16 采用 `29f3f5f4` 的敏感内容终态处理：`sensitive` 规范化为 `content_filter`，不按空响应重试或换渠道，Anthropic 不生成没有 start 的 stop 块。保留 fork 对 `error`、`length`、`cancelled` 的非空终态语义；新 integration test 的 length 用例同样只调用一次并透出原 finish reason。回归：`llm/pipeline/empty_response_moderation_integration_test.go`、`empty_response_test.go`。
- 2026-11-14 采用 `451c80ea` 的共享 WebSocket 错误解码器，同时保留顶层和嵌套 `request_id`，确保直接流及 HTTP/WS 适配错误仍携带原始诊断 ID。独立兼容回归及定位：`git log -S'TestResponsesErrorEventRequestIDForkCompatibility' -- llm/transformer/openai/responses/outbound_stream_fork_compat_test.go`。采用 `33f76e3c` 的未知 Anthropic finish reason 回退，但已确认的 error/cancelled 仍返回失败，不能变成成功 `end_turn`。
- 2026-11-10 采用 `4af420ca`/`3be08c28`/`16329952` 的同步 raw recorder 和 Close 收尾，删除旧 fan-out 队列。独立兼容修复在转发 Responses 原始终态前验证转换结果，保留中断时转换器生成的失败终态；已验证完成可忽略尾部断连，但不能吞掉 HTTP/WS 适配器的 `ErrInvalidResponse`/`ErrUnsupportedConversion`。回归：`TestResponsesIdentityStream_PreservesValidatedOutcome`、`TestResponsesIdentityStream_ValidatedTerminalPreservesAdapterError`；当前变更定位：`git log -S'TestResponsesIdentityStream_ValidatedTerminalPreservesAdapterError' -- internal/server/orchestrator/pass_through_test.go`。
- 2026-11-07 整合 `479f700c` 的非流式 `content_filter`/取消映射；保留本地 `TerminalOutcome` 优先级、`canceled` 标准化、错误详情与仅成功时补空输出，后续成功 choice 不能覆盖已确认失败或不完整终态。回归：`TestInboundTransformer_TransformResponse_FinishReasonStatus` 与既有异常终态测试。
- 交付生命周期整合：按维护者选择采用上游交付确认，区分 provider 终态、客户端写出结果与最终计费证据；这替代旧版“provider 完成即主 request 成功”的判断。fork 终态错误 wrapper 须透传交付/收尾能力；同步原样转发须先完成转换验证，再交付终态，由 Close 统一释放源流，不恢复旧 producer/drain 等待链。保留原始响应身份、整数精度和 usage.cost；`response.canceled` 与 `response.cancelled` 都进入最终用量判定。独立兼容回归：`internal/server/orchestrator/pass_through_delivery_compat_test.go`、`llm/pipeline/delivery_fork_compat_test.go`；定位：`git log --all -- internal/server/orchestrator/pass_through_delivery_compat_test.go`。
- 本次上游整合：`1c695ac3` 保留 WebSocket 失效连接的错误传播、不在 executor 内重放不确定已执行的请求，并修复阻塞读写取消与关闭后的错误覆盖；不改变上层配置的重试策略。继续保留 fork 的终态、费用和 canonical session 不变量。验证：`cd llm && go test -race ./transformer/openai/responses ./transformer/openai/codex -run 'WebSocket|ResponsesFailedAfterInlineToolResultForkCompatibility'`。
- Responses 协议整合：采用 `36364049` 的内容输出前 structured failure 重试与 `94cd05b1` 的终态后立即结束，避免继续等待尾流；保留失败 snapshot 的 ID/model/usage/tier/request ID，refusal 和 `InlineToolResults` 必须计为已输出内容，后续失败不能再判成空响应。Transformer 与 pipeline 的内容判定须一致；保留已有完整终态后的费用语义。当前独立变更定位：`git log -S'TestResponsesFailedAfterInlineToolResultForkCompatibility' -- llm/transformer/openai/responses/outbound_stream_fork_compat_test.go`。
- 原样转发同样必须完成转换流的终态校验和用量持久化：已完成请求不能被尾流错误覆盖，未完成断流须交付失败终态。交付终态前等待转换流校验，保留原始终态快照用于同类型终态补发，避免提前关闭造成 response/item ID 或扩展字段丢失；适配失败直接向调用方报告错误并关闭转换链，不能补发成功。回归覆盖 `orchestrator_streaming_test.go` 的已完成取消/断流及 `pass_through_test.go` 的 HTTP/WS 事件身份与关闭顺序。
- 本次上游整合：`b6d184a8` 将音频 data/transcript 视为非空内容；仍保留异常终态识别与完成后错误处理，不因仅有 usage 而认定成功。
- 用量终态整合：采用 `81e519e9` 后再吸收 `0fa12b22`、`e2759aad`，按真实 token 计数识别最终 usage，不再要求独立 usage-only chunk；零占位不覆盖真实计数，usage 之后仍有输出时不据此前用量计费。保留 Responses 最新 usage 赋值、精确异常终态及已完成尾部错误策略。回归 `UsesUsageFromFinalUsageOnlyChunk`、`UsesUsageFromFinishChunk`、`FinalizesOnZeroCompletionUsage` 与既有终态测试。
- 本次独立整合修复：Chat 输出在收到显式 error/failed/canceled/incomplete 后，即使之前已有内容与 usage，clean EOF 也不得补成功 finish/[DONE]。复用 `Response.TerminalOutcome()` 判定；回归为 `TestInboundTransformer_ProviderTerminalDoesNotSynthesizeSuccess`，提交可用 `git log -S'TestInboundTransformer_ProviderTerminalDoesNotSynthesizeSuccess' -- llm/transformer/openai/inbound_stream_test.go` 定位。用户说明见 `docs/en/guides/cost-tracking.md` 与 `docs/zh/guides/cost-tracking.md`。
- 本次上游整合：采用 `2f8de312` 的统一流式终态决策与多 choice 完成跟踪，以及 `ac7f4889` 的 Responses 中断协议错误；保留 fork 的异常终态原始错误/响应体、费用、健康统计仅计一次和渠道测试隔离。上游终态重构没有完全替代这些不变量，本条继续保留。
- 本次独立整合修复：已完成响应的聚合回收仅在尚未记录完成时提交健康统计，避免成功计数重复；SSE 终态已发送后不再追加 deadline 错误。回归 `TestChatCompletionOrchestrator_Process_CanceledAfterResponsesCompletionPersistsUsage` 同时验证完成后的 EOF/取消、费用与成功恰好一次；本次提交可用 `git log -S'if ts.perf != nil && !ts.perf.RequestCompleted' -- internal/server/orchestrator/outbound.go` 定位。
- 本次上游整合：经维护者确认，采用 `7bb4ed57`、`ac050200` 的完整响应优先策略：明确成功终态或聚合器证明完成后，尾部 transport error 不再覆盖成功状态或重复向客户端发送错误；usage 本身不构成完成证据，未完成流仍失败，明确 failed/incomplete/cancelled 仍保留原终态。此决策替代旧版“终态后 transport error 一律失败”约定。完整成功后的客户端取消仍按 F04 保留费用。
- `5edcc7fb` 的 turn-state 与 metadata 透传、`3786f2c5` 的统一终态元数据继续保留；本地精确终态事件和最新响应标识仍是独立不变量。
- 生命周期：`等待上游吸收`
- 原始意图：转换器不能丢失混合内容、usage、reasoning 顺序或 upstream 错误，也不能让遥测空 chunk 污染客户端流。
- 必须保持：Responses 混合流式内容保持分段和顺序；Cline 空 `choices` 遥测不向客户端透出但最终 usage 保留；interleaved reasoning 按 item 顺序输出；空或不可解析的 upstream error 回退到 status/raw status/通用消息，不返回空字符串；`response.completed`、`response.failed`、`response.incomplete`、`response.cancelled` 和 `response.canceled` 在 SSE metadata 或 JSON data 中都被识别为终态；direct stream 和 aggregation 语义一致。
- 代码锚点：`internal/server/orchestrator/inbound.go`、`llm/transformer/openai/responses/inbound_stream.go`、`llm/transformer/openai/responses/outbound.go`、`llm/transformer/openai/responses/aggregator.go`、`llm/transformer/anthropic/inbound_stream.go`、`llm/transformer/cline/outbound.go`。
- 提交锚点：`9909a8cc`、`a686efc3`、`042d41ec`；相关 merge resolution：`94d4f989`；本次终态识别变更可用 `git log -S'response.canceled' -- internal/server/orchestrator/inbound.go` 定位。
- 合并审核：upstream `4495aa3c` 已吸收 Chat `finish_reason` 与 Responses abnormal terminal status 的双向映射；`889bc8ee`、`35133b6e`、`3b7e8618` 又吸收 clean EOF 检测、pre-content retry、单次 `[DONE]`、资源上限和客户端 incomplete 报告，`a0b37424` 将上游连接中断分类为稳定的 502 错误并保留失败 execution 延迟。本轮 `c2cf9818` 验证 Anthropic clean EOF 的 tool arguments，`1908ca28` 保留转换后的 Responses session events，`e47fed9d` 给 SSE 写入增加 deadline，`a0850956` 识别 WebSocket error 的嵌套 detail/status；这些都应保留，但仍未替代 fork 的精确 `response.incomplete`、`response.failed`、`response.cancelled` 终态事件、read-only HTTP status metadata、混合分段、reasoning 顺序、空 error、request ID、Cline usage 及 direct/aggregate 一致性。终态后的 transport error 按本次确认的新策略处理；未完成响应仍计失败，不能仅凭 usage 或部分输出标记成功。分别检查 direct stream、aggregate、normal completion、incomplete、provider error 和 transport error；不要把 empty-success retry 与 HTTP error formatting 混为一谈。
- 上游吸收条件：upstream 覆盖混合分段、reasoning 顺序、最终 usage、空 error 和 direct/aggregate 一致性。
- 验证：`go test ./internal/server/orchestrator -run 'TestIsTerminalStreamEvent_ResponsesTerminalEvents'`；`cd llm && go test ./transformer/openai/responses ./transformer/anthropic ./transformer/cline`。

### U05 失败执行响应体和终态诊断持久化

- 2026-11-18 采用 `3b829079` 的流记录时机修复：每次成功 `Next()` 记录一次，`Current()` 仅返回缓存；相同内容或复用指针的不同事件仍分别记录。保留 fork 的失败 body/status/headers、尾流收尾、交付确认与最终费用语义。回归：`TestPersistentStreams_RecordOncePerAdvance` 及 `stream_tail_fork_test.go`；验证：`go test ./internal/server/orchestrator`。
- 2026-11-16 整合 `47252799` 的 JSONB 存储净化：fork 共用 execution 写入 helper 同样处理 NUL 与孤立 surrogate，保持失败状态、headers、chunks 和脱离请求取消的保存语义。只净化数据库 JSON 副本；CDC 归档继续只去 NUL，外置载荷和热会话保持原始 surrogate 字节，不能为了 JSONB 改写续链输入。回归：`internal/server/biz/request_json_sanitize_test.go`、`request_storage_boundary_test.go`、`request_body_chunks_replay_test.go` 及 `internal/server/orchestrator/responses_continuation_storage_test.go`。
- 2026-11-10 独立兼容修复：新的实体入参和统一终态写入接口同时携带原始错误码、headers 和 chunks；raw error 必须先完成当前 attempt 的 Close，再保存原始错误 body，避免收尾覆盖证据。成功仍清除旧错误，失败仍保留实际状态码；回归：`TestStreamTailForkPreservesTerminalEvidenceAndTier`。当前变更定位：`git log -S'updateRequestExecutionResponse' -- internal/server/biz/request.go`。
- 生命周期：`等待上游吸收`
- 原始意图：失败 request/execution 必须保留足够的 provider 证据，避免详情页只能显示 `{}`、`0 items` 或被包装后的空错误。
- 必须保持：当 `StoreResponseBody` 开启时，普通 HTTP error、流式 terminal event 和可聚合失败响应都保存原始/转换后的 body；当 `StoreChunks` 开启时，失败、取消和不完整流也保留已接收 chunks；外部存储和 inline 存储行为一致；原始 status/code/message 不被后续包装覆盖；进行中的部分响应仍隐藏；重试之间清除陈旧 raw response，避免串到下一次 execution。
- 代码锚点：`internal/server/orchestrator/inbound.go`、`internal/server/orchestrator/outbound.go`、`internal/server/orchestrator/request_execution.go`、`internal/server/biz/request.go`、`internal/server/biz/trace.go`、`frontend/src/features/requests/components/request-detail-content.tsx`。
- 提交锚点：`ea7371e1`、`bb119f4e`、`94133eee`、`098800e6`、`d926881f`。
- 合并审核：upstream `86f9829e` 已吸收失败、取消和不完整流的 DB inline chunks 持久化，但没有覆盖普通 `httpclient.Error.Body`、原始错误保真、重试清理和外部存储矩阵。按 request 与每个 execution 分开验证；检查 JSON、plain text、429/5xx、terminal SSE、外部存储、`StoreResponseBody=false` 和 `StoreChunks`；不能只测 Responses-specific error。
- 上游吸收条件：upstream 覆盖普通 `httpclient.Error.Body` 和流式终态的完整持久化矩阵，并保持 active body 隐藏。
- 验证：`go test ./internal/server/orchestrator ./internal/server/biz -run 'Terminal|ResponseBody|RequestExecution|Failed'`。

### U07 SIGHUP 配置重载和 PID 文件生命周期

- 上游 `19123186` 在 PowerShell 启停脚本验证 PID 对应的进程路径，作为额外保护采用；它没有替代 Unix advisory flock 和 env-only reload。
- 生命周期：`等待上游吸收`
- 原始意图：配置重载不能杀死 env-only 部署、误发信号给复用 PID 的进程，或允许两个进程同时声称同一个 PID 文件。
- 必须保持：env-only 启动也安装 SIGHUP handler；Unix PID file 使用贯穿进程生命周期的 advisory flock；reload 只接受仍被 owner 锁定的 PID file；stale/contended file 安全失败；Windows/AIX 等不支持平台跳过 PID management 并拒绝 reload。
- 代码锚点：`cmd/axonhub/config_reload_unix.go`、`cmd/axonhub/reload_unix.go`、`cmd/axonhub/pidfile_flock.go`、`cmd/axonhub/pidfile_unsupported.go`、`cmd/axonhub/main.go`。
- 提交锚点：`ab2dd4f4`。
- 合并审核：不要退回“读 PID 后直接 signal”的 TOCTOU 实现；`golang.org/x/sys` 是直接依赖，因为运行时代码直接使用 `unix.Flock`。
- 上游吸收条件：upstream 有等价 Unix ownership、env-only reload 和 unsupported-platform 测试。
- 验证：`go test ./cmd/axonhub -run 'Reload|PID|SIGHUP'`。

### U08 JSON 大整数精度

- 2026-11-06 吸收 Ollama 跨 chunk 工具调用累计与稳定序号，仍通过 `toolCallArgumentsString` 严格解析每次调用参数；不得退回 `json.Marshal(any)` 丢失原始大整数或静默忽略错误。回归：`llm/transformer/ollama/outbound_test.go`。
- 生命周期：`等待上游吸收`
- 原始意图：工具参数和 trace 规范化不能经过 `float64` 后改变超过 JavaScript safe integer 范围的 JSON 数字。
- 必须保持：Ollama 工具调用参数和 trace canonicalization 使用精确数字解码；区分 `9007199254740992` 与 `9007199254740993`；拒绝 trailing JSON content，而不是静默规范化错误输入。
- 代码锚点：`llm/transformer/ollama/outbound.go`、`llm/transformer/ollama/outbound_test.go`、`internal/server/biz/trace.go`、`internal/server/biz/trace_test.go`。
- 提交锚点：`ad2104ed`、`27d092af`。
- 合并审核：搜索新增的 `json.Unmarshal(..., any)` 或默认 `Decoder` 到工具参数/去重路径；不得用字符串格式化掩盖精度损失。
- 上游吸收条件：upstream 两条路径都使用等价的 `UseNumber`/raw-number 处理并保留回归测试。
- 验证：`cd llm && go test ./transformer/ollama`；`go test ./internal/server/biz -run 'Trace.*Precision|LargeInteger'`。

### U09 凭据可见性、敏感字段和 provider quota 边界

- 2026-11-16 采用 `9829a25a`/`698c37c3` 的后台 OAuth 退避和 Codex usage 401 分类：明确永久 OAuth 错误停后台刷新，显式调用和重新启动仍可恢复；配额 401 清除不可再信的观测，不进入渠道/Key 自动禁用或生产健康计数，错误不保存上游敏感 body。保留 DB/cache 一致性和无错误恢复通知回归：`provider_quota_state_freshness_test.go`、`provider_quota/codex_credentials_test.go`、`llm/oauth/token_provider_autorefresh_test.go`。
- 2026-11-03 采用 `e5c904ef` 的服务账号 Key scope 授予校验及项目边界、`677166b4` 的配额状态 Webhook；保留个人 Key ownership、结构化上游 Key、事务提交后 quota cache 失效及配置读取权限，不视为整项吸收。
- 本次独立整合修复：`d72446d1` 新增的 `channelAPIKeyIndex` 继续采用本地 `write_channels` 边界，不能通过序号绕过别名/后缀的读取限制。回归：`TestRequestExecutionResolver_ChannelAPIKeyIndex`。定位：`git log -S'channel readers must not see credential identity snapshots' -- internal/server/gql/request_channel_api_key_index_schema_test.go`。
- 本次上游整合：`1d3d2831` 已提供请求 execution 的 Key 后缀持久化；合并为唯一字段并保留最多 4 rune 校验，但 fork 的别名/header 快照及 `write_channels` 读取边界仍保留。`d4a34586` 改用 Command Code 账户 API Key 查询配额，不替代结构化 inference Key 身份与 quota cache 失效约束。

- 生命周期：`等待上游吸收`
- 原始意图：系统级查询、GraphQL schema、日志和 quota cache 都不能泄露个人 Key 或 provider secret，也不能在凭据变化后继续展示旧配额。
- 必须保持：普通用户的个人 API Key 仅对创建者可见，普通系统 scope 不能绕过；现有系统 owner 和所属项目 owner 的查询例外保留，`60264178` 允许系统 owner 管理个人 Key，不能把 owner 身份与普通 scope 混同。API Key、disabled Key 和 provider quota identity 在事务提交后使缓存失效；quota checker 必须识别 `APIKeyConfigs` 等结构化凭据且不能记录或返回完整 secret；内部 quota routing 可最小化 bypass，但 GraphQL 配置读取要求 `read_settings`。
- 代码锚点：`internal/scopes/rule_personal_apikey.go`、`internal/server/gql/dashboard.resolvers.go`、`internal/server/gql/axonhub.graphql`、`internal/server/gql/tracer.go`、`internal/server/gql/tracer_test.go`、`internal/server/biz/channel_provider_quota_hook.go`、`internal/server/biz/provider_quota.go`、`frontend/src/features/channels/data/channel-input.ts`。
- 提交锚点：`b5bc14d2`、`e8656e4b`、`ccb025f8`；相关 merge resolution：`32d0699e`；本次结构化 quota 凭据预检可用 `git log -S'TestHasCredentialsForProvider_OpenCodeGoAPIKeyConfigs' -- internal/server/biz/provider_quota_url_test.go` 定位。
- 合并审核：upstream `6027d959` 已用官方 API Key usage endpoint 替代 OpenCode Go cookie scraper，并通过 beta9 migration 清除旧 cookie 配置；接受删除旧 `authCookie` schema 和 UI。`d3132241` 与 `644859d0` 为 Command Code、Ollama 新增 quota cookie 和基础 GraphQL 变量脱敏；合并时必须保留 fork 对嵌套 secret descriptor/path、key 名和 payload 的更完整脱敏，并让 type/base URL/credentials 变化继续触发 provider quota cache 失效。其余路径仍须分别检查 secret read/log、duplicate channel、结构化 Key、cache cold/hot path 和事务 rollback；不能用前端隐藏代替服务端权限。
- 上游吸收条件：upstream 有个人 Key ownership、结构化 quota credential、quota identity invalidation 和 `read_settings` 测试。
- 验证：`go test ./internal/scopes ./internal/server/biz ./internal/server/gql -run 'Personal|APIKeyConfigs|ProviderQuota|ReadSettings'`；`cd frontend && node --test src/features/channels/data/channel-input.test.mjs`。

### U11 Upstream 错误体截断证据

- `f4448261e` 引入首个 token 前心跳。心跳提交响应头后，`/v1/responses` 经 `internal/server/api/responses_stream.go` 编码扁平 SSE 错误事件。保留 `ResponseError` 和 `httpclient.Error` 的截断标记，包括策略隐藏错误正文的情况。上游覆盖两个错误类型和未截断时省略字段的回归后可移除此兼容逻辑。定位用 `git log -S'TestWritePreStreamHeartbeatError_ResponsesTruncation' -- internal/server/api/sse_pre_heartbeat_test.go`。用户说明见中英 `api-reference/openai-api.md` 错误处理章节。
- 生命周期：`等待上游吸收`
- 原始意图：限制异常大 upstream error body 防止 OOM，同时让调用方明确知道错误证据是否被截断。
- 必须保持：最多保留 1 MiB；读取 `limit+1` 才能可靠判断截断；`Truncated` 从 `httpclient.Error` 贯穿 pipeline、transformer、非流式和流式 API error；只有实际截断时输出 `truncated: true`。
- 代码锚点：`llm/httpclient/client.go`、`llm/httpclient/errors.go`、`llm/pipeline/error.go`、`internal/server/api/chat.go`、`internal/server/api/upstream_error_policy.go`。
- 提交锚点：`fe27b4db`。
- 合并审核：upstream `2d7d7c86` 重构 SSE writer 并加入默认关闭的 keep-alive；`3b7e8618` 加入 32 MiB SSE 单事件上限，`7a5a2927` 改进 secret-safe logging，`e47fed9d` 增加 SSE 写 deadline，`a0850956` 保留 WebSocket error status/detail，但都没有吸收 HTTP error body 的可靠截断证据。合并时可复用这些上游边界，不能丢掉 `limit+1` 检测以及 `Truncated` 到 Responses 非流式错误的传播。检查 JSON error、plain text、无 heartbeat/有 heartbeat streaming 和 policy-masked error。
- 上游吸收条件：upstream 同时具备上限、可靠检测和全链路传播测试。
- 验证：`cd llm && go test ./httpclient ./pipeline -run 'LimitsErrorResponseBody|Truncat'`，`go test ./internal/server/api -run 'Truncat|TestWritePreStreamHeartbeatError_'`。

### U12 Codex session header 最终规范化

- WebSocket lane 整合：lane ID 用于连接池隔离，但不能覆盖已规范化的 Codex `Session-Id` 或重新注入 `Session_id`。保留 `f7e60232` 的 HTTP/1.1 ALPN 限制。真实本地握手回归/当前独立变更定位：`git log -S'TestCodexWebSocketLaneCanonicalSessionForkCompatibility' -- llm/transformer/openai/codex/websocket_fork_compat_test.go`。
- 原生 Images 整合：采用 `3cb7e333` 后，独立 `imageOutbound` 同样使用 Codex 默认 UA/显式透传开关、指纹 skip 和 canonical session metadata；通过仅规范化 headers 的 Images finalizer 防止 merge/override 重引入旧 session，不能调用 Responses transport 清理而改变 JSON Images。回归：`image_headers_test.go`、`TestCodexNativeImagesUserAgentPassThrough`；当前独立变更定位：`git log -S'func (t *imageOutbound) FinalizeTransportRequest' -- llm/transformer/openai/codex/image_outbound.go`。
- 本次上游整合：`931fafff` 的默认 Codex UA、显式 UA 透传开关和 Codex 专属指纹过滤被采用；保留本地 session/Lite 规范化。独立兼容修复通过出站 `SkipInboundHeaderMerge` 过滤 Responses/alpha-search 的指纹字段，按大小写无关方式匹配，不能删除源 map 或影响随后普通渠道的 attribution headers；Lite 校验也不能修改源 headers。当前变更定位：`git log -S'skipClientFingerprintHeaders' -- llm/transformer/openai/codex/headers.go`。回归覆盖转换、合并、重试和后续普通渠道；用户文档：`docs/en/guides/codex-integration.md`、`docs/zh/guides/codex-integration.md`。
- 生命周期：`等待上游吸收`
- 原始意图：前置转换确定的 Codex session ID 不能在后续 inbound header merge、retry 或 WebSocket executor 中被旧别名覆盖。
- 必须保持：resolved session ID 写入 transformer metadata；真正发送前统一写入 `Session-Id` 并删除下划线别名 `Session_id`/`session_id`；普通、流式、non-stream aggregation 和 WebSocket 复用使用同一 canonical identity；header merge 不修改源 map。上游 `5edcc7fb` 新增 turn-state 透传不改变此身份契约。
- 代码锚点：`llm/transformer/openai/codex/outbound.go`、`llm/transformer/openai/codex/outbound_executor_test.go`、`llm/httpclient/utils.go`、`llm/transformer/openai/responses/websocket_executor.go`。
- 提交锚点：`5f3eeb83`；相关 merge resolution：`cf45f92e`。
- 合并审核：upstream `c0233704` 补充了 Codex identity headers，`16f08fed` 新增 Responses WebSocket 与 HTTP transport finalization，`e2b726eb` 调整了 continuation 与跨 transport 请求保真；本地 canonical session 规范化必须在 HTTP transport 删除 WebSocket-only 字段之前执行，WebSocket 路径也必须使用同一身份。追踪最终 executor 收到的 header，不要只看 `TransformRequest` 的中间结果；同时测试两种 header spelling、HTTP 字段清理、continuation 和 connection reuse。
- 上游吸收条件：upstream 在普通、流式和 WebSocket 路径都有 canonical session 测试。
- 验证：`cd llm && go test ./transformer/openai/codex ./transformer/openai/responses ./httpclient -run 'Session|Header|WebSocketExecutorReusesConnection'`。

### U13 Cline 混合渠道的 ClinePass 耗尽阻断

- 本次上游整合：`487c2341` 在 usages ledger 被限流时仍刷新 pass 配额；保留本地混合渠道 pass 池耗尽时阻断整条渠道的策略。
- 本次上游整合：`7ca221d8` 以 `QuotaRoutingGate` 替换旧 selector，旧配置自动映射到新模式；`EvaluateQuotaRouting` 的整体耗尽优先级必须保留，粘性渠道与背压兜底均不能绕过整体耗尽。
- 生命周期：`等待上游吸收`
- 原始意图：provider quota 当前按 channel/token limit 执行；混合渠道的 ClinePass 已耗尽时，不能降级为 `warning` 后继续把 `cline-pass/*` 请求路由到该渠道。
- 必须保持：混合渠道任一有效 ClinePass 窗口耗尽时，渠道状态为 `exhausted`、`Ready=false`，token limit 同样保留耗尽状态，并在 `remove_on_exhausted`（旧 `exhausted_only`）和 `backpressure` 模式下过滤整条渠道；显式 `ignore_quota` 仍遵循上游跳过配额路由的设置。仅包含 Cline usage-billing 模型的渠道，其 credits 余额仍只作展示，不参与路由阻断。
- 代码锚点：`internal/server/biz/provider_quota/cline_checker.go`、`internal/server/biz/provider_quota/cline_checker_test.go`、`internal/server/orchestrator/candidates_quota.go`、`internal/server/orchestrator/candidates_quota_test.go`。
- 用户提示：`frontend/src/locales/en/system.json`、`frontend/src/locales/zh-CN/system.json`；这是已发布行为的维护记录补漏，不新增当前 changelog 条目。
- 提交锚点：upstream 引入 `ad1176c19`；本地人工 merge resolution `42f7bd7a`。
- 合并审核：upstream `8915be26` 仍把混合渠道的 ClinePass 耗尽降级为 `warning` 并保持可路由；`d7a237bc` 的统一 limits、周期计算和通用配额展示可以保留，但未替代本地整渠道耗尽策略。冲突处理必须同时核对 channel status、`Ready`、limit status、候选过滤和中英文提示，不能只看配额窗口计算是否更新；保留 mixed-scope 整渠道耗尽回归断言，并使用有效的未来重置时间。
- 上游吸收条件：upstream 提供等价的整渠道 fail-closed 行为，或实现按模型/配额池过滤并确保 `cline-pass/*` 请求不会命中已耗尽池，同时具备回归测试。
- 验证：`go test ./internal/server/biz/provider_quota -run 'TestCline_CheckQuota_(MixedScopeExhaustsWholeChannelFromPassPool|DirectOnlyUsesBalanceInformationally)$'`；`go test ./internal/server/orchestrator -run 'TestQuotaRoutingGate|TestSelectCandidates_empty_loadBalancers_still_gates_exhausted_candidate'`。

### U14 测试流量与生产渠道健康状态隔离

- 2026-11-03 上游 `deaa6b49` 的 gqlgen helper 搬迁目标已由本地 `dashboard_cached_queries.go` 实现，保留单一定义，不重复搬入 `dashboard_helpers.go`；生成后仍须验证 production 过滤、execution 实际模型和清理主请求后的统计。
- 2026-10-27 独立整合：上游 Dashboard 共享聚合继续使用 `productionUsageLogQuery`，九个 request/token/cost widget 不混入诊断；`dashboard_cached_queries.go` 承载上游缓存辅助函数，不能放回 gqlgen 管理的 resolver 文件，否则生成时会被注释删除。代码 `internal/server/gql/dashboard_usage_aggregates.go`、`internal/server/gql/dashboard_cached_queries.go`；定位 `git log -S'productionUsageLogQuery' -- internal/server/gql/dashboard_usage_aggregates.go`；验证 `go test ./internal/server/gql -run 'Dashboard|CachedDashboard'`。
- 凭据刷新兼容：诊断请求跳过生产凭据刷新，测试已禁用的指定 Key 时，重试不能改测其他健康 Key；上下文、request 和 execution 三种 test source 都有效，execution reset 后仍保留此身份约束。与 U01 的刷新兼容修复同一独立提交，回归在 `retry_channel_refresh_fork_test.go`；定位：`git log -S'diagnosticRetry' -- internal/server/orchestrator/retry_channel_refresh.go`。
- 本次上游整合：采用 `b8bb3421` 的 System One 渠道/单 Key/批量 Key 测试格式和角色级 prompt protection；沿用 test source 的生产健康隔离，新增协议测试不替代本条隔离约束。
- 本次独立兼容修复：上游 `5653bf0a` 新增单候选和重试选择计数，必须先检查 test source；多 Key 轮换按真实尝试计数，但诊断重试不进入生产计数。代码、测试与文档在 merge 后独立提交，可用 `git log -S'trackCurrentChannelSelection(ctx context.Context)' -- internal/server/orchestrator/outbound.go` 定位。用户文档：`docs/en/guides/load-balance.md`、`docs/zh/guides/load-balance.md`。
- 本次上游整合：`6755e3bd` 的 fastestModels 空目录修复应用到本地 execution 查询：使用 `LEFT JOIN models` 与模型 ID 回退，保留 `se.source`/`ul.source` 过滤及无 requests JOIN 的既有语义。
- 生命周期：`等待上游吸收`
- 原始意图：channel test/probe 是诊断行为，不能改变生产路由、自动禁用或成功率统计。
- 必须保持：test source 不进入 channel/API Key failure counters、EWMA、load balancer、auto-disable、dashboard/channel metrics；测试成功也不能清空生产已累计的失败状态；测试 request/execution 本身仍可保存和查看。
- 代码锚点：`internal/ent/schema/request_execution.go`、`internal/server/orchestrator/health_state.go`、`internal/server/orchestrator/performance.go`、`internal/server/biz/channel_metrics.go`、`internal/server/gql/channel_performance_helpers.go`、`internal/server/gql/qb/throughput.go`。
- 提交锚点：`c9080fa2`。
- 合并审核：upstream `783611df` 的凭据恢复实现没有覆盖测试流量隔离；同时检查实时内存状态、应用重启后的数据库重建、dashboard raw query 和 auto-disable，只在一层过滤不够。
- 上游吸收条件：upstream 在上述四层统一排除 test source，并保留诊断记录。
- 验证：`go test ./internal/server/biz ./internal/server/orchestrator ./internal/server/gql ./internal/server/db -run 'TestSource|SkipHealthStateTracking|Probe|BackfillRequestExecutionSource'`。

### U15 前端交互和权限回归修复

- 2026-11-23 配合上游 `server.base_path`：登录回跳先移除部署前缀进行所选项目的权限匹配，再保留原浏览器 URL 跳转；更新/回滚后的健康探测同样使用部署前缀。回归：`frontend/src/features/auth/data/auth-redirect.test.mjs`、`frontend/src/features/system/data/update-contract.test.mjs`；定位：`git log -S'prefixed login returns preserve' -- frontend/src/features/auth/data/auth-redirect.test.mjs`。用户说明见中英 quick-start。

- 2026-11-10 适配 DayPicker 10：价格计划和模型日期日历使用 `autoFocus`，删除旧通用日历的 `day_selected` 别名并保留 `selected` 样式。仅同步已删除的 API，不改日期含义和选择行为；代码锚点：`frontend/src/components/ui/calendar.tsx`、`frontend/src/components/price-schedule-editor.tsx`、`frontend/src/features/models/components/models-action-dialog.tsx`。完整 TypeScript 检查与合并前基线比较无新增错误，既有错误不在本次范围。
- 2026-11-07 设置页拆分兼容：旧 `/system?tab=…` 书签和登录回跳转到对应新设置页并保留标签；原来隐藏 `/system` 的偏好只迁移一次，三个新设置入口也保持隐藏，之后仍可独立调整或重置。Beta 选择继续放在 tabs 父层。回归：`frontend/src/routes/_authenticated/system/index.test.mjs`、`frontend/src/stores/sidebarPrefsStore.test.mjs`、`update-contract.test.mjs`；当前独立修复定位：`git log -S'HIDDEN_NAV_ITEMS_MIGRATION_VERSION_KEY' -- frontend/src/stores/sidebarPrefsStore.ts`。用户说明：中英 quick-start。
- 本次独立整合：`bb4e4aae` 升级 i18next 26 后不再支持旧 `interpolation.format`；初始化前通过 formatter service 注册 currency，保留 USD 默认、窄符号、locale 和小数精度。代码/真实运行回归：`frontend/src/lib/i18n.ts`、`i18n.test.mjs`；定位 `git log -S"instance.services.formatter" -- frontend/src/lib/i18n.ts`。用户说明在中英 cost-tracking 指南。
- 本次上游整合：`4352a73f` 将渠道名左对齐并放在状态图标前；保留 fork 状态图标的操作权限和 tooltip。`177edbfc` 的批量标签管理与 `46687ed6` 的完成后实时预览保留属于 upstream 能力。
- 本次上游整合：`be347865` 强制隐藏仅用于筛选的 `model` 虚拟列，避免固定表格布局中空列占宽；这是 upstream 修复，不登记为独立 fork 能力。`216c278d` 保留拉取模型后手动添加模型的入口，同时仍须保留本地按可用 Key 发现模型的行为。
- 生命周期：`等待上游吸收`
- 原始意图：小型前端回归不应在切换视图时重置用户输入、暴露无权限操作或拒绝后端合法 ID。
- 必须保持：data storage 表格数据引用稳定，编辑输入不因 render 重置；更新检查的 **包含 Beta 版本**在系统设置标签切换期间保持、页面刷新后重置；禁用 Key 提示有可读对比度；thread/trace/detail 状态动作要求 `write_requests` 并携带当前 project header；brand settings 可公开读取，但受保护 system settings 仍要求 `read_settings`。
- 代码锚点：`frontend/src/features/data-storages/index.tsx`、`frontend/src/features/channels/components/channels-columns.tsx`、`frontend/src/features/request-status-management.test.mjs`、`frontend/src/features/threads/components/thread-detail-page.tsx`、`frontend/src/features/traces/components/trace-detail-page.tsx`、`frontend/src/features/prompts/data/schema.test.mjs`、`frontend/src/features/system/components/about-settings.tsx`、`frontend/src/features/system/components/tabs.tsx`、`frontend/src/features/system/data/system-permissions.test.mjs`、`frontend/src/features/system/data/update-contract.test.mjs`。
- 用户文档：`docs/en/getting-started/quick-start.md`、`docs/zh/getting-started/quick-start.md`；当前用户影响记录在 `CHANGELOG.md` 的 `Unreleased`。
- 提交锚点：`b5d19692`、`151e1d4e`、`374cbd81`；相关 merge resolution：`3356f5bd`、`864c15a3`；本次 Beta 选择状态修复可用 `git log -S'onIncludeBetaChange' -- frontend/src/features/system/components/about-settings.tsx frontend/src/features/system/components/tabs.tsx` 定位。
- 合并审核：upstream `7cd1aee9` 已吸收部分 project role UI/effective scope 行为，`d232d343` 已等价吸收 prompt GUID 实现，`800bb72f` 已吸收 auto-refresh 控件；`131dc03d` 引入的 Beta 选择仍位于会随标签卸载的 About 子组件。本地仍保留 prompt regression test，data storage、Beta 选择的父级状态、状态动作 permission/project header 和 system settings 边界仍需独立验证。以行为测试逐项判断，不要因为 upstream 重构组件就删除测试覆盖，也不要用 `forceMount` 让所有设置页常驻。
- 上游吸收条件：对应 UI 行为和 permission test 已在 upstream 等价存在；允许逐项删除已吸收的小修复。
- 验证：`cd frontend && node --test src/features/request-status-management.test.mjs src/features/prompts/data/schema.test.mjs src/features/system/data/system-permissions.test.mjs src/features/system/data/update-contract.test.mjs`；data storage 输入需做组件交互检查。

### U16 多项目权限和邀请生命周期安全

- 2026-11-07 整合 `6c5cfe6e` 的插件身份隔离：邀请创建用原调用者检查项目管理及角色授予权限，固定数据库操作使用 `RunAsHost`，保留 active project 行锁和事务；不能在 host context 上校验调用者权限。回归：`internal/server/biz/invitation_plugin_test.go` 与既有邀请生命周期测试。
- 本次独立整合修复：JWT 续期后的登录 return-to URL 除同源检查外，还须通过当前项目的路由权限；不借用其他项目 scope，失败回退原安全落点。密码和 OIDC 使用同一 `getAuthenticatedLanding`；定位：`git log -S'returnPath?: string' -- frontend/src/features/auth/data/auth-redirect.ts`。
- 本次独立兼容修复：上游 `3bc6075e` 的隐藏菜单回退必须通过所选项目的权限检查；密码和 OIDC 登录均复用同一落点函数，无可见且有权限的候选时保留原安全落点。代码、测试与文档在 merge 后独立提交，可用 `git log -S'navigation?: { hiddenItems: string[]; candidates: string[] }' -- frontend/src/features/auth/data/auth-redirect.ts` 定位。用户文档：`docs/en/getting-started/quick-start.md`、`docs/zh/getting-started/quick-start.md`。
- 本次上游整合：`dfb17549` 将 `8c5f0ab1` 的登录/退出时清空项目改为按账号隔离 membership 查询缓存，并在选中项目验证完成前阻止项目查询；仍保留本地 `getAuthenticatedLanding` 对可访问项目和落地页权限的检查。
- 生命周期：`等待上游吸收`
- 原始意图：system scope、project membership 和 project role 不能跨项目拼接；公开邀请入口不能成为权限绕过、竞争条件或 token 泄露点。
- 必须保持：effective project scopes 只在所属项目内计算；登录后只跳转到用户真实可访问的 dashboard/playground/profile；邀请绑定 active project，正确处理过期、max uses、并发注册/删除项目和 deleted row；token 使用 32-byte randomness；公开 get/register endpoint 分别限流；access log 使用 route template，不能记录真实 invitation token；错误使用结构化 4xx code。
- 代码锚点：`frontend/src/config/route-permission.ts`、`frontend/src/features/auth/data/auth-redirect.ts`、`internal/server/biz/invitation.go`、`internal/server/biz/project.go`、`internal/server/api/invitation.go`、`internal/server/routes.go`、`internal/server/middleware/ip_rate_limit.go`、`internal/server/middleware/access_log.go`。
- 提交锚点：merge resolution `94d4f989`。
- 合并审核：upstream `7cd1aee9` 已吸收角色绑定与部分 effective scope 行为，但 fork 仍保留 active project 串行化、删除竞争、过期/max-use、结构化错误、token logging 和 rate limit 约束；前端 route guard 不是服务端授权替代品。
- 上游吸收条件：upstream 服务端和前端都提供等价边界及并发/权限测试。
- 验证：`go test ./internal/authz ./internal/server/biz ./internal/server/api ./internal/server/middleware -run 'Invitation|ProjectPermission|IPRateLimit|RouteTemplate|SystemScope'`；`cd frontend && node --test src/features/auth/data/auth-redirect.test.mjs`。

### U17 Analytics 查询正确性和权限隔离

- 2026-12-01 插件任务兼容：无登录用户的任务安装身份只能使用 `PluginInstallationGranted` 确认的显式系统授权；有登录用户的插件继续取用户权限与安装授权交集，不继承手动触发者的 Owner 权限。撤权立即生效，原始请求和用户接口保持各自边界。代码：`internal/authz/scope.go`；回归/定位：`git log -S'TestHasSystemScope_PluginInstallationGrants' -- internal/authz/scope_plugin_fork_test.go` 及 `TestPluginTaskDashboardUsesInstallationGrant`。用户说明：中英 cost-tracking 与 development/plugins；验证 `go test ./internal/authz ./internal/server/gql -run 'TestHasSystemScope|TestPluginTaskDashboardUsesInstallationGrant|TestPluginTokenStatsActualQuery'`。
- 2026-11-07 插件兼容：`HasSystemScope` 对 User/Plugin 统一使用 `EffectiveSystemScope`；插件只能使用真实用户系统权限与安装授权的交集，项目成员/角色权限仍不能提升为系统权限，且不授予通用 bypass。回归：`internal/authz/scope_plugin_fork_test.go`、`internal/server/gql/plugin_token_stats_test.go`；当前独立修复定位：`git log -S'TestHasSystemScope_PluginUsesSystemGrantIntersection' -- internal/authz/scope_plugin_fork_test.go`。用户说明：中英 cost-tracking。
- 秒级范围的跨时区保护：近 12 个月使用 365 个浏览器本地日，为统计时区的 366 日上限预留余量；闰年最后一天的“本年”提示手动缩短范围，不静默裁剪。回归：`frontend/src/features/analytics/utils/date-range.test.mjs` 的真实快捷按钮回调测试。
- 本次独立整合：`2851a192` 秒级 Time 输入接入本地权限、366 个本地日上限与 DST 分段；筛选选项查询同步 Time，默认/重置为近 30 个本地日 RFC3339，保留近 12 个月快捷项。`dc68318c` 的 PostgreSQL DISTINCT ON 排行继续过滤 production 并按 execution 实际模型统计；不依赖已清理的主请求。回归：`analytics_time_range_test.go`、`qb/throughput_daily_test.go`、`frontend/src/stores/analyticsStore.test.mjs`。当前功能提交定位 `git log -S'startDate.toISOString()' -- frontend/src/stores/analyticsStore.ts`。用户说明：中英 cost-tracking 指南。旧页面发送日期字符串或旧 metadata 字段会被新 schema 拒绝，升级后须刷新；没有持久化筛选状态迁移。
- 2026-10-27 已确认模型每日性能继续按 execution 的实际模型统计，不采用 upstream 按 request 别名统计的新断言。去重及缓存优化保留，清理主请求后冷缓存查询仍保留模型/渠道性能。回归/当前变更定位：`git log -S'TestModelPerformanceStatsUsesExecutionModelAfterRequestGC' -- internal/server/gql/dashboard_performance_test.go`。
- 本次独立整合修复：`ba84cab8` 的 tok/s、TTFT 查询复用本地 production/dateRange/scope 约束，并保持无归属及已删除 Key/用户的统计归属一致，不能让新增性能列静默丢行。回归：`TestAnalyticsDimensionStats` 所属 `analytics_performance_test.go`；定位：`git log -S'Missing key/user attribution remains a visible row' -- internal/server/gql/analytics_performance_test.go`。
- 本次上游整合：`dfb17549` 的项目就绪保护保留；Analytics 用户/API Key 筛选仍按本地 system scope 与联合权限条件启用，不能改回仅检查 `read_users`。
- 生命周期：`等待上游吸收`
- 原始意图：analytics 结果必须可复现、受权限约束，并明确展示失败或截断，不能把测试流量或越权 identity 维度混入统计。
- 必须保持：只统计 production usage；日期范围有上限并按配置 timezone 正确跨越 DST；project/channel/API Key/user/model 维度分别校验 system scope，project membership scope 不能冒充 system scope；保留 deleted channel attribution；用户维度和 personal Key 过滤正确；前端只请求和展示获授权维度，错误与 truncation 明示。
- 代码锚点：`internal/authz/scope.go`、`internal/server/gql/analytics.graphql`、`internal/server/gql/analytics.resolvers.go`、`internal/server/gql/analytics_helpers.go`、`frontend/src/features/analytics/`、`frontend/src/stores/analyticsStore.ts`。
- 提交锚点：merge resolution `ee209fd8`。
- 合并审核：检查 SQL/Ent predicate、timezone segmentation、limit/truncation、deleted relation fallback 和前端 query enablement；不能只比较图表外观。Upstream `ce8d6e7d` 已吸收 faceted filter 交互，但未替代 fork 的权限 gating、服务端搜索、日期感知 model options、错误重试和 user/API Key 联合权限约束。
- 上游吸收条件：upstream 有等价 resolver、authorization、DST、production-only、deleted attribution 和前端 error/truncation 测试。
- 验证：`go test ./internal/authz ./internal/server/gql -run 'Analytics|SystemScope'`；运行 frontend analytics unit tests（若新增统一入口，应在本文同步命令）。

### U18 渠道候选去重和重试预算语义

- 2026-12-01 Realtime `SelectAll` 兼容：单个候选也必须经过配额门控，不能沿用普通选择的单候选早退而放行耗尽渠道；显式忽略配额仍有效，诊断选择继续不记录生产选择次数。代码：`internal/server/orchestrator/candidates.go`；回归/定位：`git log -S'TestSelectAll' -- internal/server/orchestrator/candidates_quota_fork_test.go`；验证 `go test ./internal/server/orchestrator -run 'TestSelectAll|TestQuotaFallback|TestQuotaRouting|TestRealtimeCandidateSelection'`。用户说明：中英 api-reference/realtime。
- 2026-11-18 采用 `5e31b7f4` 的上游流空闲超时：HTTP 请求和解码路径继续携带 fork `TransportError`，超时只取消当前上游 attempt，不能变成客户端取消。内容输出前沿用不同渠道的重试预算，输出后不重试；完整终态后的费用与成功判定仍由 U04/F04 处理。独立回归覆盖裸及包装后的 `ErrStreamIdleTimeout`、无换渠道预算、内容前切换和内容后失败；代码/验证：`internal/server/orchestrator/retry_transport_test.go`，`go test ./internal/server/orchestrator -run '^TestRetryTransport(Classification|Pipeline)$'`。定位：`git log -S'cross channel idle timeout before content' -- internal/server/orchestrator/retry_transport_test.go`。
- 2026-11-11 整合 `8529df6a` 的配额备用队列：先尝试首选渠道，失败且仍有换渠道预算时才进入未耗尽的背压渠道；备用队列排除首选队列中的渠道，不能借重复渠道获得第二份重试预算。备用渠道内部按优先级合并同协议模型，即使已达到渠道数上限也保留已选渠道的模型回退和每模型协议元数据；不能把背压模型提前合入首选队列。普通、sticky 和无负载均衡入口共用此约束。独立修复定位：`git log -S'TestQuotaFallbackDoesNotRevisitPreferredChannel' -- internal/server/orchestrator/candidates_quota_fork_test.go`；用户说明：中英 channel-management；回归：`TestQuotaFallbackDoesNotRevisitPreferredChannel`、`TestQuotaFallbackRetainsModelsAfterChannelLimit`。
- 2026-11-11 采用 `d8455a8d` 的 HTTP/2 `INTERNAL_ERROR`、`REFUSED_STREAM` 和 `GOAWAY` 分类；内容输出前仍直接换渠道，预算为零则失败，输出后不重试。该分类不包含 `PROTOCOL_ERROR`，不能概括为处理所有 HTTP/2 错误。
- 本次上游整合：`f552c44a` 统一 reset/broken pipe 分类；保留 fork `CanRetryContext` 的 transport failure 直接换渠道策略，不能因分类器扩展而改成同渠道或换 Key 重试。此策略独立于 U04 的已完成响应尾部错误处理。
- 本次上游整合：`40636bbd` 取消 sticky channel 一次失败即跳过的特殊规则，使其遵循普通同渠道重试设置；保留 fork `CanRetryContext` 的多 Key 轮换、本地 admission/transport 错误过滤和不同 channel 预算去重。
- 生命周期：`等待上游吸收`
- 原始意图：`MaxChannelRetries` 表示可尝试的不同 channel 数量，不能被同一 channel 的多条模型关联消耗完。
- 必须保持：每个 priority group 先按 channel ID 去重；同一 channel 的 model fallback 可在选中后合并；跨 priority 仍只占一个 channel budget；不同 `APIFormat` 的候选绝不合并；selection tracking 每个实际候选 channel 只记一次。
- 代码锚点：`internal/server/orchestrator/candidates.go`、`internal/server/orchestrator/candidates_loadbalance_test.go`。
- 提交锚点：merge resolution `94d4f989`。
- 合并审核：upstream `c095efbf` 已吸收可配置 load-balancer strategy，`b4d1fd04` 修复了 conditional association fallback，但两者都未等价替代 fork 的不同 channel 重试预算和 API format 隔离；不要按 association candidate 数量截断，用“同 channel 同 priority”“同 channel 跨 priority”“同 channel 不同 API format”三个矩阵检查，并同时保留 upstream 的条件 fallback 测试。
- 上游吸收条件：upstream 提供相同 retry budget 含义和三类回归测试。
- 验证：`go test ./internal/server/orchestrator -run 'CountsDistinctChannels|DoesNotMergeModelsAcrossAPIFormats|TestQuotaFallback|TestRetryTransportPipeline'`。

### U19 内置模型目录 Schema 兼容

- 2026-11-10 采用上游按需加载及 5 分钟编码缓存。独立兼容修复让未过滤的远程/内置目录也移除非法 `experimental` 值，并保留未知字段和大整数；过滤目录继续复用旧归一化和内嵌模型增量。回归：`TestCatalogService_NormalizesExperimentalInBothVariants`；当前变更定位：`git log -S'normalizeCatalogJSONExperimental' -- internal/server/biz/catalog.go`。
- 生命周期：`等待上游吸收`
- 原始意图：内置模型目录必须始终符合自身解析 schema，不能因单条上游模型数据格式错误而让整个目录加载失败。
- 必须保持：兼容上游 `experimental` 的布尔实验标记和结构化模式配置；Fast 等模式及价格只从对象形态读取，布尔形态不能参与价格计算；后端和同步脚本仅丢弃既非布尔也非对象的异常值；同步目录后必须通过后端归一化、前端整表解析和布尔标记价格隔离测试。
- 代码锚点：`internal/server/biz/catalog.go`、`internal/server/biz/catalog_filter.go`、`internal/server/biz/catalog_filter_test.go`、`internal/server/biz/catalogdata/providers.json`、`frontend/src/features/models/data/providers.schema.ts`、`frontend/src/features/models/data/providers.schema.test.mjs`、`frontend/src/features/models/data/providers-schema.test.mjs`、`scripts/sync/sync-model-developers.js`。
- 用户文档：维护者内部数据兼容修复，不新增配置或 API，无独立用户文档和 changelog 条目。
- 提交锚点：本次修复可用 `git log -S'normalizeCatalogExperimental' -- internal/server/biz/catalog_filter.go` 定位。
- 合并审核：upstream `4483c2e4` 已把目录拉取迁移到后端，`6f729f7c` 用布尔/对象联合类型接受 `deepseek-v4-flash-vision-exp` 的 `experimental: true`；`dbeed3e6` 新增完整内置目录的 schema 解析测试，`0d85ba60` 补齐腾讯 HY 4 系列模型筛选。合并时必须保留联合类型，并确认结构化扩展价格仍能解析、布尔标记不会进入价格目录调用方。
- 上游吸收条件：upstream 同时保留布尔/对象联合类型、结构化模式价格和调用方类型收窄测试。
- 验证：`go test ./internal/server/biz -run 'TestNormalizeCatalogExperimental|TestCatalogService'`；`cd frontend && node --test src/features/models/data/providers.schema.test.mjs src/features/models/data/providers-schema.test.mjs src/features/channels/data/model-price-catalog.test.mjs`。

### U20 Release 二进制应用内更新

- 生命周期：`长期保留`
- 原始意图：Docker 和“可执行文件目录由运行用户拥有”的进程管理器托管 Release 部署，应能直接从管理界面完成版本升级和历史版本回滚，不再要求操作者手工进入服务器替换二进制。
- 必须保持：复用现有 stable/beta 版本选择；只在受支持的非 Windows Release 构建显示安装入口；只接受 AxonHub 版本标签；历史列表最多展示严格早于当前版本的最近 3 个 Release，并保持 stable/beta 和 fork 类型一致；回滚目标必须重新通过服务端历史列表校验，不能信任前端传入任意 tag；升级与回滚均按当前平台下载 GoReleaser ZIP，必须校验同一 Release 的 `checksums.txt`；限制下载和解压大小；在可执行文件同目录保留 `.backup` 并原子替换；只有 `write_settings` 系统权限可查询历史、安装、回滚或重启；重启只退出进程并依赖 Docker/systemd 等 supervisor 拉起；推送新的 fork 版本标签后同时发布 Docker 镜像、ZIP 和 checksum，且 fork 发布不写 upstream Homebrew tap。
- 代码锚点：`internal/server/biz/update.go`、`internal/server/api/system.go`、`internal/server/routes.go`、`frontend/src/features/system/components/about-settings.tsx`、`.github/workflows/release.yml`、`.github/workflows/stable-fork-release.yml`、`Dockerfile`、`docker-compose.yml`。
- 用户文档：`docs/en/getting-started/quick-start.md`、`docs/zh/getting-started/quick-start.md`、`docs/en/index.md`、`docs/zh/index.md`、`README.md`；发布说明：`CHANGELOG.md`。
- 提交锚点：本次变更可用 `git log -S'InstallVersion' -- internal/server/biz/update.go` 定位。
- 合并审核：不能把“检测到 tag”等同于“可安装”；fork tag 必须有公开 Release 资产。历史回滚也不能接受任意用户输入的 tag，必须保持同渠道、同 fork 类型、严格旧于当前版本并重新校验服务端白名单。保留 SHA-256 校验、可信 GitHub 下载域、大小限制、同文件系统替换、权限检查和 supervisor 重启边界。Docker 必须让非 root 运行用户能写可执行文件目录；不要引入 Docker socket。
- 上游吸收条件：产品能力长期保留；仅在 fork 不再维护自有 Release，或 upstream 提供等价的二进制安装、发布资产和回归测试时重新评估。
- 验证：`go test ./internal/server/biz -run '^TestUpdate'`；`go test ./internal/server/api -run '^TestSystemUpdateHandlersRequireWriteSettings$'`；`cd frontend && node --test src/features/system/data/update-contract.test.mjs`；检查 fork release 同时包含平台 ZIP、`checksums.txt` 和 Docker tag。

### U21 Codex 定时任务启动项兼容

- 生命周期：`等待上游吸收`
- 原始意图：Codex App 以缺少 `call_id` 的 `automation_update` function output 启动定时任务时，不能让所有 Responses 上游以 400 拒绝请求。
- 必须保持：仅将缺少 `call_id` 且名称为 `automation_update` 的启动项转换为普通 user message；带 `call_id` 的真实工具结果继续使用既有工具续链语义；转换后发往上游的请求不再包含无锚点的 `function_call_output`。
- 代码锚点：`llm/transformer/openai/responses/inbound.go`、`llm/transformer/openai/responses/integration_test.go`。
- 用户文档：`docs/en/guides/codex-integration.md`、`docs/zh/guides/codex-integration.md`；当前用户影响记录在 `CHANGELOG.md` 的 `Unreleased`。
- 提交锚点：本次修复可用 `git log -S'Codex cron bootstraps' -- llm/transformer/openai/responses/inbound.go` 定位。
- 合并审核：`fba2d648` 在 HTTP outbound 规范化已识别的无 call ID 启动输出，部分覆盖本场景；fork 的 inbound `automation_update` 特例仍覆盖后续协议转换和 WebSocket，不能仅凭 HTTP 支持删除。审核时必须检查完整 inbound-to-outbound 请求，不能只确认 `id` 或 `name` 被保留；最终上游载荷必须是合法 user message。
- 上游吸收条件：upstream 能识别 Codex 定时任务启动项，并有真实请求形状的 inbound-to-outbound 回归测试。
- 验证：`cd llm && go test ./transformer/openai/responses -run '^TestTransformRequest_NormalizesCodexAutomationBootstrap$' -count=1`。

### U22 Codex 模型目录协议适配

- 生命周期：`等待上游吸收`
- 原始意图：Codex 目录刷新不能因普通 OpenAI `data/id` 格式而解析失败，也不能因不完整元数据覆盖而丢失模型指令、上下文和工具能力。
- 必须保持：`/v1/models` 的非空 `client_version` 参数选择 `models/slug` 格式；普通请求及单独 `include=all` 保持原格式。Codex 请求直接复用上游 `CodexCompatibilityHandlers.ListModels`，通过选定的 Codex 渠道实时获取目录，按调用者可见 ID 精确取交集；来源可用时空交集返回 `models: []`，响应不得泄露其他 Key/项目的模型。完整保留来源的推理默认值和档位、instructions、工具、上下文、扩展字段、顺序及 visibility。不再维护内置快照或合成未知/前缀别名的描述。来源凭据不来自调用者；未配置来源返回 503，上游不可用或目录非法返回 502。`/v1` 发现需要配置目录来源，但不要求开启 `/codex` 兼容开关。
- 两个入口向来源传递显式 `Originator` 和 `X-Codex-Beta-Features`，按渠道、版本和这两个值隔离并发查询。允许来源渠道覆盖或删除协商头。先应用渠道 UA 覆盖（包括 copy/rename），再用查询版本生成缺省 UA。禁止复制调用方的账号、凭据、原始 UA 或会话头。不得根据 Persistent 指令和预算推断固定推理档位。
- 仅为调用者可见、上游已列出且 ID 精确匹配的模型追加已启用卡片勾选的缺失档位。保留上游已有档位及描述、默认值、顺序和未知字段。空列表、缺失字段和 `null` 可以补齐，无法识别的格式保持原样。不得按预算或型号自动添加档位，不得修改共享目录、普通 OpenAI 列表或推理参数。卡片支持 `ultra`，仅 `gpt-6.3-astra` 可选和补齐 `persistent`。Pi 仅导出自身支持的等级。
- 卡片同步与导入见 `frontend/src/features/models/data/reasoning-efforts.ts`、`internal/server/biz/model_catalog_apply.go` 和 `internal/server/biz/model_reasoning.go`。沿用 `internal/server/biz/model.go` 的可见性查询，不能单独按卡片放宽权限。当前变更定位用 `git log -S'ListVisibleModelEfforts' -- internal/server/biz/model.go`。前端验证用 `cd frontend && node --test src/features/models/data/reasoning-efforts.test.mjs src/features/apikeys/data/pi-models-config.test.mjs`。
- 代码锚点：`internal/server/api/openai.go`、`internal/server/api/codex_compatibility.go`、`internal/server/biz/codex_catalog.go`、`llm/transformer/openai/codex/constants.go`、`internal/server/codex_models_routes_test.go`、`internal/server/biz/codex_catalog_test.go`。
- 用户文档见 `docs/en/guides/codex-integration.md`、`docs/zh/guides/codex-integration.md`、`docs/en/guides/model-management.md`、`docs/zh/guides/model-management.md`，各语言索引及 README。用户影响记录在 `CHANGELOG.md` 的 `Unreleased`。
- 提交锚点：格式分流见 `git log -S'listCodexModels' -- internal/server/api/openai.go`，本次协商修复用 `git log -S'FetchCodexCatalogForClient' -- internal/server/biz/codex_catalog.go` 定位。
- 合并审核：2026-11-19 按维护者要求采用 `ca3059fe` 的实时目录方案，删除旧静态描述及其前缀/回退行为，仅保留 `/v1` 的格式协商入口。2026-11-23 采用 `daa5d9710` 的 npm 最新稳定客户端版本查询，保留显式 client_version、渠道 Version/UA 覆盖优先级及联网失败回退；这只是查询版本回退，不是旧完整模型快照。两条目录路径必须共享处理逻辑，不能重新引入会过期的模型快照或另一套元数据合成。升级需要选择目录来源，并使用来源中存在的精确模型 ID；服务端不会强制客户端刷新或覆盖本地 `model_catalog_json`。
- 上游具备等价的目录格式与请求头协商、并发隔离、权限过滤、按卡片补齐档位、完整模型元数据及回归覆盖后，可移除此项。
- 验证用 `go test ./internal/server ./internal/server/api ./internal/server/biz -run 'TestCodexRoutes_(CallerIntersection|CatalogErrors|InvalidSource|SettingReadFailure|LiveReasoningMetadata|LegacyCatalogRequiresSource|CatalogNegotiation|ModelCardLevels)|TestCodexCatalog_(ClientVersionPrecedence|ConcurrentNegotiation|ModelCardLevel)|TestCatalogImportModelCardLevels|TestOpenAIHandlers_(ListModels|RetrieveModel)' -count=1`。

## Upstream Merge 审核清单

1. 确认 worktree、当前分支、upstream 默认分支和将要合入的精确 SHA。
2. 记录 merge 前本文基线；用路径级 diff 检查每个 `长期保留` 条目。
3. 对 conflict file 先定位所属能力，再选择或重写 resolution；必要时用 `git show --remerge-diff <merge>` 查看历史人工 resolution。
4. 对 `等待上游吸收` 条目比较行为和测试，不按提交标题或同名字段判断等价。
5. schema 变化遵循仓库生成规则；`llm/` 是独立 Go module，相关命令从 `llm/` 目录运行。
6. 先运行受影响能力列出的最小验证，再按用户授权和 `AGENTS.md` 扩大验证范围。
7. 更新本文基线、路径、提交锚点和生命周期；删除已吸收条目。
8. 确认代码和 `FORK.md` 在同一提交，且 `git diff --check` 通过。

## 明确不记录

- 2026-11-16 维护者确认移除 Codex 风格 Responses 预设（原 F03）：删除渠道/LLM/GraphQL 字段、前端开关及专用缺省填充，不再作为 fork 能力；后续合并不得恢复。旧数据库及备份中的 `codexStyleResponses` 按未知 JSON 字段忽略，不批量改写历史配置；GraphQL 客户端须移除该字段并刷新旧前端。原有 Codex 必需转换、共享会话缓存策略、session/header 规范化、Images 及显式 Fast/Ultrafast 保留。用户迁移说明在中英 channel-management、README/索引与 `CHANGELOG.md` 的 Unreleased。变更定位：`git log -S'applyCodexStyleResponsesDefaults' -- llm/transformer/openai/codex/outbound.go`；验证：`go test ./internal/objects ./internal/server/gql -run 'RemovedCodexStylePreset'`、`cd llm && go test ./transformer/openai/codex ./transformer/openai/responses`。
- 请求正文分块去重（原 U23）已由 `7af565b5`（PR #2999）等价吸收：保留原始 JSON、同项目共享、尾部复用、并发事务/回收和外存 GraphQL 回归均进入上游基线；不再作为独立 fork 能力。1.5 execution 备份与父 thread 保留规则仍由 F05/F06 维护。
- `cd94f9cf` 仅忽略本地 Codex 工作目录，不是产品能力。
- `fbb7dd63` 与 `a8c22a5c` 最终净效果为回滚，不作为当前行为差异。
- 2026-11-10 维护者确认默认模型列表跟随 upstream，撤销原 U06 的额外 Astra、`gpt-5.6` 和 `claude-opus-5` 默认条目；不修改既有渠道支持模型，不限制手动配置。
- 未使用的 `Channel.APIKeySelectionStrategy()` 方法及旧策略配置字段删除，统一 Key 调度保留。
- 原 U23 的旧生图主模型字段及兼容接口按上游契约删除；原生 Images 继续直接使用调用方图片模型，不恢复桥接或旧主模型选择。缓存旧前端需要刷新，旧客户端不得再查询/提交已删除字段；旧 JSON 值按标准解码忽略，不执行批量数据库清理。回归：`TestRemovedImageMainModelFieldsNotInSchema`、`TestRemovedAPIKeySelectionFieldNotInSchema`、`TestChannelCodexNativeImagesPreservesRequestedModel`。
- 纯 upstream merge commit 本身不作为能力；只有人工 merge resolution 引入且当前仍生效的行为才作为锚点记录。
- 尚未合入当前 upstream 基线的 upstream-only commits 不属于 fork 差异；合并后再更新本文。
