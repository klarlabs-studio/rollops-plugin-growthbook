// Package growthbook serves reviewed Rollops feature flags using the GrowthBook API.
package growthbook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.klarlabs.de/rollops/pkg/plugin"
)

const requestTimeout = 15 * time.Second

// Provider connects to a GrowthBook server with reviewed publication enabled.
type Provider struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

var _ plugin.ReviewedFlagProvider = Provider{}

func (p Provider) InspectFlag(ctx context.Context, ref plugin.FlagRef) (plugin.FlagSnapshot, error) {
	snapshot, _, err := p.request(ctx, http.MethodGet, ref, nil)
	return snapshot, err
}

func (p Provider) ApplyReviewedFlag(ctx context.Context, update plugin.FlagUpdate) (plugin.FlagUpdateResult, error) {
	expected, ok := strings.CutPrefix(update.ExpectedRevision, "sha256:")
	if !ok {
		return plugin.FlagUpdateResult{}, errors.New("growthbook: invalid reviewed revision")
	}
	body, err := json.Marshal(publication{
		ExpectedRevision: expected,
		RequestKey:       update.Key,
		Enabled:          !update.Desired.Disabled,
		Percentage:       update.Desired.Percentage,
	})
	if err != nil {
		return plugin.FlagUpdateResult{}, err
	}
	snapshot, status, err := p.request(ctx, http.MethodPost, update.Ref, body)
	if status == http.StatusConflict {
		return plugin.FlagUpdateResult{Conflict: true}, nil
	}
	if err != nil {
		return plugin.FlagUpdateResult{}, err
	}
	result := plugin.FlagUpdateResult{Snapshot: &snapshot}
	if err := result.Validate(update.Desired); err != nil {
		return plugin.FlagUpdateResult{}, err
	}
	if snapshot.Revision == update.ExpectedRevision {
		return plugin.FlagUpdateResult{}, errors.New("growthbook: publication did not advance the revision")
	}
	return result, nil
}

type publication struct {
	ExpectedRevision string `json:"expectedRevision"`
	RequestKey       string `json:"requestKey"`
	Enabled          bool   `json:"enabled"`
	Percentage       int    `json:"percentage"`
}

type observation struct {
	Revision   string `json:"revision"`
	Enabled    *bool  `json:"enabled"`
	Percentage *int   `json:"percentage"`
}

func (p Provider) request(ctx context.Context, method string, ref plugin.FlagRef, body []byte) (plugin.FlagSnapshot, int, error) {
	base, err := p.baseURL()
	if err != nil {
		return plugin.FlagSnapshot{}, 0, err
	}
	if !pathSegment(ref.Flag) || !pathSegment(ref.Environment) {
		return plugin.FlagSnapshot{}, 0, errors.New("growthbook: invalid flag or environment identifier")
	}
	if p.Token == "" {
		return plugin.FlagSnapshot{}, 0, errors.New("growthbook: GROWTHBOOK_TOKEN is required")
	}
	endpoint := base.JoinPath("api", "v2", "features", url.PathEscape(ref.Flag), "reviewed-publication", url.PathEscape(ref.Environment))
	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return plugin.FlagSnapshot{}, 0, errors.New("growthbook: could not build request")
	}
	req.Header.Set("Authorization", "Bearer "+p.Token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := http.Client{Timeout: requestTimeout}
	if p.HTTP != nil {
		client = *p.HTTP
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return plugin.FlagSnapshot{}, 0, ctx.Err()
		}
		return plugin.FlagSnapshot{}, 0, errors.New("growthbook: reviewed publication request failed")
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return plugin.FlagSnapshot{}, resp.StatusCode, fmt.Errorf("growthbook: reviewed publication returned HTTP %d", resp.StatusCode)
	}
	var observed observation
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&observed); err != nil ||
		observed.Enabled == nil || observed.Percentage == nil {
		return plugin.FlagSnapshot{}, resp.StatusCode, errors.New("growthbook: invalid reviewed publication response")
	}
	snapshot := plugin.FlagSnapshot{
		Revision: "sha256:" + observed.Revision,
		Value:    plugin.FlagValue{Percentage: *observed.Percentage, Disabled: !*observed.Enabled},
	}
	return snapshot, resp.StatusCode, snapshot.Validate()
}

func pathSegment(value string) bool {
	return value != "" && strings.TrimSpace(value) == value &&
		value != "." && value != ".." && !strings.ContainsAny(value, "/\\")
}

func (p Provider) baseURL() (*url.URL, error) {
	u, err := url.Parse(p.BaseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("growthbook: GROWTHBOOK_API_URL must be a server URL without credentials, query, or fragment")
	}
	if u.Scheme == "https" {
		return u, nil
	}
	if ip := net.ParseIP(u.Hostname()); u.Scheme == "http" && ip != nil && ip.IsLoopback() {
		return u, nil
	}
	return nil, errors.New("growthbook: GROWTHBOOK_API_URL requires HTTPS or a loopback HTTP address")
}

// NetworkHost returns the configured destination for the plugin safety manifest.
func (p Provider) NetworkHost() (string, error) {
	u, err := p.baseURL()
	if err != nil {
		return "", err
	}
	port := u.Port()
	if port == "" {
		port = "443"
		if u.Scheme == "http" {
			port = "80"
		}
	}
	return net.JoinHostPort(u.Hostname(), port), nil
}
