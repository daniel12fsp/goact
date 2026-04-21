grab -g="_.{ts,tsx}" -g="\!_.spec.{ts,tsx}"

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
