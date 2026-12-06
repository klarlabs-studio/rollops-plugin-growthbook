# rollops-plugin-growthbook

A reviewed feature-flag provider for the [Rollops](https://github.com/klarlabs-studio/rollops)
v1 plugin contract. It inspects the enabled state and percentage of a boolean
GrowthBook feature in one environment. A reviewed update compares the Rollops
revision with the server's view of the live feature and eligible drafts, then
publishes the unique draft that matches the requested exposure. Retrying an
accepted request returns its original receipt.

## Development status

This provider requires the companion reviewed-publication patch on a
self-hosted GrowthBook backend. The backend needs a MongoDB replica set for
transactions and GrowthBook's scheduled jobs enabled for SDK cache refresh.
Keep the provider out of production until the GrowthBook backend and rollout
workflow have been qualified together.

Prepare native drafts before creating the Rollops plan. The patched GrowthBook
draft API accepts `forkFromVersion` to prepare a later stage against an
earlier stage. When increasing a rollout rule to full coverage, include
`type: "rollout"` in the rule update to preserve its bucketing settings.

The local conformance fixture creates the complete draft chain through the
GrowthBook API. With mandatory reviews and strict rebase enabled, GrowthBook
requires the next stage to be re-approved after its parent becomes live.
Create a fresh Rollops plan after re-approval. Continuous pre-approved
rollouts still require approval of the exact proposed parent.

## Configuration

Set these variables in the plugin process environment.

| Variable | Description |
| --- | --- |
| `GROWTHBOOK_API_URL` | HTTPS base URL for the patched backend. Numeric loopback HTTP is supported for local tests. |
| `GROWTHBOOK_TOKEN` | API key with permission to read and publish the selected feature. |

In the Rollops process environment, include both variable names in
`ROLLOPS_PLUGIN_ALLOWED_ENV` and the backend's exact host and port in
`ROLLOPS_PLUGIN_ALLOWED_HOSTS`. For an HTTPS endpoint without an explicit port,
allow-list its host with port 443.

Run `make build` and `make checksum` to build a local binary and calculate its
SHA-256 pin. Use `make test` for the Go race tests. The opt-in conformance test
requires a disposable patched backend and a fresh fixture for each subtest.

## License

MIT
