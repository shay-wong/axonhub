// 职责: 验证 Claude Code 目录与多 Key 回退、同步模式及禁用凭据的兼容边界。
// 关联文件:
//   internal/server/biz/model_fetcher.go
//   internal/server/biz/model_fetcher_claudecode.go
//   internal/server/biz/channel_model_sync.go

package biz

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/looplj/axonhub/internal/authz"
	"github.com/looplj/axonhub/internal/ent/channel"
	"github.com/looplj/axonhub/internal/ent/enttest"
	"github.com/looplj/axonhub/internal/objects"
	"github.com/looplj/axonhub/llm/httpclient"
)

func TestClaudeCodeCatalogMultiKeyFallback(t *testing.T) {
	for _, succeeds := range []bool{true, false} {
		name := "all keys rejected"
		if succeeds {
			name = "next key succeeds"
		}
		t.Run(name, func(t *testing.T) {
			var keys []string
			client := httpclient.NewHttpClientWithClient(&http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				key := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
				keys = append(keys, key)
				if key == "sk-ant-oat-second" && succeeds {
					return claudeCatalogResponse(http.StatusOK, `{"data":[{"id":"available"}],"has_more":false}`), nil
				}
				return claudeCatalogResponse(http.StatusUnauthorized, `{}`), nil
			})})
			result, err := NewModelFetcher(client, nil).FetchModels(t.Context(), FetchModelsInput{
				ChannelType: "claudecode", BaseURL: claudeCodeAPI,
				APIKeys: []string{"sk-ant-oat-first", "sk-ant-oat-second", "sk-ant-oat-unused"},
			})
			require.NoError(t, err)
			require.Nil(t, result.Error)
			if succeeds {
				require.False(t, result.Fallback)
				require.Equal(t, []ModelIdentify{{ID: "available"}}, result.Models)
				require.Equal(t, []string{"sk-ant-oat-first", "sk-ant-oat-second"}, keys)
			} else {
				require.True(t, result.Fallback)
				require.Equal(t, catalogAuthorization, *result.FallbackReason)
				require.Equal(t, defaultClaudeCodeModels(), result.Models)
				require.Equal(t, []string{"sk-ant-oat-first", "sk-ant-oat-second", "sk-ant-oat-unused"}, keys)
			}
		})
	}
}

func TestClaudeCodeCatalogMultiKeySyncPreservesModels(t *testing.T) {
	for _, mode := range []modelFetchMode{syncModelsNow, syncModelsPeriodically} {
		t.Run(map[modelFetchMode]string{syncModelsNow: "manual", syncModelsPeriodically: "periodic"}[mode], func(t *testing.T) {
			ctx := authz.WithTestBypass(t.Context())
			db := enttest.NewEntClient(t, "sqlite3", "file:"+url.QueryEscape(t.Name())+"?mode=memory&_fk=0")
			defer db.Close()
			ch := db.Channel.Create().SetName("multi-key").SetType(channel.TypeClaudecode).SetBaseURL(claudeCodeAPI).
				SetCredentials(objects.ChannelCredentials{APIKeys: []string{"sk-ant-oat-first", "sk-ant-oat-second"}}).
				SetSupportedModels([]string{"old", "manual"}).SetManualModels([]string{"manual"}).SetDefaultTestModel("old").SaveX(ctx)
			calls := 0
			client := httpclient.NewHttpClientWithClient(&http.Client{Transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
				calls++
				return claudeCatalogResponse(http.StatusOK, `{"data":[{"id":"preview-only"}],"has_more":false}`), nil
			})})
			svc := &ChannelService{AbstractService: &AbstractService{db: db}, httpClient: client}
			result, err := svc.syncChannelModelsForChannel(ctx, ch, nil, mode)
			require.NoError(t, err)
			require.True(t, result.Fallback)
			require.Zero(t, calls)
			saved := db.Channel.GetX(ctx, ch.ID)
			require.Equal(t, ch.SupportedModels, saved.SupportedModels)
			require.Equal(t, ch.ManualModels, saved.ManualModels)
		})
	}
}

func TestClaudeCodeCatalogDisabledSavedCredential(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		name := "structured OAuth"
		if legacy {
			name = "legacy OAuth JSON"
		}
		t.Run(name, func(t *testing.T) {
			ctx := authz.WithTestBypass(t.Context())
			db := enttest.NewEntClient(t, "sqlite3", "file:"+url.QueryEscape(t.Name())+"?mode=memory&_fk=0")
			defer db.Close()
			credentials := objects.ChannelCredentials{OAuth: &objects.OAuthCredentials{
				AccessToken: "disabled-access", RefreshToken: "disabled-refresh", ExpiresAt: time.Now().UTC().Add(-time.Hour),
			}}
			if legacy {
				raw, err := credentials.OAuth.ToJSON()
				require.NoError(t, err)
				credentials = objects.ChannelCredentials{APIKey: raw}
			}
			ch := db.Channel.Create().SetName("disabled").SetType(channel.TypeClaudecode).SetBaseURL(claudeCodeAPI).
				SetCredentials(credentials).SetDisabledAPIKeys([]objects.DisabledAPIKey{{Key: objects.OAuthCredentialRef}}).
				SetSupportedModels([]string{"old"}).SetDefaultTestModel("old").SaveX(ctx)
			calls := 0
			client := httpclient.NewHttpClientWithClient(&http.Client{Transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
				calls++
				return claudeCatalogResponse(http.StatusBadGateway, `{}`), nil
			})})
			svc := &ChannelService{AbstractService: &AbstractService{db: db}, httpClient: client}
			result, err := NewModelFetcher(client, svc).FetchModels(ctx, FetchModelsInput{
				ChannelType: ch.Type.String(), BaseURL: ch.BaseURL, ChannelID: &ch.ID,
			})
			require.NoError(t, err)
			require.True(t, result.Fallback)
			require.Equal(t, catalogNoCredentials, *result.FallbackReason)
			require.Zero(t, calls, "disabled OAuth must not refresh credentials or fetch models")
			require.Equal(t, credentials, db.Channel.GetX(ctx, ch.ID).Credentials)
		})
	}
}
