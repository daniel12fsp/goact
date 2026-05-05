```bash
grab -g='!*_test*'
./llama-server \
 -m ./models/qwen3.5-27b/Qwen3.5-27B-UD-Q4_K_XL.gguf \
 -ngl 0 -c 8192 -t 12 \
 --host 0.0.0.0 --port 8080 \
 --temp 0.1 --top-p 0.9 --top-k 40 \
 --ctx-size 8192 \
 --jinja

./llama-server \
 -m ./models/qwen3.5-27b/Qwen3.5-27B-UD-Q4_K_XL.gguf \
 -ngl 0 \
 -c 24576 -t 12 \
 --host 0.0.0.0 --port 8080 \
 --temp 0.1 --top-p 0.9 --top-k 40 \
 --ctx-size 24576 \
 --jinja \
 --mlock # Locks model in RAM (prevents swap thrashing)

go run ./cmd/bar
Or build + run:
go build -o mybar ./cmd/bar && ./mybar
 pgrep -af "ui_toolkit|cmd/bar|go run .*cmd/bar|go-build.*bar" | awk '{print $1}' | xargs kill -9

 pkill -f "/go-build/.*"

 ❯ xwininfo -root -tree | grep -E "ui_toolkit|0x[0-9a-f]+ .*30\\+"
     0x3000001 "ui_toolkit": ("ui_toolkit" "UIToolkit")  1920x30+2560+1050  +2560+1050
     0x2e00001 "ui_toolkit": ("ui_toolkit" "UIToolkit")  2560x30+0+1050  +0+1050
        0x4e00003 "bash - ui_toolkit - Visual Studio Code": ("code" "Code")  2560x1048+0+0  +0+0

ui_toolkit on  master [$!?] via 🐹 v1.26.2 via 🐍 v3.13.7 (home) on ☁️  my
❯ xprop -id 0x2e00001 WM_CLASS _NET_WM_WINDOW_TYPE _NET_WM_STATE
WM_CLASS(STRING) = "ui_toolkit", "UIToolkit"
_NET_WM_WINDOW_TYPE(ATOM) = _NET_WM_WINDOW_TYPE_DOCK
_NET_WM_STATE(ATOM) = _NET_WM_STATE_STICKY, _NET_WM_STATE_SKIP_TASKBAR, _NET_WM_STATE_SKIP_PAGER, _NET_WM_STATE_ABOVE

ui_toolkit on  master [$!?] via 🐹 v1.26.2 via 🐍 v3.13.7 (home) on ☁️  my
❯ xprop -id 0x2e00001 WM_CLASS _NET_WM_WINDOW_TYPE _NET_WM_STATE^C

ui_toolkit on  master [$!?] via 🐹 v1.26.2 via 🐍 v3.13.7 (home) on ☁️  my
❯ xprop -id 0x3000001 WM_CLASS _NET_WM_WINDOW_TYPE _NET_WM_STATE
```

`go build ./...

1. `golangci-lint run`
2. `go clean -testcache`
3. `go test -race -timeout 3m ./...`
4. `go build cmd/bar/main.go `

### Dedup usage

```bash
  # Unique log lines by hash
  go run . 2>&1 | jq -s 'unique_by(.hash)'
cat /tmp/ui_toolkit.log | jq -cs 'unique_by(.hash)'
  # Find duplicates
  go run . 2>&1 | jq -r '.hash' | sort | uniq -c | sort -rn
```

```bash
a1823913767cd198221889ba0b030df4e46c2229 traybar solid version
```
