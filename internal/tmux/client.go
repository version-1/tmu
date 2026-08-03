package tmux

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Executor is the tmux control-mode boundary used by the application.
type Executor interface {
	Execute(ctx context.Context, args ...string) ([]string, error)
}

type Client struct {
	Binary string
}

func NewClient() *Client {
	return &Client{Binary: "tmux"}
}

func (c *Client) Execute(ctx context.Context, args ...string) ([]string, error) {
	binary := c.Binary
	if binary == "" {
		binary = "tmux"
	}
	commandArgs := append([]string{"-C"}, args...)
	cmd := exec.CommandContext(ctx, binary, commandArgs...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if _, protocolErr := parseControlOutput(stdout.String()); protocolErr != nil {
			return nil, protocolErr
		}
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("tmux control command failed: %s", message)
	}

	lines, err := parseControlOutput(stdout.String())
	if err != nil {
		return nil, err
	}
	return lines, nil
}

func parseControlOutput(output string) ([]string, error) {
	var result []string
	var block []string
	inBlock := false
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "%begin "):
			inBlock = true
			block = nil
		case strings.HasPrefix(line, "%end "):
			result = append(result, block...)
			inBlock = false
		case strings.HasPrefix(line, "%error "):
			message := strings.Join(block, "\n")
			if message == "" {
				message = "tmux rejected the control-mode command"
			}
			return nil, errors.New(message)
		case inBlock:
			block = append(block, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read tmux control output: %w", err)
	}
	return result, nil
}
