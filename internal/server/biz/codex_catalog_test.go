package biz

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/looplj/axonhub/internal/authz"
	"github.com/looplj/axonhub/internal/ent"
	"github.com/looplj/axonhub/internal/ent/channel"
	"github.com/looplj/axonhub/internal/ent/enttest"
	"github.com/looplj/axonhub/internal/log"
	"github.com/looplj/axonhub/internal/objects"
)

func TestCodexCatalog_RawMetadata(t *testing.T) {
	catalog, err := ParseCodexCatalog([]byte(`{"extension":{"v":2},"models":[{"slug":"A","visibility":"hide","nested":{"x":1}},{"slug":"a"},{"slug":"B"}]}`))
	require.NoError(t, err)
	raw, err := catalog.Intersect([]string{"A", "B", "local-only"})
	require.NoError(t, err)
	require.JSONEq(t, `{"extension":{"v":2},"models":[{"slug":"A","visibility":"hide","nested":{"x":1}},{"slug":"B"}]}`, string(raw))
}

func TestCodexCatalog_EmptyArray(t *testing.T) {
	catalog, err := ParseCodexCatalog([]byte(`{"models":[]}`))
	require.NoError(t, err)
	raw, err := catalog.Intersect(nil)
	require.NoError(t, err)
	require.JSONEq(t, `{"models":[]}`, string(raw))
}

