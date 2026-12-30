package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/looplj/axonhub/internal/ent/apikey"
	"github.com/looplj/axonhub/internal/ent/channel"
	"github.com/looplj/axonhub/internal/ent/model"
	"github.com/looplj/axonhub/internal/objects"
	"github.com/looplj/axonhub/internal/server/biz"
)

func TestCodexRoutes_CallerIntersection(t *testing.T) {
	h := newCodexRouteHarness(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer upstream", r.Header.Get("Authorization"))
		require.Equal(t, []string{"0.162.1"}, r.URL.Query()["client_version"])
		require.Equal(t, "0.162.1", r.Header.Get("Version"))
		require.Empty(t, r.Header.Get("If-None-Match"))
		require.Empty(t, r.Header.Get("Cookie"))
		w.Header().Set("ETag", "upstream-etag")
		w.Header().Set("Set-Cookie", "private-cookie")
		_, _ = w.Write([]byte(`{"extension":true,"models":[{"slug":"B","visibility":"hide","details":{"future":3}},{"slug":"A"},{"slug":"a"},{"slug":"remote-only"}]}`))
	}))
	defer upstream.Close()
	h.db.Channel.UpdateOneID(h.source.ID).SetBaseURL(upstream.URL).
		SetSettings(&objects.ChannelSettings{HeaderOverrideOperations: []objects.OverrideOperation{
			{Op: objects.OverrideOpSet, Path: "Version", Value: "0.170.0"},
		}}).SaveX(h.ctx)
	inference := h.db.Channel.Create().SetName("inference").SetType(channel.TypeOpenai).SetBaseURL("https://example.invalid").SetDefaultTestModel("A").SetSupportedModels([]string{"A", "B", "local-only"}).SetCredentials(objects.ChannelCredentials{APIKey: "infer-key"}).SaveX(h.ctx)
	built, err := h.channels.GetChannel(h.ctx, inference.ID)
	require.NoError(t, err)
	h.channels.SetEnabledChannelsForTest([]*biz.Channel{built})
	require.NoError(t, h.system.SetModelSettings(h.ctx, biz.SystemModelSettings{QueryAllChannelModels: true}))
	require.NoError(t, h.system.SetCodexCompatibilitySettings(h.ctx, biz.CodexCompatibilitySettings{Enabled: true, ChannelID: &h.source.ID}))
	for _, tc := range []struct{ key, model, expected string }{
		{"ah-first", "A", `{"extension":true,"models":[{"slug":"A"}]}`},
		{"ah-second", "B", `{"extension":true,"models":[{"slug":"B","visibility":"hide","details":{"future":3}}]}`},
		{"ah-empty", "local-only", `{"extension":true,"models":[]}`},
	} {
		h.db.APIKey.Create().SetName(tc.key).SetKey(tc.key).SetType(apikey.TypeUser).SetUserID(h.key.UserID).SetProjectID(h.key.ProjectID).SetProfiles(&objects.APIKeyProfiles{ActiveProfile: "only", Profiles: []objects.APIKeyProfile{{Name: "only", ModelIDs: []string{tc.model}}}}).SaveX(h.ctx)
		for _, path := range []string{"/codex/models?client_version=0.162.1", "/v1/models?client_version=0.162.1"} {
			result := h.request("GET", path, tc.key)
			require.Equal(t, 200, result.Code, result.Body.String())
			require.JSONEq(t, tc.expected, result.Body.String())
			require.Equal(t, "no-store", result.Header().Get("Cache-Control"))
			require.Empty(t, result.Header().Get("ETag"))
			require.Empty(t, result.Header().Get("Set-Cookie"))
		}
	}
	require.Equal(t, channel.StatusDisabled, h.db.Channel.GetX(h.ctx, h.source.ID).Status)
}

func TestCodexRoutes_CatalogErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{{"upstream auth", 401, "private"}, {"upstream404", 404, "private"}, {"bad json", 200, "private"}, {"wrong structure", 200, `{"data":[]}`}} {
		t.Run(tc.name, func(t *testing.T) {
			h := newCodexRouteHarness(t)
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer upstream.Close()
			h.db.Channel.UpdateOneID(h.source.ID).SetBaseURL(upstream.URL).SaveX(h.ctx)
			require.NoError(t, h.system.SetCodexCompatibilitySettings(h.ctx, biz.CodexCompatibilitySettings{Enabled: true, ChannelID: &h.source.ID}))
			for _, path := range []string{"/codex/models", "/v1/models?client_version=0.169.1"} {
				result := h.request("GET", path, h.key.Key)
				require.Equal(t, 502, result.Code)
				require.NotContains(t, result.Body.String(), "private")
			}
		})
	}
}

