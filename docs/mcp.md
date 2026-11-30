# Tailcat Box MCP

`tailcat-box-mcp` is a headless companion to Tailcat Box. It serves MCP over a
single Tailcat port. The MCP client connects to a local forward, and Tailcat
carries the requests to the peer.

```text
Codex → http://127.0.0.1:18673/mcp → Tailcat → peer MCP endpoint
```

The endpoint provides:

- `node_status` for the configured node label, OS, and current UTC time.
- `service_status` on Linux when the operator supplies one or more exact
  systemd service names. The tool returns the load, active, and sub-state of
  an allowed unit.

## Build

```sh
go build -o tailcat-box-mcp ./cmd/tailcat-box-mcp
```

Build for each side's OS and architecture. On Windows use
`go build -o tailcat-box-mcp.exe ./cmd/tailcat-box-mcp`. The headless build
does not use Wails or WebKit.

## Serve on the peer

Run these commands as the account that will run the endpoint. The example
uses `cron.service` on a Linux system with systemd. Omit `-service` to serve
only `node_status`, or repeat it for each allowed unit.

```sh
umask 077
state="$HOME/.local/state/tailcat-box-mcp"
mkdir -p "$state"
if [ ! -s "$state/token" ]; then
  openssl rand -base64 32 | tr '+/' '-_' | tr -d '=' > "$state/token"
fi
./tailcat-box-mcp serve -state-dir "$state" -node my-server -service cron.service
```

Use a separate private state directory for each server. Once the endpoint
is ready, the `address` file contains its Tailcat address. Keep the
`identity.json` file to preserve that address across restarts. Transfer only
the `address` and `token` files securely to the authorized client, and keep
both private. A supervisor such as systemd can run the same command under a
dedicated account.

The HTTP server binds to IPv4 loopback and requires the bearer token on all
MCP requests. The Tailcat serve maps only the MCP port. No public inbound
port or SSH credential is required to use the tools.

## Forward on the client

```sh
./tailcat-box-mcp forward -address-file /private/path/address -local-port 18673
```

Use the same command with `tailcat-box-mcp.exe` on Windows, or create a Local
forward in the Tailcat Box desktop app with local port `18673` and peer
port `18672`. If the peer sets a different `-port`, set the matching
`-remote-port` in the client.

In Magpie's **Library → MCP**, add an HTTP server with URL
`http://127.0.0.1:18673/mcp`, set its `Authorization` header to
`Bearer <token from the peer>`, enable it for Codex, and mark the entry
local to this computer. Start a new Codex session with the forward running.
With Magpie's MCP router enabled, the tools are available through the
router. Otherwise Magpie writes the endpoint into Codex's MCP configuration.

To verify the connection, ask Codex to call `node_status` and check the
returned node label and UTC time. You can also call `service_status` with a
unit configured on the peer.
