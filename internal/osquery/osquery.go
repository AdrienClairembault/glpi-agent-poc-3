// Package osquery runs queries using the osqueryi binary.
package osquery

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"time"
)

// Client executes osqueryi according to its parameters.
type Client struct {
	BinPath string
	Timeout time.Duration
}

// NewClient returns a client with default values.
func NewClient() *Client {
	return &Client{BinPath: "osqueryi", Timeout: 10 * time.Second}
}

// Run executes osqueri with the given query and return its result.
func (osq *Client) Run(ctx context.Context, query string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, osq.Timeout)
	defer cancel()

	args := []string{"--", query}
	cmd := exec.CommandContext(ctx, osq.BinPath, args...)

	out, err := cmd.Output()
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", errors.New("timeout exceeded")
		}

		// Handle osquery failures (e.g. invalid query syntax)
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			return "", fmt.Errorf(
				"query failed: %s",
				bytes.TrimSpace(exitErr.Stderr),
			)
		}

		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("osqueryi binary not found: %q", osq.BinPath)
		}

		return "", err
	}

	return string(out), nil
}
