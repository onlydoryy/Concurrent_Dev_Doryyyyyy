# Barrier Documentation

## Source

[barrier(2).go](barrier%282%29.go)

## How it works

Each worker prints Part A and increments the arrival count under `countlock`. The last arrival puts a token in the barrier channel. Every worker receives and returns the token before printing Part B. The barrier opens once for the configured group.

## Verify

All ten Part A lines should come before the ten Part B lines. Each worker ID should appear once in each part.
