// Command rollops-plugin-growthbook serves the reviewed GrowthBook v1 provider.
package main

import (
	"fmt"
	"os"

	growthbook "github.com/klarlabs-studio/rollops-plugin-growthbook"
	"go.klarlabs.de/rollops/pkg/plugin"
)

// version is overwritten at build time via -ldflags.
var version = "dev"

func main() {
	provider := growthbook.FromEnv()
	host, err := provider.NetworkHost()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	safety := plugin.Safety{
		NetworkHosts: []string{host},
		EnvVars:      []string{"GROWTHBOOK_API_URL", "GROWTHBOOK_TOKEN"},
		RiskClass:    plugin.RiskActive,
	}
	if err := plugin.ServeReviewedFlagProvider("klarlabs/growthbook", version, provider, safety); err != nil {
		fmt.Fprintln(os.Stderr, "rollops-plugin-growthbook:", err)
		os.Exit(1)
	}
}