func TestCodexRoutes_InvalidSource(t *testing.T) {
	for _, deleted := range []bool{false, true} {
		h := newCodexRouteHarness(t)
		require.NoError(t, h.system.SetCodexCompatibilitySettings(h.ctx, biz.CodexCompatibilitySettings{Enabled: true, ChannelID: &h.source.ID}))
		if deleted {
			require.NoError(t, h.db.Channel.DeleteOneID(h.source.ID).Exec(h.ctx))
		} else {
			h.db.Channel.UpdateOneID(h.source.ID).SetType(channel.TypeOpenai).SaveX(h.ctx)
		}
		for _, path := range []string{"/codex/models", "/v1/models?client_version=0.169.1"} {
			require.Equal(t, 503, h.request("GET", path, h.key.Key).Code)
		}
	}
}

func TestCodexRoutes_LiveReasoningMetadata(t *testing.T) {
	h := newCodexRouteHarness(t)
	var response atomic.Value
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "0.169.1", r.URL.Query().Get("client_version"))
		assert.Equal(t, "Bearer upstream", r.Header.Get("Authorization"))
		assert.Empty(t, r.Header.Get("Cookie"))
		_, _ = w.Write(response.Load().([]byte))
	}))
	defer upstream.Close()
	h.db.Channel.UpdateOneID(h.source.ID).SetBaseURL(upstream.URL).SaveX(h.ctx)
	ids := []string{"gpt-6.2-sol", "gpt-6.2-astra", "gpt-6.1-terra", "gpt-6.1-sol"}
	inference := h.db.Channel.Create().SetName("inference").SetType(channel.TypeOpenai).
		SetBaseURL("https://example.invalid").SetDefaultTestModel(ids[0]).
		SetSupportedModels(ids).SetCredentials(objects.ChannelCredentials{APIKey: "infer-key"}).SaveX(h.ctx)
	built, err := h.channels.GetChannel(h.ctx, inference.ID)
	require.NoError(t, err)
	h.channels.SetEnabledChannelsForTest([]*biz.Channel{built})
	require.NoError(t, h.system.SetModelSettings(h.ctx, biz.SystemModelSettings{QueryAllChannelModels: true}))
	require.NoError(t, h.system.SetCodexCompatibilitySettings(h.ctx, biz.CodexCompatibilitySettings{Enabled: true, ChannelID: &h.source.ID}))
	levels := make([]map[string]string, 0, 6)
	for _, effort := range []string{"low", "medium", "high", "xhigh", "max", "ultra"} {
		levels = append(levels, map[string]string{"effort": effort})
	}
	for _, defaultEffort := range []string{"low", "medium"} {
		models := make([]map[string]any, 0, len(ids))
		for _, id := range ids {
			models = append(models, map[string]any{
				"slug": id, "default_reasoning_level": defaultEffort, "supported_reasoning_levels": levels,
				"model_messages":                    map[string]string{"instructions_template": "upstream model instructions"},
				"supports_reasoning_effort_updates": true, "future_field": int64(9007199254740993),
			})
		}
		catalog := map[string]any{"models": models, "catalog_revision": defaultEffort}
		body, err := json.Marshal(catalog)
		require.NoError(t, err)
		response.Store(body)
		for _, path := range []string{"/codex/models?client_version=0.169.1", "/v1/models?client_version=0.169.1", "/v1/models?client_version=0.169.1&include=all"} {
			result := h.request(http.MethodGet, path, h.key.Key)
			require.Equal(t, http.StatusOK, result.Code, result.Body.String())
			require.JSONEq(t, string(body), result.Body.String(), path)
			require.Contains(t, result.Body.String(), "9007199254740993")
		}
	}
}

