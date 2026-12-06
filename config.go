package growthbook

import "os"

// FromEnv reads the GrowthBook server URL and API key from the plugin environment.
func FromEnv() Provider {
	return Provider{
		BaseURL: os.Getenv("GROWTHBOOK_API_URL"),
		Token:   os.Getenv("GROWTHBOOK_TOKEN"),
	}
}
