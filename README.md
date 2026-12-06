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

The current candidate uses a native draft based on the live revision. Prepare
it before creating the Rollops plan and complete any required approval before
planning. Create a fresh plan if the live feature or eligible drafts change.
GrowthBook's normal draft creation endpoint bases new drafts on the current live
revision. A continuous multi-stage rollout therefore still needs a supported
way to prepare and approve each stage before planning. The local conformance
fixture seeds that revision graph directly.

## Configuration

Set these variables in the plugin process environment.

| Variable | Description |
| --- | --- |
| `GROWTHBOOK_API_URL` | HTTPS base URL for the patched backend. Numeric loopback HTTP is supported for local tests. |
| `GROWTHBOOK_TOKEN` | API key with permission to read and publish the selected feature. |

Run `make build` and `make checksum` to build a local binary and calculate its
SHA-256 pin. Use `make test` for the Go race tests. The opt-in conformance test
requires a disposable patched backend and a fresh fixture for each subtest.

## License

MIT
