package setup

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const WorkspaceArchiveName = "accordbible-agentic-workspace.zip"

// Options controls standalone AccordBible workspace & database auto-setup.
type Options struct {
	HomeDir       string // Default: ~/accordbible
	WorkspaceDir  string // Default: <HomeDir>/agentic-workspace
	DataDir       string // Default: <HomeDir>/data
	CustomDir     string // Default: <HomeDir>/data_custom
	DevDataToken  string // Optional GitHub PAT for accordbible/data_custom
	SkipDataSync  bool   // Skip Bible database download/sync
	Force         bool   // Force workspace refresh
	LocalZipPaths []string
	Log           func(string)
}

// Report summarizes what auto-setup did.
type Report struct {
	WorkspaceReady bool
	DataReady      bool
	Changed        int
	Seeded         int
	Skipped        int
	Errors         []string
}

func DefaultHomeDir() string {
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_HOME")); v != "" {
		return expandHome(v)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "accordbible"
	}
	return filepath.Join(home, "accordbible")
}

func DefaultWorkspaceDir(homeDir string) string {
	if v := strings.TrimSpace(os.Getenv("ACCORDBIBLE_WORKSPACE_DIR")); v != "" {
		return expandHome(v)
	}
	if strings.TrimSpace(homeDir) == "" {
		homeDir = DefaultHomeDir()
	}
	return filepath.Join(homeDir, "agentic-workspace")
}

