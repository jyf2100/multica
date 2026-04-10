package daemon

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func durationFromEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid duration %q: %w", key, value, err)
	}
	return d, nil
}

func intFromEnv(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid integer %q: %w", key, value, err)
	}
	return n, nil
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// agentReachableServerBaseURL rewrites localhost URLs to IPv4 loopback so
// sandboxed agent processes do not resolve localhost to ::1 and hit IPv6-
// specific loopback restrictions. Remote hosts and explicit IPs are left as-is.
func agentReachableServerBaseURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return raw
	}

	host := u.Hostname()
	if host != "localhost" && host != "::1" && host != "[::1]" {
		return raw
	}

	if port := u.Port(); port != "" {
		u.Host = net.JoinHostPort("127.0.0.1", port)
	} else {
		u.Host = "127.0.0.1"
	}

	return u.String()
}

func maybeAddShellIsolationEnv(env map[string]string, provider, rootDir string) error {
	if provider != "codex" {
		return nil
	}

	shellDotDir := rootDir + "/shell-dotdir"
	if err := os.MkdirAll(shellDotDir, 0o755); err != nil {
		return fmt.Errorf("create shell-dotdir: %w", err)
	}

	// Point zsh startup files at an empty per-task directory so sandboxed
	// exec_command calls do not source the user's ~/.zshrc and emit unrelated
	// stderr noise from local tooling like RVM.
	env["ZDOTDIR"] = shellDotDir
	return nil
}
