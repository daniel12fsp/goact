// Command sample starts the sample application.
//
// Default launch size: 640px width x 480px height.
// By default, uses the X11 platform driver when a display is available.
// Use --headless for headless execution, --snapshot for deterministic PNG output.
//
// Supported CLI flags:
//   --headless        run without a display
//   --snapshot        capture deterministic PNG (requires --headless)
//   --diagnostics     emit frame metrics to stdout
//   --width=<expr>    override default width
//   --height=<expr>   override default height
//   --fps=<n>         override target frame rate
//
// This is a command-directory package; all files are package main.
// Reusable sample logic lives in toolkit/apps/sample/app.
package main
