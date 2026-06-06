package core

import (
	"fmt"
	"strconv"
	"strings"

	"toolkit/ferror"
)

// nextArg returns the next argument after the current index, advancing i by 1.
// Returns an error if there is no next argument.
func nextArg(args []string, i *int) (string, error) {
	idx := *i + 1
	if idx >= len(args) {
		return "", ferror.Sentinel("core", "nextArg", "no next arg")
	}
	*i = idx
	return args[idx], nil
}

// SupportedCLIFlag names (without "--" prefix) that the command contract accepts.
var SupportedCLIFlags = map[string]bool{
	"headless":    true,
	"snapshot":    true,
	"diagnostics": true,
	"width":       true,
	"height":      true,
	"fps":         true,
}

// CLIOverrides holds parsed CLI flag values that may be applied to a LaunchConfig.
// Zero values mean "not supplied" — the caller should keep the existing config.
type CLIOverrides struct {
	Headless    bool
	Snapshot    bool
	Diagnostics bool
	Width       string // empty means no override; must be parsable as size expr
	Height      string // empty means no override; must be parsable as size expr
	FPS         int    // 0 means no override; must be > 0 when supplied
}

// ParseCLIArgs validates and parses supported CLI flags from a slice of
// raw argument strings (e.g. os.Args[1:]). It rejects unknown flags and
// the explicitly unsupported --duration flag.
//
// Supported flags: --headless, --snapshot, --diagnostics,
// --width=<expr>, --height=<expr>, --fps=<n>.
func ParseCLIArgs(args []string) (CLIOverrides, error) {
	var o CLIOverrides
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "--") {
			return o, ferror.Errorf("core", "ParseCLIArgs", fmt.Sprintf("arg=%q", arg), nil)
		}
		name, val, hasExplicitVal := strings.Cut(arg, "=")
		flagName := strings.TrimPrefix(name, "--")

		if !SupportedCLIFlags[flagName] {
			return o, ferror.Errorf("core", "ParseCLIArgs", fmt.Sprintf("flag=%q", name), nil)
		}

		switch flagName {
		case "headless":
			if hasExplicitVal {
				return o, ferror.Errorf("core", "ParseCLIArgs", "flag=headless hasValue", nil)
			}
			o.Headless = true
		case "snapshot":
			if hasExplicitVal {
				return o, ferror.Errorf("core", "ParseCLIArgs", "flag=snapshot hasValue", nil)
			}
			o.Snapshot = true
		case "diagnostics":
			if hasExplicitVal {
				return o, ferror.Errorf("core", "ParseCLIArgs", "flag=diagnostics hasValue", nil)
			}
			o.Diagnostics = true
		case "width":
			v, err := resolveFlagValue(flagName, val, hasExplicitVal, args, &i)
			if err != nil {
				return o, err
			}
			o.Width = v
		case "height":
			v, err := resolveFlagValue(flagName, val, hasExplicitVal, args, &i)
			if err != nil {
				return o, err
			}
			o.Height = v
		case "fps":
			v, err := resolveFlagValue(flagName, val, hasExplicitVal, args, &i)
			if err != nil {
				return o, err
			}
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				return o, ferror.Errorf("core", "ParseCLIArgs", fmt.Sprintf("fps=%q", v), nil)
			}
			if n <= 0 {
				return o, ferror.Errorf("core", "ParseCLIArgs", fmt.Sprintf("fps=%d", n), nil)
			}
			o.FPS = n
		}
	}
	return o, nil
}

func resolveFlagValue(flagName, val string, hasExplicitVal bool, args []string, i *int) (string, error) {
	if !hasExplicitVal {
		var err error
		val, err = nextArg(args, i)
		if err != nil {
			return "", ferror.Errorf("core", "ParseCLIArgs", fmt.Sprintf("flag=%s missingValue", flagName), nil)
		}
	}
	if strings.TrimSpace(val) == "" {
		return "", ferror.Errorf("core", "ParseCLIArgs", fmt.Sprintf("flag=%s emptyValue", flagName), nil)
	}
	return val, nil
}

// ApplyCLIOverrides returns a LaunchConfig with CLI overrides applied.
// The original config is not modified. Width and height overrides are
// set as size expressions for the correct axis.
func (c LaunchConfig) ApplyCLIOverrides(o CLIOverrides) LaunchConfig {
	out := c

	if o.Headless {
		out.Mode = ModeHeadless
	}
	if o.Snapshot {
		out.Snapshot = true
	}
	if o.Diagnostics {
		out.DiagnosticsEnabled = true
	}
	if o.FPS > 0 {
		out.TargetFPS = o.FPS
	}
	if o.Width != "" {
		out.Width = ParseSizeExpr(o.Width, AxisWidth)
	}
	if o.Height != "" {
		out.Height = ParseSizeExpr(o.Height, AxisHeight)
	}
	return out
}

// ResolveLaunchSizes is a convenience function for resolving both width and
// height of a LaunchConfig in one call. It returns the resolved pixel values
// for width and height, or an error if either expression cannot resolve.
//
// baseWidth and baseHeight are used as the base size for percentage expressions.
// Pass the display/work-area size for X11 mode or the virtual display size for
// headless mode.
func (c LaunchConfig) ResolveLaunchSizes(baseWidth, baseHeight int) (widthPx, heightPx int, err error) {
	w, err := c.Width.Resolve(baseWidth)
	if err != nil {
		return 0, 0, ferror.ErrorfWith("core", "ResolveLaunchSizes", err, "baseWidth=%d", baseWidth)
	}
	h, err := c.Height.Resolve(baseHeight)
	if err != nil {
		return 0, 0, ferror.ErrorfWith("core", "ResolveLaunchSizes", err, "baseHeight=%d", baseHeight)
	}
	return w, h, nil
}
