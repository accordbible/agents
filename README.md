# AccordBible Agents

**Standalone AccordBible Agent Server & Centralized Agentic Workspace** — compatible with **AccordBible Mobile**, **AccordBible Web**, **AccordBible Desktop**, and the standalone **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)**.

## Highlights

- **One Unified Protocol:** Uses the same REST + WebSocket API (`/health`, `/api/server`, `/api/workspaces/:ws/...`, `/events`) and `agentapp://connect?...` Pairing URI format as `remote-agent-server-client-app`.
  - Users already running `remote-agent-server-client-app` can add `~/accordbible/agentic-workspace` to their existing server without running a second server.
  - Users running `accordbible-agent-server` can connect from **any browser** (built-in embedded Web/PWA UI at `http://localhost:33378`), the native **Remote Agent Client App** (macOS/Windows/Linux/iOS/Android), **AccordBible Mobile**, or **AccordBible Web**.
- **Default Port `33378` & Isolated Env Vars:** Uses `ACCORDBIBLE_AGENT_SERVER_*` environment variables (`ACCORDBIBLE_AGENT_SERVER_PORT`, `ACCORDBIBLE_AGENT_SERVER_TOKEN`, `ACCORDBIBLE_AGENT_SERVER_LISTEN`, `ACCORDBIBLE_AGENT_SERVER_CONFIG`, `ACCORDBIBLE_AGENT_SERVER_NAME`) so it never conflicts with `remote-agent-server-client-app` (`AGENT_SERVER_*`, port `9420`) on the same machine.
- **Standalone Auto-Setup:** Automatically initializes `~/accordbible/agentic-workspace/` (from `accordbible-agentic-workspace.zip`) and downloads Bible databases from `accordbible/data` into `~/accordbible/data/` on first run—no need to install AccordBible Desktop/Web/Mobile first.
- **Centralized Workspace & Skills:** Adapted from `biblemate-agentic-workspace` for AccordBible (`~/accordbible/data`, `~/accordbible/data_custom`, study outputs saved to `studies/`).

## Quick Start

```bash
# Build server binary (includes embedded Web/PWA UI)
make build

# Start with automatic workspace & database setup and a generated token
./server/bin/accordbible-agent-server --generate-token
# Open http://127.0.0.1:33378 in any browser, or paste the printed Pairing URI
# into AccordBible Mobile, AccordBible Web, or Remote Agent Client App.
```

### Fixed Token & Custom Port

```bash
ACCORDBIBLE_AGENT_SERVER_TOKEN="my-secret-token" \
ACCORDBIBLE_AGENT_SERVER_PORT=33378 \
  ./server/bin/accordbible-agent-server
```

### Useful Flags

| Flag | Environment Variable | Description |
|---|---|---|
| `--port` | `ACCORDBIBLE_AGENT_SERVER_PORT` | Listen port (default `33378`) |
| `--listen` | `ACCORDBIBLE_AGENT_SERVER_LISTEN` | Full listen address (default `0.0.0.0:33378`) |
| `--auto-port` | `ACCORDBIBLE_AGENT_SERVER_AUTO_PORT` | Auto-pick next free port if busy |
| `--token` | `ACCORDBIBLE_AGENT_SERVER_TOKEN` | Bearer auth token |
| `--generate-token` | — | Generate a random token on startup |
| `--config` | `ACCORDBIBLE_AGENT_SERVER_CONFIG` | Path to `server.yaml` / `server.json` |
| `--workspace` | — | Expose extra workspace (`/path` or `Name=/path`, repeatable) |
| `--home` | `ACCORDBIBLE_HOME` | AccordBible data home (default `~/accordbible`) |
| `--workspace-dir` | `ACCORDBIBLE_WORKSPACE_DIR` | Default workspace dir (default `<home>/agentic-workspace`) |
| `--dev-data-token` | `ACCORDBIBLE_DEVELOPER_DATA_TOKEN` | Optional GitHub PAT for `accordbible/data_custom` |
| `--skip-setup` | `ACCORDBIBLE_SKIP_SETUP=1` | Skip startup workspace & DB sync |
| `--skip-data-sync` | — | Sync workspace files only, skip Bible DB download |
| `--setup-only` | — | Run setup and exit |

## Repository Structure

```text
agents/
├── accordbible-agentic-workspace.zip   # Packaged workspace archive synced by agents/desktop/web
├── workspace/                          # Source workspace (.agents, .claude, .codex, .grok, .cursor, studies/)
├── server/                             # Go server (REST + WebSocket + CLI runner + auto-setup + embedded Web UI)
├── scripts/                            # Workspace adaptation & packaging script
├── docker/                             # Dockerfile & docker-compose.yml
├── server.example.yaml                 # Annotated multi-workspace configuration
└── Makefile                            # Build, test, and pack targets
```