func TestCodexRoutes_CatalogNegotiation(t *testing.T) {
	h := newCodexRouteHarness(t)
	const model = `{"models":[{"slug":"gpt-6.3-astra","default_reasoning_level":"low",
		"model_messages":{"persistent_instructions":"test","persistent_turn_budget":{"budget_seconds":86400,"instructions":"test","deadline_template":"test"}},
		"supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"high"},{"effort":"xhigh"},{"effort":"max"}`
	const limited = model + `]}]}`
	const extended = model + `,{"effort":"ultra"},{"effort":"persistent","description":"Source description"}]}]}`
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "0.180.0", r.URL.Query().Get("client_version"))
		assert.Equal(t, "0.180.0", r.Header.Get("Version"))
		assert.Equal(t, "codex_cli_rs/0.180.0", r.UserAgent())
		assert.Equal(t, "Bearer upstream", r.Header.Get("Authorization"))
		for _, name := range []string{"Chatgpt-Account-Id", "Cookie", "Session-Id", "X-Codex-Turn-Metadata", "X-Title"} {
			assert.Empty(t, r.Header.Values(name), name)
		}
		// This test source varies its catalog by client. It does not assume a real feature flag.
		if r.Header.Get("Originator") == "test-client" && r.Header.Get("X-Codex-Beta-Features") == "test-a,test-b" {
			_, _ = w.Write([]byte(extended))
			return
		}
		assert.Equal(t, "axonhub", r.Header.Get("Originator"))
		assert.Equal(t, "remote_compaction_v2", r.Header.Get("X-Codex-Beta-Features"))
		_, _ = w.Write([]byte(limited))
	}))
	defer upstream.Close()
	h.db.Channel.UpdateOneID(h.source.ID).SetBaseURL(upstream.URL).SetSupportedModels([]string{"gpt-6.3-astra"}).SaveX(h.ctx)
	built, err := h.channels.GetChannel(h.ctx, h.source.ID)
	require.NoError(t, err)
	h.channels.SetEnabledChannelsForTest([]*biz.Channel{built})
	require.NoError(t, h.system.SetModelSettings(h.ctx, biz.SystemModelSettings{QueryAllChannelModels: true}))
	require.NoError(t, h.system.SetCodexCompatibilitySettings(h.ctx, biz.CodexCompatibilitySettings{Enabled: true, ChannelID: &h.source.ID}))

	for _, path := range []string{"/codex/models?client_version=0.180.0", "/v1/models?client_version=0.180.0"} {
		result := h.request(http.MethodGet, path, h.key.Key)
		require.Equal(t, http.StatusOK, result.Code, result.Body.String())
		require.JSONEq(t, limited, result.Body.String(), path)

		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+h.key.Key)
		req.Header.Set("Originator", "test-client")
		req.Header.Add("X-Codex-Beta-Features", "test-a")
		req.Header.Add("X-Codex-Beta-Features", "test-b")
		for _, name := range []string{"User-Agent", "Version", "Chatgpt-Account-Id", "Cookie", "Session-Id", "X-Codex-Turn-Metadata", "X-Title"} {
			req.Header.Set(name, "private")
		}
		result = httptest.NewRecorder()
		h.router.ServeHTTP(result, req)
		require.Equal(t, http.StatusOK, result.Code, result.Body.String())
		require.JSONEq(t, extended, result.Body.String(), path)
	}
}

