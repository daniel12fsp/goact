Define contracts in core.
Inject platform implementations.
Keep rendering separate.
Use plugins for extension.
Use adapters for platform behavior.
Use headless packages for reusable logic.
Test through fake adapters.
Deterministic tests
60 FPS minimum
16.67 ms total frame time
UI cost under 1–2 ms
No unnecessary UI work every frame
Type safe
project in go
Go idioms and standards
Quality gate: any command/process must exit 0 to pass.
no add //nolint:\* and never changes .golangci.yml
Before any agent finishes, run ./verify.sh.
The task is only passed when ./verify.sh reports success and exits 0.
Any error/failure from ./verify.sh must be fixed, then ./verify.sh rerun until it exits 0 before finishing.
