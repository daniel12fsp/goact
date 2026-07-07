package framework

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"toolkit/core"
	"toolkit/ferror"
)

const (
	goactOptionsEnv = "GOACT_OPTIONS"
	validOptions    = "--diagnostic, --headless, --snapshot[=path], --fps=N"
)

var errInvalidGOACTOptions = errors.New("invalid GOACT_OPTIONS")

func optsFromEnv() (LaunchOpts, error) {
	raw := os.Getenv(goactOptionsEnv)
	if strings.TrimSpace(raw) == "" {
		return LaunchOpts{}, nil
	}
	tokens, err := splitOptionString(raw)
	if err != nil {
		return LaunchOpts{}, ferror.ErrorfWith("framework", "launch config", err, "%s=%q", goactOptionsEnv, raw)
	}
	return parseLaunchOptions(tokens)
}

func parseLaunchOptions(tokens []string) (LaunchOpts, error) {
	var opts LaunchOpts
	for _, token := range tokens {
		switch {
		case token == "--diagnostic":
			opts.Diagnostics = true
		case token == "--headless":
			opts.Mode = string(core.ModeHeadless)
		case token == "--snapshot":
			opts.Snapshot = "snapshot.png"
		case strings.HasPrefix(token, "--snapshot="):
			path := strings.TrimPrefix(token, "--snapshot=")
			if path == "" {
				return LaunchOpts{}, invalidOption(token)
			}
			opts.Snapshot = path
		case strings.HasPrefix(token, "--fps="):
			value := strings.TrimPrefix(token, "--fps=")
			fps, err := strconv.Atoi(value)
			if err != nil || fps <= 0 {
				return LaunchOpts{}, invalidOption(token)
			}
			opts.FPS = fps
		default:
			return LaunchOpts{}, invalidOption(token)
		}
	}
	return opts, nil
}

func invalidOption(token string) error {
	return ferror.ErrorfWith("framework", "launch config", errInvalidGOACTOptions,
		"invalid %s token %q; valid: %s", goactOptionsEnv, token, validOptions)
}

func splitOptionString(s string) ([]string, error) {
	var tokens []string
	var b strings.Builder
	var quote rune
	escaped := false
	inToken := false

	flush := func() {
		if inToken {
			tokens = append(tokens, b.String())
			b.Reset()
			inToken = false
		}
	}

	for _, r := range s {
		if escaped {
			b.WriteRune(r)
			inToken = true
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			inToken = true
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
				inToken = true
				continue
			}
			b.WriteRune(r)
			inToken = true
			continue
		}
		switch r {
		case '\'', '"':
			quote = r
			inToken = true
		case ' ', '\t', '\n', '\r':
			flush()
		default:
			b.WriteRune(r)
			inToken = true
		}
	}
	if escaped {
		return nil, ferror.ErrorfWith("framework", "launch config", errInvalidGOACTOptions, "trailing escape in %s", goactOptionsEnv)
	}
	if quote != 0 {
		return nil, ferror.ErrorfWith("framework", "launch config", errInvalidGOACTOptions, "unterminated quote in %s", goactOptionsEnv)
	}
	flush()
	return tokens, nil
}
