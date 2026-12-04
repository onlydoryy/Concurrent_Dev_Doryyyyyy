---
layout: default
title: "Atomic Operations | Lab documentation"
permalink: /labs/atomic/documentation/
---

# Atomic Operations Documentation

## Source

[atomic.go](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/atomic/atomic.go)

## How it works

Ten goroutines share one `atomic.Int64`. Each worker calls `Add(1)` 1,000 times. The increment is atomic, so concurrent updates cannot overwrite one another. Each worker calls `wg.Done()` when finished. `main` waits before reading the result with `Load()`.

## Verify

The final line should be `10000`. The launch loop prints the worker IDs in order, while the workers themselves may run in any order.

[Run instructions](README.md)
