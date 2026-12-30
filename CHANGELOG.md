## [Unreleased]

### Added

- Unified channel key selection into one eight-strategy selector, retaining weighted sticky and weighted failover settings. Added opt-in per-key retry coverage and a warning when the configured count may miss keys; existing channels now obey configured retry counts unless this option is enabled.
- Added checksum-verified in-app updates, recent version history, and rollback with process-supervisor restart support for supported release and Docker deployments.
- Added per-channel API key rules with status/keyword matching, configurable error thresholds, temporary auto-recovery, and permanent disable/delete actions.
- NeuralWatt channels now show the elapsed monthly energy window marker on the kWh bar and an estimated period quota, matching the other windowed providers.
- Added Codex/OpenAI `ultrafast` service-tier forwarding, request tracking, and display support with independent tier prices.

### Fixed

- Responses SSE error events now retain `truncated: true` when AxonHub shortens an upstream error body, including after a heartbeat before the first token.
- Both Codex catalog endpoints now append missing thinking levels selected on an enabled model card with the same ID. Cards support `ultra` and, for `gpt-6.3-astra` only, `persistent`. If you relied on the old 24-hour budget rule, select `persistent` on that card to keep adding it when missing.
- Codex discovery respects `Originator` and `X-Codex-Beta-Features` across concurrent lookups. Responses and Codex requests retain explicit persistent reasoning settings across HTTP and WebSocket conversions.
- Preserved permission-checked login returns and post-update health checks when AxonHub is deployed under a URL prefix.

- Preserved saved Fast/Ultrafast overrides during endpoint model-price synchronization and prevented duplicate versions on unchanged prices. Cache-write variant prices can now be edited and saved without an aggregate rate.

- Kept per-key quota recovery compatible with manual and temporary disables, honored legacy disabled-key identities, preserved the saved channel status in recovery events, and prevented key deletion from reentering its own quota reconciliation lock.
- Preserved upstream request IDs in WebSocket error frames and their HTTP-adapted responses.
- Reduced repeated request-history tail data during small Responses appends, avoided request-body payload readback on writes, and reused PostgreSQL upsert-returned chunk IDs.
- Restored externally stored execution request bodies in request details when hidden storage metadata is reloaded.
- Deduplicated large database request bodies across calls and execution attempts without losing the original JSON. Preserved legacy reads, full backups, Responses continuation, and retention-safe cleanup; old binaries require an expanded backup before downgrade.
- Kept fork release download tables available without desktop signing, linked Docker Hub to the configured image repository, and preserved existing release notes.
- Kept quota fallback channels distinct from preferred channels while preserving compatible model fallbacks and the existing channel retry budget.
- Preserved tool-result namespaces through Responses and Codex forwarding. Recognized Codex page context without a call ID becomes user input over HTTP; WebSocket keeps the original context for upstream compatibility handlers.
- Switching to model alias settings now confirms before discarding unsaved key aliases, weights, or per-key retry settings. Cancelling preserves those edits.
- Preserved validated Responses terminal outcomes, protocol-adapter errors, and original failure status, headers, and chunks through synchronous stream forwarding and finalization.
- Kept model and price schedule calendars compatible with DayPicker 10, including focus and selected-day styling.
- Preserved granted plugin access to system-level analytics while keeping project permissions isolated from system scopes.
- Kept legacy System Settings tab links and existing hidden-menu preferences working after settings were split into separate pages.
- Reported the saved channel status in plugin credential-recovery events, including recovery from permanent key exhaustion and channels that remain manually disabled.
- Unified disabled-key actions with Key Management, opening the dialog before details load while retaining disable reasons, recovery countdowns, and bulk restore actions.
- Applied model-library exchange rates consistently to base, Fast/Ultrafast, and context-bracket prices while preserving existing schedules and cache-write variants.
- Kept failed keys excluded even when a channel explicitly opts 429 into retry; exhausting keys or the retry budget switches channels.
- Preserved bounded, permission-aware analytics and actual-model production statistics with precise timestamps and PostgreSQL ranking optimizations; default and reset filters now send RFC3339 values.
- Preserved currency symbols, locale selection, default USD, and fractional precision after upgrading i18next.
- Request lists and execution details now prefer the recorded upstream key alias over `keyN`, retaining position fallback for older records and existing channel-write permissions.
- Preserved Fast/Ultrafast prices, provider errors, and original Responses events with delivery-aware stream accounting; stopped blocked pass-through producers safely on conversion failure.
- Preserved Vertex key project/region bindings, aliases, and weights across edits, disabled-key deletion, and model-discovery fallback.
- Preserved configured `usage.cost` injection in automatically forwarded Responses JSON and streams while retaining provider event identities and extension fields.
- Preserved Fast/Ultrafast tracking and canonical session headers over native Responses WebSocket connections; retained failure metadata and tool-search output across pre-content retry handling.
- Applied Fast/Ultrafast billing rules to model-library fallback prices consistently in API usage and stored costs.
- Applied Codex User-Agent opt-in, client fingerprint filtering, and stable session headers to the new native Images path without changing its JSON protocol.
- Kept multi-key retry budgets stable while disabled credentials are refreshed, and kept single-key diagnostics pinned to the selected key across retries.
- Preserved original client headers during Codex fingerprint filtering so failover to other providers retains their attribution headers.
- Aligned missing Fast/Ultrafast prices for published GPT-6/GPT-5.6 models with official API ratios: Astra and GPT-6.1 Sol Ultrafast now falls back to 3× Fast or 6× base. Recognized OpenAI's `fast` alias in billing, catalog imports, and request display; preserved explicit saved prices and historical costs.
- Added input-context pricing for all token items, including service-tier, schedule, and cache-write variant prices. Catalog imports now preserve context thresholds and supported OpenAI Fast/Ultrafast long-context rates. Re-import and save existing fixed prices to enable it; historical usage is unchanged.
- Preserved Responses Lite tool definitions across Responses, Codex relays, and Compact forwarding; unsupported conversion to other protocols now returns an explicit error instead of silently dropping tools.
- Prevented Chat streaming responses from appending a successful finish after an explicit upstream failure, cancellation, or incomplete outcome.
- Kept completed stream usage and costs after trailing disconnects without duplicate success counts or a trailing timeout error.
- Applied project permissions to post-login return URLs and channel-edit permissions to execution key indices; kept performance metrics for unattributed usage.

