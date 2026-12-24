# AccordBible Agents

**Standalone AccordBible Agent Server & Centralized Agentic Workspace** — compatible with **AccordBible Mobile**, **AccordBible Web**, **AccordBible Desktop**, and the standalone **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)**.

## Highlights

- **One Unified Protocol:** Uses the same REST + WebSocket API (`/health`, `/api/server`, `/api/workspaces/:ws/...`, `/events`) and `agentapp://connect?...` Pairing URI format as `remote-agent-server-client-app`, plus `POST /api/workspaces/:ws/lookup` for instant slash-command Bible lookups (`/bible`, `/commentary`, `/lexicon`, `/xrefs`, `/morphology`, `/interlinear`, `/original`, `/search`, `/summary`, `/analysis`, `/testimony`).
  - Users already running `remote-agent-server-client-app` can add `~/accordbible/agentic-workspace` to their existing server without running a second server.
  - Users running `accordbible-agent-server` can connect from **any browser** (built-in embedded Web/PWA UI at `http://localhost:33378`), the native **Remote Agent Client App** (macOS/Windows/Linux/iOS/Android), **AccordBible Desktop**, **AccordBible Mobile**, or **AccordBible Web**.
- **Default Port `33378` & Isolated Env Vars:** Uses `ACCORDBIBLE_AGENT_SERVER_*` environment variables (`ACCORDBIBLE_AGENT_SERVER_PORT`, `ACCORDBIBLE_AGENT_SERVER_TOKEN`, `ACCORDBIBLE_AGENT_SERVER_LISTEN`, `ACCORDBIBLE_AGENT_SERVER_CONFIG`, `ACCORDBIBLE_AGENT_SERVER_NAME`) so it never conflicts with `remote-agent-server-client-app` (`AGENT_SERVER_*`, port `9420`) on the same machine.
- **Standalone Auto-Setup:** Automatically initializes `~/accordbible/agentic-workspace/` (from `accordbible-agentic-workspace.zip`, ensuring `studies/`, `images/`, `notes/`, `export/`, and `bibles/` exist) and downloads Bible databases from `accordbible/data` into `~/accordbible/data/` on first run—no need to install AccordBible Desktop/Web/Mobile first.
- **Clean Workspace File Tree:** Automatically hides `AGENTS.md` / `CLAUDE.md` from the file browser, orders folders by their most recently modified visible item (with empty folders sorted alphabetically below), sorts items newest-first inside each folder, and resolves `file://`, `~/...`, leading-slash, and bare-filename links safely inside the workspace.
- **Centralized Workspace & Skills:** Adapted from `biblemate-agentic-workspace` for AccordBible (`~/accordbible/data`, `~/accordbible/data_custom`, study outputs saved to `studies/`, cross-platform `pandoc` & `/update-agents` skill across `.agents`, `.claude`, `.codex`, `.grok`, and `.cursor`).

## Latest Release (`v0.1.0`)

