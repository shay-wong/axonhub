// 职责: 验证 Vertex 混合凭据进入统一权重、禁用和请求内重试身份集合。
// 关联文件:
//
//	internal/server/biz/channel.go
//	internal/server/biz/channel_apikey_provider.go
//	internal/server/biz/channel_apikey_strategies.go
package biz

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/looplj/axonhub/internal/contexts"
	"github.com/looplj/axonhub/internal/ent"
	"github.com/looplj/axonhub/internal/ent/channel"
	"github.com/looplj/axonhub/internal/objects"
)

func TestVertexMixedForkSelectionPreservesIdentity(t *testing.T) {
	account := syntheticVertexAccount(t, "fork")
	ref := account.CredentialRef()
	entity := &ent.Channel{ID: 41, Type: channel.TypeGeminiVertex, Credentials: objects.ChannelCredentials{
		APIKeyConfigs:         []objects.ChannelAPIKeyConfig{{Key: "key-a", Name: "primary", Weight: 250}},
		VertexServiceAccounts: []objects.GCPCredential{account},
	}}
	ch := buildChannel(entity, nil)
	require.Equal(t, []objects.ChannelAPIKeyConfig{{Key: "key-a", Name: "primary", Weight: 250}, {Key: ref, Weight: 100}}, ch.GetEnabledAPIKeyConfigs())
	require.Equal(t, entity.Credentials.GetAllCredentialRefs(), ch.GetEnabledAPIKeys())
	cached := &Channel{Channel: entity, cachedAPIKeyConfigs: entity.Credentials.GetAllAPIKeyConfigs()}
	require.Equal(t, ch.GetEnabledAPIKeyConfigs(), cached.GetEnabledAPIKeyConfigs(), "cached API-key metadata must not hide service accounts")
	for _, strategy := range []string{objects.APIKeyStrategySticky, objects.APIKeyStrategyRandom, objects.APIKeyStrategyRoundRobin, objects.APIKeyStrategyRoundRobinSuccess, objects.APIKeyStrategyPriority, objects.APIKeyStrategyFixed, APIKeySelectionStrategyWeightedSticky, APIKeySelectionStrategyFailover} {
		t.Run(strategy, func(t *testing.T) {
			snapshot := withStrategy(buildChannel(entity, nil), strategy)
			svc := &ChannelService{}
			snapshot.apiKeyState = svc.apiKeySelectionStateFor(snapshot)
			svc.publishAPIKeySelectionSnapshot(snapshot)
			provider, err := getAPIKeyProvider(snapshot)
			require.NoError(t, err)
			ctx := contexts.EnsureContainer(t.Context())
			contexts.ExcludeChannelAPIKey(ctx, entity.ID, "key-a")
			require.Equal(t, ref, provider.Get(ctx), "a failed API key must fall through to the service account")
			contexts.ExcludeChannelAPIKey(ctx, entity.ID, ref)
			require.Empty(t, provider.Get(ctx), "exhausted requests must not panic or reuse a failed credential")
		})
	}

	now := time.Now()
	expired := now.Add(-time.Second)
	entity.DisabledAPIKeys = []objects.DisabledAPIKey{{Key: "key-a"}, {Key: ref, DisabledUntil: &expired}}
	ch = buildChannel(entity, nil)
	require.Equal(t, []string{ref}, ch.GetEnabledAPIKeysAt(now))
	future := now.Add(time.Hour)
	entity.DisabledAPIKeys[1].DisabledUntil = &future
	ch = buildChannel(entity, nil)
	require.Empty(t, ch.GetEnabledAPIKeysAt(now))
	require.False(t, ch.HasEnabledAPIKeysAt(now))
}