- Kept password and OIDC login destinations within the user's project permissions when sidebar entries are hidden.
- Excluded diagnostic requests from new single-channel and retry load-balancing counters, while counting production API key rotation attempts.

- Removed the obsolete global Codex image main model selector after adopting native Images endpoints. Legacy settings remain accepted but no longer affect generation or editing; relays must support native Images. Native Responses image tools remain available.

- Preserved separate channel/key disable policies, temporary durations, Retry-After, and explicit disabled settings when integrating global auto-disable rules.

- `/v1/models?client_version=…` now shares the live `/codex/models` catalog, preserving complete reasoning metadata, instructions, and source ordering while keeping ordinary OpenAI discovery unchanged. Existing installations must select a Codex catalog source in Codex Compatibility settings; model IDs must exactly match that source.
- Kept the **Include Beta versions** update-check option enabled while switching between System Settings tabs.
- Preserved usage and cost records when clients disconnect after a streaming response has already completed, without leaving a stale cancellation error on the completed execution.
- Allowed Codex scheduled automations to start when the app sends an `automation_update` output without a `call_id`.

### Changed

- Fork releases now require a new Git tag matching `<upstream-version>-fork.<N>`. Pushing commits to `beta` or `stable` no longer creates a tag or publishes a release.
- Fork desktop publishing requires its own signing credentials and uses the fork update repository. Without a configured public key, local builds have no update feed and automatic desktop publishing is skipped, preserving server and Docker releases.
- Default model lists now follow upstream, removing fork-only quick-add aliases without changing models saved in existing channels.
- Ultrafast requests for models without a verified built-in rate require an explicit tier price. Without one, token usage is recorded with no cost estimate or cost-quota consumption; configured zero prices and historical costs are preserved.
- Removed the obsolete global/channel image main model API fields and the old `apiKeySelectionStrategy` field to match upstream. Refresh cached pages and update external GraphQL clients; channels with only the old strategy field use sticky until a current strategy is saved. Old JSON values are ignored without a database cleanup.
- All dialog footers now share `DialogFooter`/`AlertDialogFooter` variants instead of per-dialog flex classes: `pinned` for sticky footers, `divided` for the top border, `gap` for spacing, `layout`/`align` for row/edge placement. Footers stack full width below `sm` (primary action on top) and sit right-aligned above it; the `content` layout keeps source order for footers that lead with explanatory text. This fixes the Model Association dialog's Cancel/Save buttons rendering with no gap.
- Footer buttons now meet a 44px touch target on phones and keep their normal control height from `sm` up.
- The `/analytics` time range is now precise to the second. `AnalyticsFilter.startTime`/`endTime` take RFC3339 timestamps instead of `YYYY-MM-DD` strings, `analyticsMetadata.earliestTime` replaces `earliestDate` with the earliest usage instant, every range is filtered as an inclusive absolute instant down to the millisecond, and the page uses the shared date-and-time range picker. The trend chart still aggregates per local calendar day.

