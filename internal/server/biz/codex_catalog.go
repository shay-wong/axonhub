package biz

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/tidwall/sjson"

	"github.com/looplj/axonhub/internal/authz"
	"github.com/looplj/axonhub/internal/ent"
	"github.com/looplj/axonhub/internal/ent/channel"
	"github.com/looplj/axonhub/llm"
	"github.com/looplj/axonhub/llm/httpclient"
	"github.com/looplj/axonhub/llm/oauth"
	"github.com/looplj/axonhub/llm/transformer/openai/codex"
)

type CodexCatalogError struct {
	Status         int
	UpstreamStatus int
	Message        string
}

func (e *CodexCatalogError) Error() string { return e.Message }

type CodexCatalog struct {
	fields map[string]json.RawMessage
	models []json.RawMessage
	slugs  []string
}

func ParseCodexCatalog(body []byte) (*CodexCatalog, error) {
	invalid := &CodexCatalogError{Status: 502, Message: "invalid Codex model catalog"}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil || fields == nil {
		return nil, invalid
	}
	var models []json.RawMessage
	if err := json.Unmarshal(fields["models"], &models); err != nil || models == nil {
		return nil, invalid
	}
	slugs := make([]string, len(models))
	for i, raw := range models {
		var model struct {
			Slug string `json:"slug"`
		}
		if err := json.Unmarshal(raw, &model); err != nil || model.Slug == "" {
			return nil, invalid
		}
		slugs[i] = model.Slug
	}
	return &CodexCatalog{fields: fields, models: models, slugs: slugs}, nil
}

func (c *CodexCatalog) Count() int { return len(c.models) }

func (c *CodexCatalog) Intersect(ids []string) ([]byte, error) {
	visible := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		visible[id] = struct{}{}
	}
	models := make([]json.RawMessage, 0, len(c.models))
	for i, slug := range c.slugs {
		if _, ok := visible[slug]; ok {
			model, err := codexPickerModel(slug, c.models[i])
			if err != nil {
				return nil, fmt.Errorf("prepare Codex picker model: %w", err)
			}
			models = append(models, model)
		}
	}
	fields := make(map[string]json.RawMessage, len(c.fields))
	maps.Copy(fields, c.fields)
	raw, err := json.Marshal(models)
	if err != nil {
		return nil, fmt.Errorf("encode catalog intersection: %w", err)
	}
	fields["models"] = raw
	return json.Marshal(fields)
}

// Some Astra catalogs include the 24-hour Persistent configuration but omit
// the picker entry. Leave other budgets and fixed reasoning efforts untouched.
func codexPickerModel(slug string, raw json.RawMessage) (json.RawMessage, error) {
	if slug != "gpt-6.3-astra" {
		return raw, nil
	}
	var model struct {
		Messages struct {
			Instructions string `json:"persistent_instructions"`
			Budget       struct {
				Seconds int64 `json:"budget_seconds"`
			} `json:"persistent_turn_budget"`
		} `json:"model_messages"`
		Levels []struct {
			Effort string `json:"effort"`
		} `json:"supported_reasoning_levels"`
	}
	if err := json.Unmarshal(raw, &model); err != nil ||
		strings.TrimSpace(model.Messages.Instructions) == "" || model.Messages.Budget.Seconds != 24*60*60 {
		return raw, nil
	}
	hasMax := false
	for _, level := range model.Levels {
		switch level.Effort {
		case "", "persistent":
			return raw, nil
		case "max":
			hasMax = true
		}
	}
	if !hasMax {
		return raw, nil
	}

	// Patch only the visible response. The raw catalog may be shared by callers.
	return sjson.SetBytes(raw, fmt.Sprintf("supported_reasoning_levels.%d", len(model.Levels)), map[string]string{
		"effort":      "persistent",
		"description": "Work toward a goal across multiple attempts until the deadline",
	})
}

// CodexCatalogClient contains only the caller signals used for catalog negotiation.
// Credentials, account identity and User-Agent belong to the source channel.
type CodexCatalogClient struct {
	Version      string
	Originator   string
	BetaFeatures string
}

func (svc *ChannelService) FetchCodexCatalog(ctx context.Context, channelID int, version string) (*CodexCatalog, error) {
	return svc.FetchCodexCatalogForClient(ctx, channelID, CodexCatalogClient{Version: version})
}