func TestCodexRoutes_ModelCardLevels(t *testing.T) {
	h := newCodexRouteHarness(t)
	const id = "gpt-6.3-astra"
	const original = `{"slug":"gpt-6.3-astra","default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"medium","description":"From source"},{"effort":"max"}`
	const source = `{"models":[` + original + `]}]}`
	const completed = `{"models":[` + original + `,{"effort":"ultra","description":"Maximum reasoning with automatic task delegation"},{"effort":"persistent","description":"Keep working on long-running tasks"}]}]}`
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(source))
	}))
	defer upstream.Close()
	h.db.Channel.UpdateOneID(h.source.ID).SetBaseURL(upstream.URL).SaveX(h.ctx)
	inference := h.db.Channel.Create().SetName("inference").SetType(channel.TypeOpenai).SetStatus(channel.StatusEnabled).
		SetBaseURL("https://example.invalid").SetDefaultTestModel(id).SetSupportedModels([]string{id, "other"}).
		SetCredentials(objects.ChannelCredentials{APIKey: "infer-key"}).SaveX(h.ctx)
	built, err := h.channels.GetChannel(h.ctx, inference.ID)
	require.NoError(t, err)
	h.channels.SetEnabledChannelsForTest([]*biz.Channel{built})
	require.NoError(t, h.system.SetCodexCompatibilitySettings(h.ctx, biz.CodexCompatibilitySettings{Enabled: true, ChannelID: &h.source.ID}))
	require.NoError(t, h.system.SetModelSettings(h.ctx, biz.SystemModelSettings{QueryAllChannelModels: true}))
	const legacy = "/v1/models?client_version=0.180.0"
	const native = "/codex/models?client_version=0.180.0"
	check := func(key, want string, paths ...string) {
		t.Helper()
		for _, path := range paths {
			result := h.request(http.MethodGet, path, key)
			require.Equal(t, http.StatusOK, result.Code, result.Body.String())
			require.JSONEq(t, want, result.Body.String(), path)
		}
	}
	card := &objects.ModelCard{Reasoning: objects.ModelCardReasoning{Supported: true}, ReasoningEfforts: []string{"max", "persistent", "ultra"}}
	m := h.db.Model.Create().SetDeveloper("openai").SetName(id).SetModelID(id).SetType(model.TypeChat).
		SetGroup("test").SetIcon("openai").SetModelCard(card).SetSettings(&objects.ModelSettings{}).SetStatus(model.StatusDisabled).SaveX(h.ctx)
	check(h.key.Key, source, native, legacy)
	// A channel can expose this ID even before the card has its own association.
	h.db.Model.UpdateOneID(m.ID).SetStatus(model.StatusEnabled).SaveX(h.ctx)
	check(h.key.Key, completed, native, legacy)
	require.NoError(t, h.system.SetModelSettings(h.ctx, biz.SystemModelSettings{QueryAllChannelModels: false}))
	check(h.key.Key, `{"models":[]}`, native, legacy)
	h.db.Model.UpdateOneID(m.ID).SetSettings(&objects.ModelSettings{Associations: []*objects.ModelAssociation{{
		Type: "channel_model", ChannelModel: &objects.ChannelModelAssociation{ChannelID: inference.ID, ModelID: id},
	}}}).SaveX(h.ctx)
	check(h.key.Key, completed, native, legacy)
	restricted := h.db.APIKey.Create().SetName("restricted").SetKey("ah-restricted").SetType(apikey.TypeUser).
		SetUserID(h.key.UserID).SetProjectID(h.key.ProjectID).
		SetProfiles(&objects.APIKeyProfiles{ActiveProfile: "only", Profiles: []objects.APIKeyProfile{{Name: "only", ModelIDs: []string{"other"}}}}).SaveX(h.ctx)
	check(restricted.Key, `{"models":[]}`, native, legacy)
	require.NoError(t, h.system.SetCodexCompatibilitySettings(h.ctx, biz.CodexCompatibilitySettings{Enabled: false, ChannelID: &h.source.ID}))
	require.Equal(t, http.StatusNotFound, h.request(http.MethodGet, native, h.key.Key).Code)
	check(h.key.Key, completed, legacy)
	plain := h.request(http.MethodGet, "/v1/models?include=all", h.key.Key)
	require.Equal(t, http.StatusOK, plain.Code)
	require.Contains(t, plain.Body.String(), id)
	require.NotContains(t, plain.Body.String(), "supported_reasoning_levels")
	require.NotContains(t, plain.Body.String(), "persistent")
	h.db.Model.UpdateOneID(m.ID).SetModelCard(&objects.ModelCard{}).SaveX(h.ctx)
	check(h.key.Key, source, legacy)
}

func TestCodexRoutes_LegacyCatalogRequiresSource(t *testing.T) {
	h := newCodexRouteHarness(t)
	result := h.request(http.MethodGet, "/v1/models?client_version=0.169.1", h.key.Key)
	require.Equal(t, http.StatusServiceUnavailable, result.Code)
	for _, path := range []string{"/v1/models", "/v1/models?include=all"} {
		result := h.request(http.MethodGet, path, h.key.Key)
		require.Equal(t, http.StatusOK, result.Code, result.Body.String())
		require.JSONEq(t, `{"object":"list","data":[]}`, result.Body.String())
	}
}

func TestCodexRoutes_SettingReadFailure(t *testing.T) {
	h := newCodexRouteHarness(t)
	h.db.System.Create().SetKey(biz.SystemKeyCodexCompatibility).SetValue("bad JSON").SaveX(h.ctx)
	require.Equal(t, 500, h.request("GET", "/codex/models", "").Code)
}