func expandHome(p string) string {
	p = strings.TrimSpace(p)
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			if p == "~" {
				return home
			}
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

// Run ensures the AccordBible agentic workspace and (optionally) Bible databases are ready.
func Run(ctx context.Context, opts Options) Report {
	var report Report
	logf := func(format string, args ...any) {
		if opts.Log != nil {
			opts.Log(fmt.Sprintf(format, args...))
		}
	}

	if strings.TrimSpace(opts.HomeDir) == "" {
		opts.HomeDir = DefaultHomeDir()
	}
	if strings.TrimSpace(opts.WorkspaceDir) == "" {
		opts.WorkspaceDir = DefaultWorkspaceDir(opts.HomeDir)
	}
	if strings.TrimSpace(opts.DataDir) == "" {
		opts.DataDir = filepath.Join(opts.HomeDir, "data")
	}
	if strings.TrimSpace(opts.CustomDir) == "" {
		opts.CustomDir = filepath.Join(opts.HomeDir, "data_custom")
	}

	ensureDirs(opts)

	// 1. Sync workspace files into <HomeDir>/agentic-workspace
	if err := syncWorkspace(ctx, opts, &report, logf); err != nil {
		report.Errors = append(report.Errors, "workspace: "+err.Error())
		logf("Workspace setup warning: %v", err)
	}
	report.WorkspaceReady = workspacePresent(opts.WorkspaceDir)

	// 2. Optionally sync Bible databases into <HomeDir>/data (and data_custom)
	if !opts.SkipDataSync {
		if err := syncDataRepo(ctx, dataRepo, dataPrefix, opts.DataDir, opts.Force, &report, logf); err != nil {
			report.Errors = append(report.Errors, "data: "+err.Error())
			logf("Bible data sync warning: %v", err)
		}
		if tok := strings.TrimSpace(opts.DevDataToken); tok != "" && ctx.Err() == nil {
			authCtx := WithToken(ctx, tok)
			if err := syncDataRepo(authCtx, customDataRepo, customDataPrefix, opts.CustomDir, opts.Force, &report, logf); err != nil {
				report.Errors = append(report.Errors, "custom_data: "+err.Error())
				logf("Custom data sync warning: %v", err)
			}
		}
	}
	report.DataReady = coreDataPresent(opts.DataDir)
	return report
}

// EnsureWorkspaceFolders ensures the standard AccordBible agentic workspace folders exist.
func EnsureWorkspaceFolders(wsDir string) {
	for _, sub := range []string{"studies", "images", "notes", "export", "bibles"} {
		_ = os.MkdirAll(filepath.Join(wsDir, sub), 0o755)
	}
}

func ensureDirs(opts Options) {
	_ = os.MkdirAll(opts.WorkspaceDir, 0o755)
	EnsureWorkspaceFolders(opts.WorkspaceDir)
	for _, d := range []string{
		opts.DataDir,
		filepath.Join(opts.DataDir, "bibles"),
		filepath.Join(opts.DataDir, "commentaries"),
		filepath.Join(opts.DataDir, "lexicons"),
		opts.CustomDir,
	} {
		_ = os.MkdirAll(d, 0o755)
	}
}

func workspacePresent(wsDir string) bool {
	if _, err := os.Stat(filepath.Join(wsDir, "AGENTS.md")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(wsDir, ".agents", "agents.md")); err == nil {
		return true
	}
	return false
}

func coreDataPresent(dataDir string) bool {
	for _, rel := range []string{"bibles/NET.bible", "bibles/KJV.bible", "cross-reference.sqlite"} {
		if info, err := os.Stat(filepath.Join(dataDir, filepath.FromSlash(rel))); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

func syncWorkspace(ctx context.Context, opts Options, report *Report, logf func(string, ...any)) error {
	manifest := loadManifest(opts.WorkspaceDir)
	hasLocal := workspacePresent(opts.WorkspaceDir)

	// Try GitHub first when online (or fallback to local accordbible-agentic-workspace.zip)
	var zipSHA string
	blobs, listErr := listBlobs(ctx, workspaceRepo, branchMain)
	if listErr == nil {
		for _, item := range blobs {
			if item.Path == WorkspaceArchiveName {
				zipSHA = item.SHA
				break
			}
		}
	}

	if zipSHA != "" {
		recorded, has := manifest[WorkspaceArchiveName]
		action := ResolveAction(hasLocal, opts.Force, recorded.Parts, has, []string{zipSHA})
		if action == "seed" {
			manifest[WorkspaceArchiveName] = signature{Parts: []string{zipSHA}}
			_ = saveManifest(opts.WorkspaceDir, manifest)
			report.Seeded++
			return nil
		}
		if action == "skip" {
			report.Skipped++
			return nil
		}
		logf("Downloading %s from %s...", WorkspaceArchiveName, workspaceRepo)
		tmp, err := os.CreateTemp("", "accordbible-workspace-*.zip")
		if err != nil {
			return err
		}
		tmpName := tmp.Name()
		tmp.Close()
		defer os.Remove(tmpName)
		if err := downloadTo(ctx, workspaceRepo, branchMain, WorkspaceArchiveName, tmpName, nil); err == nil {
			if err := InstallWorkspaceZip(tmpName, opts.WorkspaceDir); err != nil {
				return err
			}
			manifest[WorkspaceArchiveName] = signature{Parts: []string{zipSHA}}
			_ = saveManifest(opts.WorkspaceDir, manifest)
			report.Changed++
			logf("Installed AccordBible agentic workspace into %s", opts.WorkspaceDir)
			return nil
		}
	}

	// Fallback: local zip (bundled beside binary or repo root) when workspace is not yet initialized or forced
	if !hasLocal || opts.Force {
		if localZip := findLocalWorkspaceZip(opts.LocalZipPaths); localZip != "" {
			logf("Initializing AccordBible agentic workspace from local %s...", localZip)
			if err := InstallWorkspaceZip(localZip, opts.WorkspaceDir); err != nil {
				return err
			}
			report.Changed++
			logf("Initialized AccordBible agentic workspace in %s", opts.WorkspaceDir)
			return nil
		}
	}

	if hasLocal {
		report.Skipped++
		return nil
	}
	if listErr != nil {
		return fmt.Errorf("could not fetch %s from %s (%v) and no local %s found", WorkspaceArchiveName, workspaceRepo, listErr, WorkspaceArchiveName)
	}
	return fmt.Errorf("%s not found in %s and no local copy available", WorkspaceArchiveName, workspaceRepo)
}

func findLocalWorkspaceZip(extra []string) string {
	candidates := make([]string, 0, len(extra)+6)
	candidates = append(candidates, extra...)
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, WorkspaceArchiveName),
			filepath.Join(exeDir, "..", WorkspaceArchiveName),
			filepath.Join(exeDir, "..", "..", WorkspaceArchiveName),
		)
	}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates,
			filepath.Join(cwd, WorkspaceArchiveName),
			filepath.Join(cwd, "..", WorkspaceArchiveName),
		)
	}
	for _, c := range candidates {
		if strings.TrimSpace(c) == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

// InstallWorkspaceZip unpacks accordbible-agentic-workspace.zip into root without overwriting
// user-created study outputs, notes, images, exports, or settings.
func InstallWorkspaceZip(zipPath, root string) error {
	stage, err := os.MkdirTemp("", "accordbible-ws-stage-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := unzip(zipPath, stage); err != nil {
		return err
	}
	return walkCopyWorkspace(stage, root, "")
}

func walkCopyWorkspace(stage, root, rel string) error {
	src := stage
	if rel != "" {
		src = filepath.Join(stage, filepath.FromSlash(rel))
	}
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	dest := root
	if rel != "" {
		dest = filepath.Join(root, filepath.FromSlash(rel))
	}
	if info.IsDir() {
		if err := os.MkdirAll(dest, 0o755); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			childRel := entry.Name()
			if rel != "" {
				childRel = rel + "/" + entry.Name()
			}
			if err := walkCopyWorkspace(stage, root, childRel); err != nil {
				return err
			}
		}
		return nil
	}
	_, statErr := os.Stat(dest)
	if !keepWorkspaceFile(rel, statErr == nil) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return copyFile(src, dest)
}