func (svc *ChannelService) FetchCodexCatalogForClient(ctx context.Context, channelID int, client CodexCatalogClient) (*CodexCatalog, error) {
	client.Version = normalizeCodexClientVersion(client.Version)
	flightVersion := client.Version
	if flightVersion == "" {
		flightVersion = "default:" + svc.resolveCodexClientVersion(nil).Version
	}
	// Concurrent clients can receive different catalogs at the same version.
	key := fmt.Sprintf("%d:%s:%q:%q", channelID, flightVersion, client.Originator, client.BetaFeatures)
	result := svc.codexCatalogSF.DoChan(key, func() (any, error) {
		fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		fetchCtx = ent.NewContext(fetchCtx, svc.db)
		return svc.fetchCodexCatalog(fetchCtx, channelID, client)
	})
	select {
	case <-ctx.Done():
		return nil, &CodexCatalogError{Status: http.StatusBadGateway, Message: "Codex catalog request was cancelled"}
	case response := <-result:
		if response.Err != nil {
			return nil, response.Err
		}
		catalog, ok := response.Val.(*CodexCatalog)
		if !ok {
			return nil, &CodexCatalogError{Status: http.StatusBadGateway, Message: "Codex catalog response is invalid"}
		}
		return catalog, nil
	}
}

func (svc *ChannelService) fetchCodexCatalog(ctx context.Context, channelID int, client CodexCatalogClient) (*CodexCatalog, error) {
	entity, err := svc.db.Channel.Get(ctx, channelID)
	if err != nil || entity.Type != channel.TypeCodex {
		return nil, &CodexCatalogError{Status: 503, Message: "Codex catalog source is unavailable"}
	}
	source := svc.GetEnabledChannel(channelID)
	var outbound *codex.OutboundTransformer
	var httpClient *httpclient.HttpClient
	if source != nil {
		var ok bool
		outbound, ok = source.Outbound.(*codex.OutboundTransformer)
		if !ok {
			return nil, &CodexCatalogError{Status: 502, Message: "Codex catalog provider is unavailable"}
		}
		httpClient = source.HTTPClient
	} else {
		outbound, httpClient, err = svc.codexCatalogOutbound(ctx, entity)
		if err != nil {
			return nil, &CodexCatalogError{Status: 502, Message: "Codex catalog credentials are unavailable"}
		}
	}
	baseURL := entity.BaseURL
	switch {
	case strings.HasPrefix(baseURL, "wss://"):
		baseURL = "https://" + strings.TrimPrefix(baseURL, "wss://")
	case strings.HasPrefix(baseURL, "ws://"):
		baseURL = "http://" + strings.TrimPrefix(baseURL, "ws://")
	}
	ops := channelHeaderOverrideOperations(entity)
	version := client.Version
	if version == "" {
		version = svc.resolveCodexClientVersion(ops).Version
	}
	req, err := codex.ModelsRequest(ctx, outbound.TokenProvider(), baseURL, version)
	if err != nil {
		return nil, &CodexCatalogError{Status: 502, Message: "Codex catalog authentication failed"}
	}
	// Keep credentials out of channel copy/rename operations. Only these
	// negotiation headers may be written back to the authenticated request.
	identityHeaders := http.Header{
		"Version":                {version},
		"Originator":             {cmp.Or(client.Originator, req.Headers.Get("Originator"))},
		codex.BetaFeaturesHeader: {cmp.Or(client.BetaFeatures, req.Headers.Get(codex.BetaFeaturesHeader))},
	}
	ApplyModelFetchHeaderOverrides(identityHeaders, ops)
	if _, ok := identityHeaders["Version"]; !ok {
		req.Headers.Del("Version")
	}
	// Copy and rename append values, so supply the default UA only after overrides.
	req.Headers.Set("User-Agent", cmp.Or(identityHeaders.Get("User-Agent"), codex.UserAgentForVersion(version)))
	for _, name := range []string{"Originator", codex.BetaFeaturesHeader} {
		if values := identityHeaders.Values(name); len(values) > 0 {
			req.Headers[name] = values
		} else {
			req.Headers.Del(name)
		}
	}
	native := *httpClient.GetNativeClient()
	previous := native.CheckRedirect
	native.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) > 0 && (next.URL.Scheme != via[0].URL.Scheme || next.URL.Host != via[0].URL.Host) {
			return http.ErrUseLastResponse
		}
		if previous != nil {
			return previous(next, via)
		}
		if len(via) >= 10 {
			return http.ErrUseLastResponse
		}
		return nil
	}
	resp, err := httpclient.NewHttpClientWithClient(&native).Do(ctx, req)
	if err != nil {
		if upstreamErr, ok := errors.AsType[*httpclient.Error](err); ok {
			return nil, &CodexCatalogError{Status: 502, UpstreamStatus: upstreamErr.StatusCode, Message: fmt.Sprintf("Codex catalog upstream HTTP %d", upstreamErr.StatusCode)}
		}
		return nil, &CodexCatalogError{Status: 502, Message: "Codex catalog transport failed"}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &CodexCatalogError{Status: 502, UpstreamStatus: resp.StatusCode, Message: fmt.Sprintf("Codex catalog upstream HTTP %d", resp.StatusCode)}
	}
	return ParseCodexCatalog(resp.Body)
}

