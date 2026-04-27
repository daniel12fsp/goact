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
 pgrep -af "my_bar|cmd/bar|go run .*cmd/bar|go-build.*bar" | awk '{print $1}' | xargs kill -9

 pkill -f "/go-build/.*"
```

`go build ./...

1. `golangci-lint run`
2. `go clean -testcache`
3. `go test -race -timeout 3m ./...`
4. `go build cmd/bar/main.go `
