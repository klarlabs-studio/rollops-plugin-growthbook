package growthbook

import (
	"net/url"
	"os"
	"testing"

	"go.klarlabs.de/rollops/pkg/flagconformance"
	"go.klarlabs.de/rollops/pkg/plugin"
)

func TestLiveConformance(t *testing.T) {
	if os.Getenv("GROWTHBOOK_RUN_LOCAL_CONFORMANCE") != "1" {
		t.Skip("requires a disposable local patched GrowthBook server with prepared drafts")
	}
	ref := plugin.FlagRef{
		Flag:        os.Getenv("GROWTHBOOK_TEST_FLAG"),
		Environment: os.Getenv("GROWTHBOOK_TEST_ENVIRONMENT"),
	}
	provider := FromEnv()
	endpoint, err := url.Parse(provider.BaseURL)
	if err != nil || endpoint.Hostname() != "127.0.0.1" || provider.Token == "" {
		t.Fatal("live conformance requires a disposable loopback GrowthBook server and test API key")
	}
	flagconformance.RunReviewed(t, func(*testing.T) flagconformance.ReviewedFactory {
		return func(*testing.T) plugin.ReviewedFlagProvider { return FromEnv() }
	}, ref)
}