func syncDataRepo(ctx context.Context, repo, prefix, targetDir string, force bool, report *Report, logf func(string, ...any)) error {
	blobs, err := listBlobs(ctx, repo, branchMain)
	if err != nil {
		return err
	}
	archives := groupArchives(blobs, prefix)
	manifest := loadManifest(targetDir)
	dirty := false
	for i, item := range archives {
		if ctx.Err() != nil {
			break
		}
		targetRel := strings.TrimSuffix(item.ZipRel, ".zip")
		target := filepath.Join(targetDir, filepath.FromSlash(targetRel))
		_, statErr := os.Stat(target)
		recorded, has := manifest[item.ZipRel]
		remote := archiveSig(item.Parts)
		action := ResolveAction(statErr == nil, force, recorded.Parts, has, remote.Parts)
		switch action {
		case "seed":
			manifest[item.ZipRel] = remote
			dirty = true
			report.Seeded++
			continue
		case "skip":
			report.Skipped++
			continue
		}
		logf("[%d/%d] %s %s...", i+1, len(archives), action, targetRel)
		if err := downloadAndInstallArchive(ctx, repo, item, filepath.Dir(target)); err != nil {
			report.Errors = append(report.Errors, fmt.Sprintf("%s: %v", item.ZipRel, err))
			continue
		}
		manifest[item.ZipRel] = remote
		dirty = true
		report.Changed++
	}
	if dirty {
		_ = saveManifest(targetDir, manifest)
	}
	return nil
}

func downloadAndInstallArchive(ctx context.Context, repo string, item archive, parent string) error {
	tmp, err := os.CreateTemp("", "accordbible-data-*.zip")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpName)

	if len(item.Parts) == 1 {
		if err := downloadTo(ctx, repo, branchMain, item.Parts[0].Path, tmpName, nil); err != nil {
			return err
		}
	} else {
		out, err := os.OpenFile(tmpName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		for _, part := range item.Parts {
			partTmp, err := os.CreateTemp("", "accordbible-part-*")
			if err != nil {
				out.Close()
				return err
			}
			partName := partTmp.Name()
			partTmp.Close()
			if err := downloadTo(ctx, repo, branchMain, part.Path, partName, nil); err != nil {
				os.Remove(partName)
				out.Close()
				return err
			}
			in, err := os.Open(partName)
			if err != nil {
				os.Remove(partName)
				out.Close()
				return err
			}
			_, copyErr := io.Copy(out, in)
			in.Close()
			os.Remove(partName)
			if copyErr != nil {
				out.Close()
				return copyErr
			}
		}
		if err := out.Close(); err != nil {
			return err
		}
	}
	return installZip(tmpName, parent)
}