### Fixed

- Realtime channel selection applies quota routing even with a single eligible channel, preserving explicit ignore-quota policies and diagnostic isolation.
- Realtime prices accept input-context brackets and select rates by total prompt tokens across modalities, while retaining positive-rate validation and existing ordinary-model pricing behavior.
- Plugin tasks can read system analytics through explicit installation grants while preserving user/grant intersections for pages and denying revoked or unrelated permissions.
- Vertex service accounts participate in weighted credential selection, recovery and retry exclusion alongside API keys. Key Management keeps both lists and counts consistent, and exhausted selectors return no usable credential.
- Claude Code model discovery skips disabled saved OAuth credentials and continues to the next key after a preset fallback. Manual and scheduled synchronization preserve existing models instead of accidentally consuming the interactive catalog.
- Dashboard analytics no longer rescan the full usage history for every widget: request, cost, and token widgets share one grouped query, expensive 30-day aggregates are cached, SQLite uses window functions instead of correlated `MAX(id)` scans, and off-screen sections load only when they approach the viewport.
- PostgreSQL fastest-model and fastest-channel resolver rankings use `DISTINCT ON` to select each request's latest successful execution before aggregation; SQLite retains the `ROW_NUMBER` path. `modelPerformanceStats` keeps `ROW_NUMBER` because `DISTINCT ON` measured a 5% regression without the covering index (not yet approved).
- Personal API Key names can be reused by different creators in a project; creating or renaming a key rejects collisions with non-personal keys visible to its creator. Duplicate checks run after create authorization.
- Synthetic weekly credit amounts that parse to NaN or infinity are now ignored instead of leaking into the period money fields and breaking quota persistence.
- Chat Completions requests with `response_format: {"type":"json_object"}` no longer fail on Responses-based channels when only the system prompt mentions JSON. The conversion appends a short reminder to the input so the upstream keyword check passes.

### Removed

- Removed the Codex-style Responses preset and its GraphQL field. Codex/Fenno channels use the normal conversion path; callers can send cache keys, tool choice, and verbosity explicitly. Existing JSON settings ignore the old flag; refresh cached pages and remove the field from GraphQL clients.
- Removed daily `unstable` Docker image publishing. Existing unstable tags stop updating; versioned images and the `beta`/`latest` release channels remain available.
- Wafer quota monitor removed — Wafer is PAYG-only. Legacy wafer quota rows are purged at startup before schema migration when automatic migration is enabled.

v0.4.0

- Introduced thread-aware tracing with zero-SDK integration and configurable trace headers
- Added trace visualization interface for following end-to-end conversations
- Added configurable data storage policies to keep or trim trace payloads based on compliance needs

v0.3.0

- Launched project workspace management with per-project API keys and dashboards
- Improved project-scoped permissions and usage insights

v0.2.0

- Added multimodal image generation via chat completions and image_generation tools
- Documented provider support and sample usage for image workflows

v0.1.1

- Add OpenRouter outbound transformer
- Support Google Gemini OpenAI compatible API
