package agent

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// LookupResult is the response of POST /api/workspaces/:ws/lookup.
// Direct is false when the query is not a supported workspace lookup or the
// workspace does not provide that lookup script (so the client should forward
// the prompt to the CLI agent instead).
type LookupResult struct {
	Direct bool   `json:"direct"`
	Text   string `json:"text"`
}

type retrieverSpec struct {
	command string
	script  string
}

var localRetrievers = []retrieverSpec{
	{command: "bible", script: "bible/bible_retriever.py"},
	{command: "commentary", script: "commentary/commentary_retriever.py"},
	{command: "xrefs", script: "xrefs/xrefs_retriever.py"},
	{command: "lexicon", script: "lexicon/lexicon_retriever.py"},
	{command: "morphology", script: "morphology/morphology_retriever.py"},
	{command: "interlinear", script: "interlinear/interlinear_retriever.py"},
	{command: "original", script: "original/original_retriever.py"},
	{command: "search", script: "search/search_retriever.py"},
	{command: "summary", script: "chapter-summary/chapter_summary_retriever.py"},
	{command: "chapter-summary", script: "chapter-summary/chapter_summary_retriever.py"},
	{command: "analysis", script: "book-analysis/book_analysis_retriever.py"},
	{command: "book-analysis", script: "book-analysis/book_analysis_retriever.py"},
	{command: "testimony", script: "testimony/testimony_retriever.py"},
}

func parseDirectLookup(query string) (retrieverSpec, []string, bool) {
	fields := strings.Fields(strings.TrimSpace(query))
	if len(fields) == 0 || !strings.HasPrefix(fields[0], "/") {
		return retrieverSpec{}, nil, false
	}
	name := strings.ToLower(strings.TrimPrefix(fields[0], "/"))
	for _, spec := range localRetrievers {
		if spec.command == name {
			return spec, fields[1:], true
		}
	}
	return retrieverSpec{}, nil, false
}

// RunLookup executes a workspace retriever Python script when query is a known
// slash lookup command (e.g. "/bible NET John 3:16") and the script exists in
// workspaceDir/.agents/skills/. Otherwise it returns Direct=false.
func RunLookup(parent context.Context, workspaceDir, query string) LookupResult {
	spec, args, ok := parseDirectLookup(query)
	if !ok {
		return LookupResult{Direct: false}
	}
	script := filepath.Join(workspaceDir, ".agents", "skills", filepath.FromSlash(spec.script))
	if _, err := os.Stat(script); err != nil {
		return LookupResult{Direct: false}
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		if python, err = exec.LookPath("python"); err != nil {
			return LookupResult{Direct: true, Text: fmt.Sprintf("python3 is required to run the %s lookup", spec.command)}
		}
	}
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 60*time.Second)
	defer cancel()

	cmdArgs := append([]string{script}, args...)
	cmd := exec.CommandContext(ctx, python, cmdArgs...)
	cmd.Dir = workspaceDir
	cmd.Env = agentCommandEnv()
	if strings.TrimSpace(os.Getenv("ACCORDBIBLE_HOME")) == "" {
		cmd.Env = append(cmd.Env, "ACCORDBIBLE_HOME="+filepath.Dir(workspaceDir))
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err = cmd.Run()
	text := strings.TrimSpace(out.String())
	const max = 120000
	if len(text) > max {
		text = text[:max] + "\n\n… truncated"
	}
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return LookupResult{Direct: true, Text: "The lookup timed out."}
		}
		if ctx.Err() == context.Canceled {
			if text == "" {
				text = "Stopped."
			}
			return LookupResult{Direct: true, Text: text}
		}
		if text == "" {
			text = fmt.Sprintf("%s lookup failed: %v", spec.command, err)
		}
	}
	if text == "" {
		text = "(no output)"
	}
	return LookupResult{Direct: true, Text: text}
}
