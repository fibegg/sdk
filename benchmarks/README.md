# Benchmark baselines

Run representative allocation and latency benchmarks with:

```sh
go test -run '^$' -bench . -benchmem ./fibe ./internal/mcpserver ./internal/localconversations
```

Record baseline results on your target machine before performance work and
compare changes with `benchstat`. Only keep optimizations that leave all
contract fixtures identical. Streaming upload and download memory must stay
bounded by chunk size, and pipeline concurrency is independently capped at
eight.

An initial reference baseline is recorded in
[`baseline-darwin-arm64.md`](baseline-darwin-arm64.md).