Prebuilt binaries and the packaged agentic workspace archive are published on the [GitHub Releases](https://github.com/accordbible/agents/releases/latest) page ([`v0.1.0`](https://github.com/accordbible/agents/releases/tag/v0.1.0)):

### AccordBible Agent Server (`accordbible-agent-server` with embedded Web/PWA UI)

| Platform | Architecture | Release Asset |
|---|---|---|
| **macOS** | Universal (`arm64` + `amd64`) | [`accordbible-agent-server-darwin-universal`](https://github.com/accordbible/agents/releases/download/v0.1.0/accordbible-agent-server-darwin-universal) |
| **macOS** | Apple Silicon (`arm64`) | [`accordbible-agent-server-darwin-arm64`](https://github.com/accordbible/agents/releases/download/v0.1.0/accordbible-agent-server-darwin-arm64) |
| **macOS** | Intel (`amd64`) | [`accordbible-agent-server-darwin-amd64`](https://github.com/accordbible/agents/releases/download/v0.1.0/accordbible-agent-server-darwin-amd64) |
| **Linux** | `x86_64` (`amd64`) | [`accordbible-agent-server-linux-amd64`](https://github.com/accordbible/agents/releases/download/v0.1.0/accordbible-agent-server-linux-amd64) |
| **Linux** | `arm64` | [`accordbible-agent-server-linux-arm64`](https://github.com/accordbible/agents/releases/download/v0.1.0/accordbible-agent-server-linux-arm64) |
| **Windows** | `x86_64` (`amd64`) | [`accordbible-agent-server-windows-amd64.exe`](https://github.com/accordbible/agents/releases/download/v0.1.0/accordbible-agent-server-windows-amd64.exe) |
| **Windows** | `arm64` | [`accordbible-agent-server-windows-arm64.exe`](https://github.com/accordbible/agents/releases/download/v0.1.0/accordbible-agent-server-windows-arm64.exe) |

### Agentic Workspace Archive

| Platform | Description | Release Asset |
|---|---|---|
| **All Platforms** | Packaged `.agents`, `.claude`, `.codex`, `.cursor`, `.grok` skills, personas & scripts (synced automatically on first server run, or extract manually to `~/accordbible/agentic-workspace/`) | [`accordbible-agentic-workspace.zip`](https://github.com/accordbible/agents/releases/download/v0.1.0/accordbible-agentic-workspace.zip) |

## Quick Start (Step-by-Step Setup)

### 1. Prerequisites
- Install and sign in to **at least one** supported AI CLI on the host machine (no separate API keys needed):
  - **Antigravity (`agy`)**: [antigravity.google/download](https://antigravity.google/download) → run `agy` to sign in
  - **Claude Code (`claude`)**: [code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart) → run `claude` to sign in
  - **Grok Build (`grok`)**: [grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli) → run `grok` to sign in
  - **Codex (`codex`)**: [learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started) → run `codex` to sign in
- **No Go toolchain required** when using a prebuilt binary from [GitHub Releases](https://github.com/accordbible/agents/releases/latest). Use **Go 1.23+** only if building from source, or **Docker** (`docker/docker-compose.yml`).

### 2. Start the Server

#### Option A: Run a Prebuilt Binary (Recommended)

Download the binary for your OS/architecture from [Release `v0.1.0`](https://github.com/accordbible/agents/releases/tag/v0.1.0) and run it:

```bash
# macOS / Linux example
chmod +x accordbible-agent-server-darwin-universal
./accordbible-agent-server-darwin-universal --generate-token
```

```powershell
# Windows (PowerShell) example
.\accordbible-agent-server-windows-amd64.exe --generate-token
```

#### Option B: Build from Source

```bash
git clone https://github.com/accordbible/agents.git
cd agents

# Build server binary (includes embedded Web/PWA UI)
make build

# Start with automatic workspace & Bible database setup and a generated token
./server/bin/accordbible-agent-server --generate-token
```

On first run, the server automatically creates `~/accordbible/agentic-workspace/`, downloads the Bible databases into `~/accordbible/data/`, and prints a **`Pairing URI:`** (`agentapp://connect?url=...&token=...`) in the terminal.

### 3. Connect Your App
- **AccordBible Mobile**: Open **Settings → AccordBible Agents → Paste Pairing URI → Import URI → Save**.
- **AccordBible Web** (*Bring Your Own Agents*): Open **Settings → Bring Your Own Agents → Paste Pairing URI → Import URI → Save**.
- **AccordBible Desktop**: Open **Settings → AccordBible Agents → Remote Agent Server → Paste Pairing URI → Import URI → Save**.
- **Browser / Standalone Client**: Open `http://127.0.0.1:33378` directly in any browser, or import the same Pairing URI into **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)**.
- **Connecting Away from Home**: Use your machine's LAN IP (`http://192.168.x.x:33378`) on home Wi-Fi, or **Tailscale** (`http://100.x.y.z:33378`) / a reverse proxy with HTTPS (`https://agent.yourdomain.com`) from outside your network.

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
