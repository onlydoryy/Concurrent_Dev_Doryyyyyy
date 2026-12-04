# Atomic Operations Documentation

## Source

[atomic.go](atomic.go)

## How it works

Ten goroutines share one `atomic.Int64`. Each worker calls `Add(1)` 1,000 times. The increment is atomic, so concurrent updates cannot overwrite one another. Each worker calls `wg.Done()` when finished. `main` waits before reading the result with `Load()`.

## Verify

The final line should be `10000`. The launch loop prints the worker IDs in order, while the workers themselves may run in any order.
