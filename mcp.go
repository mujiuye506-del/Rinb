package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type input struct {
	Command string `json:"command" jsonschema:"Bash script executed with the current user's full permissions"`
	Cwd     string `json:"cwd,omitempty" jsonschema:"Native directory under the configured project root. Relative paths start at that root."`
	Timeout int    `json:"timeout,omitempty" jsonschema:"Timeout in seconds (1-600). Defaults to 30."`
}
type output struct {
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	ExitCode  int    `json:"exitCode"`
	TimedOut  bool   `json:"timedOut"`
	Truncated bool   `json:"truncated"`
}
type limited struct {
	buf     bytes.Buffer
	clipped bool
}

const limit = 1024 * 1024

func (b *limited) Write(p []byte) (int, error) {
	n := len(p)
	if n > limit-b.buf.Len() {
		p = p[:limit-b.buf.Len()]
		b.clipped = true
	}
	b.buf.Write(p)
	return n, nil
}

// This guards against starting in the wrong project. Bash can still cd elsewhere.
func startDir(root, dir string) (string, error) {
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, dir)
	if err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("cwd outside configured root")
	}
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return "", fmt.Errorf("cwd is not a directory")
	}
	return dir, nil
}

func (s shell) call(ctx context.Context, root string, in input) (output, error) {
	if strings.TrimSpace(in.Command) == "" {
		return output{}, fmt.Errorf("empty command")
	}
	if in.Timeout == 0 {
		in.Timeout = 30
	}
	if in.Timeout < 1 || in.Timeout > 600 {
		return output{}, fmt.Errorf("timeout must be 1..600 seconds")
	}
	dir, err := startDir(root, in.Cwd)
	if err != nil {
		return output{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(in.Timeout)*time.Second)
	defer cancel()
	cmd := s.command(dir, false, in.Command)
	cmd.Env = append(cmd.Env, "RIN_MCP=1")
	var out, stderr limited
	cmd.Stdout, cmd.Stderr = &out, &stderr
	started := time.Now()
	code, err := execute(ctx, cmd)
	fmt.Fprintf(os.Stderr, "bash status=%d elapsed_ms=%d stdout_bytes=%d stderr_bytes=%d\n", code, time.Since(started).Milliseconds(), out.buf.Len(), stderr.buf.Len())
	if err != nil && err != context.DeadlineExceeded {
		return output{}, err
	}
	return output{out.buf.String(), stderr.buf.String(), code, err == context.DeadlineExceeded, out.clipped || stderr.clipped}, nil
}

func serve(s shell, root string) error {
	if !filepath.IsAbs(root) {
		return fmt.Errorf("--root requires an absolute native path")
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	if _, err = startDir(root, ""); err != nil {
		return err
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "let-use-bash", Version: "0.3.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "bash", Description: "Run Git Bash with host user permissions. No isolation. Review each command before approval."},
		func(ctx context.Context, _ *mcp.CallToolRequest, in input) (*mcp.CallToolResult, output, error) {
			out, err := s.call(ctx, root, in)
			return &mcp.CallToolResult{IsError: out.ExitCode != 0}, out, err
		})
	return server.Run(context.Background(), &mcp.StdioTransport{})
}
