# Collatz Conjecture Documentation

## Source

[sem-ex.go](sem-ex.go)

## How it works

The weighted semaphore uses `GOMAXPROCS` as its worker limit. The launcher acquires one permit before starting a worker. Worker `i` computes the step count for `i + 1` and stores it in `out[i]`. Acquiring all permits at the end waits for every worker before printing the slice.

## Verify

Expect 64 integers. Inputs 1, 2 and 27 take 0, 1 and 111 steps respectively.