type codexCatalogOutboundEntry struct {
	signature string
	provider  *oauth.TokenProvider
}

const codexCatalogCredentialSaveTimeout = 5 * time.Second

func (svc *ChannelService) codexCatalogOutbound(ctx context.Context, entity *ent.Channel) (*codex.OutboundTransformer, *httpclient.HttpClient, error) {
	httpClient := svc.getHttpClient(entity.Settings)
	if !entity.Credentials.IsOAuth() {
		source, err := svc.buildChannelWithOutbounds(entity)
		if err != nil {
			return nil, nil, err
		}
		outbound, ok := source.Outbound.(*codex.OutboundTransformer)
		if !ok {
			return nil, nil, errors.New("codex catalog provider is unavailable")
		}
		return outbound, httpClient, nil
	}

	credentials, err := entity.Credentials.ResolveOAuthCredentials()
	if err != nil {
		return nil, nil, err
	}
	signature := credentials.AccessToken + "\x00" + credentials.RefreshToken + "\x00" + credentials.ClientID
	if cached, ok := svc.codexCatalogOutbounds.Load(entity.ID); ok {
		entry, ok := cached.(codexCatalogOutboundEntry)
		if ok && entry.signature == signature {
			entry.provider.SetHTTPClient(httpClient)
			outbound, err := svc.newCodexCatalogOutbound(entity, entry.provider)
			return outbound, httpClient, err
		}
	}

	result := svc.codexCatalogProviderSF.DoChan(fmt.Sprintf("%d:%s", entity.ID, signature), func() (any, error) {
		if cached, ok := svc.codexCatalogOutbounds.Load(entity.ID); ok {
			entry, ok := cached.(codexCatalogOutboundEntry)
			if ok && entry.signature == signature {
				entry.provider.SetHTTPClient(httpClient)
				return svc.newCodexCatalogOutbound(entity, entry.provider)
			}
		}
		outbound, err := svc.buildCodexOutboundWithRefresh(
			entity,
			nil,
			entity.BaseURL,
			primaryEndpointTransport(entity, llm.APIFormatOpenAIResponse.String()),
			"",
			httpClient,
			svc.onTokenRefreshedDetached(entity),
		)
		if err != nil {
			return nil, err
		}
		codexOutbound, ok := outbound.(*codex.OutboundTransformer)
		if !ok {
			return nil, errors.New("codex catalog provider is unavailable")
		}
		provider, ok := codexOutbound.TokenProvider().(*oauth.TokenProvider)
		if !ok {
			return nil, errors.New("codex catalog OAuth provider is unavailable")
		}
		svc.codexCatalogOutbounds.Store(entity.ID, codexCatalogOutboundEntry{signature: signature, provider: provider})
		return codexOutbound, nil
	})
	select {
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	case response := <-result:
		if response.Err != nil {
			return nil, nil, response.Err
		}
		outbound, ok := response.Val.(*codex.OutboundTransformer)
		if !ok {
			return nil, nil, errors.New("codex catalog provider is unavailable")
		}
		return outbound, httpClient, nil
	}
}

func (svc *ChannelService) newCodexCatalogOutbound(entity *ent.Channel, provider *oauth.TokenProvider) (*codex.OutboundTransformer, error) {
	outbound, err := codex.NewOutboundTransformer(codex.Params{
		TokenProvider: provider,
		BaseURL:       entity.BaseURL,
		Transport:     primaryEndpointTransport(entity, llm.APIFormatOpenAIResponse.String()),
	})
	return outbound, err
}

func (svc *ChannelService) onTokenRefreshedDetached(ch *ent.Channel) func(context.Context, *oauth.OAuthCredentials) error {
	snapshot := *ch
	var mu sync.Mutex
	return func(ctx context.Context, refreshed *oauth.OAuthCredentials) error {
		mu.Lock()
		defer mu.Unlock()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), codexCatalogCredentialSaveTimeout)
		defer cancel()
		_, err := authz.RunAsHost(ctx, svc.db, "codex-catalog-refresh", func(hostCtx context.Context) (struct{}, error) {
			return struct{}{}, svc.refreshOAuthTokenWithClient(hostCtx, svc.db, &snapshot, refreshed)
		})
		return err
	}
}
