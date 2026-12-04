# Reusable Barrier Documentation

## Source

[barrier2.go](barrier2.go)

## How it works

Each gate is a buffered channel with room for one token. The last arrival removes the departure token and opens the arrival gate. Workers pass the arrival token and atomically decrement the count. The last departure empties the arrival gate and opens the departure gate, resetting the barrier for reuse.

## Verify

Each of the three rounds has ten Part A lines before that round’s first Part B line. Lines from different rounds may interleave.
