package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/accordbible/agents/server/internal/agent"
	"github.com/accordbible/agents/server/internal/config"
	"github.com/accordbible/agents/server/internal/server"
	"github.com/accordbible/agents/server/internal/setup"
)

type stringSliceFlag []string

func (s *stringSliceFlag) String() string { return strings.Join(*s, ", ") }
func (s *stringSliceFlag) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func main() {
	var (
		configPath    string
		workspaces    stringSliceFlag
		homeDir       string
		workspaceDir  string
		serverName    string
		listenAddr    string
		port          int
		autoPort      bool
		token         string
		generateToken bool
		staticDir     string
		devDataToken  string
		skipSetup     bool
		skipDataSync  bool
		forceSetup    bool
		setupOnly     bool
		showVersion   bool
	)

	flag.StringVar(&configPath, "config", "", "Path to server.yaml or server.json configuration file (or ACCORDBIBLE_AGENT_SERVER_CONFIG)")
	flag.Var(&workspaces, "workspace", "Workspace directory to expose (repeatable; format: /path or name=/path)")
	flag.StringVar(&homeDir, "home", "", "AccordBible home directory containing data/ and agentic-workspace/ (default ~/accordbible or ACCORDBIBLE_HOME)")
	flag.StringVar(&workspaceDir, "workspace-dir", "", "Default AccordBible agentic workspace directory (default <home>/agentic-workspace)")
	flag.StringVar(&serverName, "name", "", "Friendly server name shown in client apps (or ACCORDBIBLE_AGENT_SERVER_NAME)")
	flag.StringVar(&listenAddr, "listen", "", "Listen address (default 0.0.0.0:33378 or ACCORDBIBLE_AGENT_SERVER_LISTEN)")
	flag.IntVar(&port, "port", 0, "TCP port to listen on (overrides listen port; default 33378 or ACCORDBIBLE_AGENT_SERVER_PORT)")
	flag.BoolVar(&autoPort, "auto-port", false, "Automatically pick the next free port if the requested port is in use")
	flag.StringVar(&token, "token", "", "Bearer auth token required by clients (or ACCORDBIBLE_AGENT_SERVER_TOKEN)")
	flag.BoolVar(&generateToken, "generate-token", false, "Generate a random auth token if none is configured")
	flag.StringVar(&staticDir, "static-dir", "", "Serve built web client files from this directory (overrides embedded Web/PWA UI)")
	flag.StringVar(&devDataToken, "dev-data-token", "", "Optional GitHub PAT for syncing accordbible/data_custom (or ACCORDBIBLE_DEVELOPER_DATA_TOKEN)")
	flag.BoolVar(&skipSetup, "skip-setup", false, "Skip automatic workspace and Bible database setup on startup (or ACCORDBIBLE_SKIP_SETUP=1)")
	flag.BoolVar(&skipDataSync, "skip-data-sync", false, "Initialize agentic-workspace files only without syncing Bible databases")
	flag.BoolVar(&forceSetup, "force-setup", false, "Force refresh of AccordBible agentic workspace files")
	flag.BoolVar(&setupOnly, "setup-only", false, "Run AccordBible workspace & database setup and exit")
	flag.BoolVar(&showVersion, "version", false, "Print version and exit")
	flag.Parse()

	if showVersion {
		fmt.Printf("accordbible-agent-server v%s\n", server.Version)
		return
	}

	if strings.TrimSpace(homeDir) == "" {
		homeDir = setup.DefaultHomeDir()
	}
	if strings.TrimSpace(workspaceDir) == "" {
		workspaceDir = setup.DefaultWorkspaceDir(homeDir)
	}
	// Propagate resolved ACCORDBIBLE_HOME to child CLI/Python retriever processes.
	if strings.TrimSpace(os.Getenv("ACCORDBIBLE_HOME")) == "" {
		_ = os.Setenv("ACCORDBIBLE_HOME", homeDir)
	}
	if strings.TrimSpace(devDataToken) == "" {
		devDataToken = strings.TrimSpace(os.Getenv("ACCORDBIBLE_DEVELOPER_DATA_TOKEN"))
	}
	if !skipSetup {
		if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_SKIP_SETUP")); v == "1" || strings.EqualFold(v, "true") {
			skipSetup = true
		}
	}

	if !skipSetup || setupOnly {
		fmt.Printf("Checking AccordBible workspace (%s) and data (%s)...\n", workspaceDir, homeDir)
		setupCtx, cancelSetup := context.WithTimeout(context.Background(), 30*time.Minute)
		rep := setup.Run(setupCtx, setup.Options{
			HomeDir:      homeDir,
			WorkspaceDir: workspaceDir,
			DevDataToken: devDataToken,
			SkipDataSync: skipDataSync,
			Force:        forceSetup,
			Log: func(msg string) {
				fmt.Printf("  [setup] %s\n", msg)
			},
		})
		cancelSetup()
		if len(rep.Errors) > 0 {
			fmt.Fprintf(os.Stderr, "Setup finished with %d warning(s): %s\n", len(rep.Errors), strings.Join(rep.Errors, "; "))
		} else {
			fmt.Printf("Setup complete (changed=%d, seeded=%d, skipped=%d, workspaceReady=%v, dataReady=%v)\n",
				rep.Changed, rep.Seeded, rep.Skipped, rep.WorkspaceReady, rep.DataReady)
		}
		if setupOnly {
			if !rep.WorkspaceReady {
				os.Exit(1)
			}
			return
		}
	} else {
		setup.EnsureWorkspaceFolders(workspaceDir)
	}

	if generateToken && strings.TrimSpace(token) == "" && strings.TrimSpace(os.Getenv("ACCORDBIBLE_AGENT_SERVER_TOKEN")) == "" {
		token = randomToken(24)
	}

	cfg, err := config.Load(config.CLIOptions{
		ConfigPath:           configPath,
		Workspaces:           workspaces,
		DefaultWorkspacePath: workspaceDir,
		ServerName:           serverName,
		Listen:               listenAddr,
		Port:                 port,
		AutoPort:             autoPort,
		Token:                token,
		StaticDir:            staticDir,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	srv, err := server.Start(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
		os.Exit(1)
	}

	printBanner(cfg, srv, homeDir)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	fmt.Println("\nShutting down accordbible-agent-server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Stop(ctx)
}

func randomToken(nBytes int) string {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("tok-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func printBanner(cfg *config.Config, srv *server.Server, homeDir string) {
	urls := server.FormatListenURLs(srv.Addr)
	fmt.Println("============================================================")
	fmt.Printf("  AccordBible Agent Server v%s  (%s)\n", server.Version, cfg.Server.Name)
	fmt.Println("============================================================")
	fmt.Printf("  Listening on: %s\n", srv.Addr)
	fmt.Printf("  Data Home:    %s\n", homeDir)
	for i, u := range urls {
		if i == 0 {
			fmt.Printf("  Local URL:    %s\n", u)
		} else {
			fmt.Printf("  Network URL:  %s\n", u)
		}
	}
	if strings.TrimSpace(cfg.Server.Token) != "" {
		fmt.Printf("  Auth Token:   %s\n", cfg.Server.Token)
		pairURL := urls[len(urls)-1]
		fmt.Printf("  Pairing URI:  %s\n", server.PairingURI(cfg.Server.Name, pairURL, cfg.Server.Token))
	} else {
		fmt.Println("  Auth Token:   (disabled — consider setting --token or --generate-token)")
	}
	fmt.Println("------------------------------------------------------------")
	fmt.Println("  Workspaces:")
	for _, ws := range cfg.Workspaces {
		mode := "all folders"
		if !ws.Files.IsWildcardRoots() {
			roots := make([]string, 0, len(ws.Files.Roots))
			for _, r := range ws.Files.Roots {
				roots = append(roots, r.Path)
			}
			mode = "roots: " + strings.Join(roots, ", ")
		}
		fmt.Printf("    • %s %s [%s] -> %s (%s)\n", ws.Icon, ws.Name, ws.ID, ws.Path, mode)
	}
	fmt.Println("------------------------------------------------------------")
	var avail []string
	for _, b := range agent.Backends() {
		if b.Available {
			avail = append(avail, b.Label+" ("+b.ID+")")
		}
	}
	if len(avail) == 0 {
		fmt.Println("  Agent CLIs:   none detected on PATH")
	} else {
		fmt.Printf("  Agent CLIs:   %s\n", strings.Join(avail, ", "))
	}
	fmt.Println("============================================================")
}