func TestCodexCatalog_PersistentPicker(t *testing.T) {
	const source = `{"models":[{"slug":"gpt-6.3-astra","visibility":"list","future":9007199254740993,
		"model_messages":{"persistent_instructions":"continue","persistent_turn_budget":{"budget_seconds":86400}},
		"supported_reasoning_levels":[{"effort":"max","description":"Keep this","future":true}]}]}`
	for _, tc := range []struct{ name, from, to string }{
		{"different model", "gpt-6.3-astra", "gpt-6.2-astra"},
		{"alias", "gpt-6.3-astra", "provider/gpt-6.3-astra"},
		{"no instructions", `"continue"`, `"  "`},
		{"no budget", `{"budget_seconds":86400}`, "null"},
		{"zero budget", "86400", "0"},
		{"different turn budget", "86400", "3600"},
		{"invalid budget", "86400", `"24h"`},
		{"restricted levels", `"max"`, `"low"`},
		{"unknown level format", `"effort"`, `"type"`},
		{"already listed", `"effort":"max"`, `"effort":"persistent"},{"effort":"max"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Replace(source, tc.from, tc.to, 1)
			catalog, err := ParseCodexCatalog([]byte(body))
			require.NoError(t, err)
			got, err := catalog.Intersect(catalog.slugs)
			require.NoError(t, err)
			require.JSONEq(t, body, string(got))
		})
	}

	catalog, err := ParseCodexCatalog([]byte(source))
	require.NoError(t, err)
	original := string(catalog.models[0])
	for range 2 {
		got, err := catalog.Intersect([]string{"gpt-6.3-astra"})
		require.NoError(t, err)
		require.Contains(t, string(got), `"future":9007199254740993`)
		require.Contains(t, string(got), `"description":"Keep this","future":true`)
		require.Equal(t, 1, strings.Count(string(got), `"effort":"persistent"`))
		require.Equal(t, original, string(catalog.models[0]))
	}
	hidden, err := catalog.Intersect([]string{"gpt-6.2-astra"})
	require.NoError(t, err)
	require.JSONEq(t, `{"models":[]}`, string(hidden))
}

func TestCodexCatalog_ErrorMapping(t *testing.T) {
	for _, body := range []string{`not-json`, `{"data":[]}`, `{"models":null}`, `{"models":[{}]}`, `{"models":[{"slug":1}]}`} {
		_, err := ParseCodexCatalog([]byte(body))
		require.Error(t, err)
	}
	for _, status := range []int{401, 404} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write([]byte("private-secret"))
			}))
			defer upstream.Close()
			db := enttest.NewEntClient(t, "sqlite3", "file:ent?mode=memory&_fk=0")
			defer db.Close()
			ctx := authz.WithTestBypass(ent.NewContext(t.Context(), db))
			source := db.Channel.Create().SetName("catalog").SetType(channel.TypeCodex).SetDefaultTestModel("test").SetSupportedModels([]string{"test"}).SetBaseURL(upstream.URL).SetCredentials(objects.ChannelCredentials{APIKey: "source-key"}).SaveX(ctx)
			_, err := NewChannelServiceForTest(db).FetchCodexCatalog(ctx, source.ID, "")
			var catalogErr *CodexCatalogError
			require.ErrorAs(t, err, &catalogErr)
			require.Equal(t, status, catalogErr.UpstreamStatus)
			require.NotContains(t, err.Error(), "private-secret")
		})
	}
}

func TestCodexCatalog_ClientVersionPrecedence(t *testing.T) {
	requests := make(chan *http.Request, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/models", r.URL.Path)
		require.Equal(t, "Bearer source-key", r.Header.Get("Authorization"))
		requests <- r
		_, _ = w.Write([]byte(`{"models":[]}`))
	}))
	defer upstream.Close()
	db := enttest.NewEntClient(t, "sqlite3", "file:ent?mode=memory&_fk=0")
	defer db.Close()
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), db))
	const channelUA = "codex_cli_rs/0.171.0-alpha.12 (test)"
	ops := []objects.OverrideOperation{
		{Op: objects.OverrideOpSet, Path: "VERSION", Value: "0.170.0"},
		{Op: objects.OverrideOpSet, Path: "User-Agent", Value: channelUA},
	}
	source := db.Channel.Create().SetName("catalog").SetType(channel.TypeCodex).SetStatus(channel.StatusDisabled).
		SetDefaultTestModel("test").SetSupportedModels([]string{"test"}).
		SetBaseURL(upstream.URL + "///?client_version=ignored&client_version=ignored").
		SetSettings(&objects.ChannelSettings{HeaderOverrideOperations: ops}).
		SetCredentials(objects.ChannelCredentials{APIKey: "source-key"}).SaveX(ctx)
	svc := NewChannelServiceForTest(db)
	t.Cleanup(svc.Stop)
	for _, test := range []struct{ input, want string }{
		{"0.160.0", "0.160.0"},
		{"", "0.170.0"},
		{"v +/&? injected=1", "0.170.0"},
	} {
		got, err := svc.FetchCodexCatalog(ctx, source.ID, test.input)
		require.NoError(t, err)
		require.Zero(t, got.Count())
		req := <-requests
		require.Equal(t, []string{test.want}, req.URL.Query()["client_version"])
		require.Equal(t, test.want, req.Header.Get("Version"))
		require.Equal(t, channelUA, req.Header.Get("User-Agent"))
	}
	ops = append(ops,
		objects.OverrideOperation{Op: objects.OverrideOpDelete, Path: "version"},
		objects.OverrideOperation{Op: objects.OverrideOpSet, Path: "originator", Value: "source-client"},
		objects.OverrideOperation{Op: objects.OverrideOpDelete, Path: "x-codex-beta-features"},
		objects.OverrideOperation{Op: objects.OverrideOpCopy, From: "Authorization", To: "Originator"},
		objects.OverrideOperation{Op: objects.OverrideOpSet, Path: "Authorization", Value: "untrusted"},
		objects.OverrideOperation{Op: objects.OverrideOpSet, Path: "Chatgpt-Account-Id", Value: "untrusted"},
	)
	db.Channel.UpdateOneID(source.ID).SetSettings(&objects.ChannelSettings{HeaderOverrideOperations: ops}).SaveX(ctx)
	_, err := svc.FetchCodexCatalogForClient(ctx, source.ID, CodexCatalogClient{Originator: "caller", BetaFeatures: "caller-features"})
	require.NoError(t, err)
	req := <-requests
	require.Equal(t, []string{"0.171.0"}, req.URL.Query()["client_version"])
	require.Empty(t, req.Header.Values("Version"))
	require.Equal(t, channelUA, req.Header.Get("User-Agent"))
	require.Equal(t, []string{"source-client"}, req.Header.Values("Originator"))
	require.Empty(t, req.Header.Values("X-Codex-Beta-Features"))
	require.Empty(t, req.Header.Values("Chatgpt-Account-Id"))
	require.Equal(t, channel.StatusDisabled, db.Channel.GetX(ctx, source.ID).Status)

	for _, op := range []string{objects.OverrideOpCopy, objects.OverrideOpRename} {
		db.Channel.UpdateOneID(source.ID).SetSettings(&objects.ChannelSettings{HeaderOverrideOperations: []objects.OverrideOperation{
			{Op: objects.OverrideOpSet, Path: "X-Client-UA", Value: channelUA},
			{Op: op, From: "X-Client-UA", To: "User-Agent"},
		}}).SaveX(ctx)
		_, err := svc.FetchCodexCatalog(ctx, source.ID, "0.180.0")
		require.NoError(t, err)
		req := <-requests
		require.Equal(t, channelUA, req.UserAgent(), op)
		require.Empty(t, req.Header.Values("X-Client-UA"))
	}
}

func TestCodexCatalog_ConcurrentNegotiation(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originator, features := r.Header.Get("Originator"), r.Header.Get("X-Codex-Beta-Features")
		if originator == "first" && features == "a" {
			close(started)
			<-release
		}
		_, _ = fmt.Fprintf(w, `{"models":[{"slug":"%s-%s"}]}`, originator, features)
	}))
	defer upstream.Close()
	db := enttest.NewEntClient(t, "sqlite3", "file:ent?mode=memory&_fk=0")
	defer db.Close()
	ctx, cancel := context.WithTimeout(authz.WithTestBypass(ent.NewContext(t.Context(), db)), 5*time.Second)
	defer cancel()
	source := db.Channel.Create().SetName("catalog").SetType(channel.TypeCodex).SetBaseURL(upstream.URL).
		SetDefaultTestModel("test").SetSupportedModels([]string{"test"}).SetCredentials(objects.ChannelCredentials{APIKey: "source-key"}).SaveX(ctx)
	svc := NewChannelServiceForTest(db)
	defer svc.Stop()
	firstDone := make(chan error, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				log.Error(ctx, "Catalog worker panicked", log.Any("panic", p))
				firstDone <- fmt.Errorf("catalog panic: %v", p)
			}
		}()
		_, err := svc.FetchCodexCatalogForClient(ctx, source.ID, CodexCatalogClient{Version: "0.180.0", Originator: "first", BetaFeatures: "a"})
		firstDone <- err
	}()
	defer func() {
		close(release)
		require.NoError(t, <-firstDone)
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("first catalog request did not reach the source")
	}
	for _, client := range []CodexCatalogClient{
		{Version: "0.180.0", Originator: "second", BetaFeatures: "a"},
		{Version: "0.180.0", Originator: "first", BetaFeatures: "b"},
	} {
		got, err := svc.FetchCodexCatalogForClient(ctx, source.ID, client)
		require.NoError(t, err)
		require.Equal(t, []string{client.Originator + "-" + client.BetaFeatures}, got.slugs)
	}
}

func TestCodexCatalog_RedirectCredentials(t *testing.T) {
	var leaked bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked = r.Header.Get("Authorization") != ""
		_, _ = w.Write([]byte(`{"models":[]}`))
	}))
	defer target.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, http.StatusFound) }))
	defer origin.Close()
	db := enttest.NewEntClient(t, "sqlite3", "file:ent?mode=memory&_fk=0")
	defer db.Close()
	ctx := authz.WithTestBypass(ent.NewContext(t.Context(), db))
	source := db.Channel.Create().SetName("catalog").SetType(channel.TypeCodex).SetDefaultTestModel("test").SetSupportedModels([]string{"test"}).SetBaseURL(origin.URL).SetCredentials(objects.ChannelCredentials{APIKey: "source-key"}).SaveX(ctx)
	_, err := NewChannelServiceForTest(db).FetchCodexCatalog(ctx, source.ID, "")
	require.Error(t, err)
	require.False(t, leaked)
}
