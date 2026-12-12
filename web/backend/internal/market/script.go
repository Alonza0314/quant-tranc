package market

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// runScript runs an embedded Python script as `python -I - args...` with the
// script on stdin, and decodes the single JSON object it prints into out.
func runScript(ctx context.Context, python string, script []byte, out any, args ...string) error {
	cmd := exec.CommandContext(ctx, python, append([]string{"-I", "-"}, args...)...)
	cmd.Stdin = bytes.NewReader(script)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("script timed out: %w", ctx.Err())
		}
		return fmt.Errorf("script failed: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	if err := json.Unmarshal(stdout.Bytes(), out); err != nil {
		return fmt.Errorf("script printed invalid JSON: %w", err)
	}
	return nil
}

func checkPython(python string) error {
	_, err := exec.LookPath(python)
	return err
}
