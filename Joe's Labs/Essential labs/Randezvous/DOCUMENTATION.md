# Rendezvous Documentation

## Source

[rendezvous.go](rendezvous.go)

## How it works

Workers print Part A and send an arrival on `aArrived`. Each then waits on `bArrived`. The main goroutine receives all five arrivals before sending five release signals. Each worker prints Part B after its release.

## Verify

Expect five messages for Part A followed by five for Part B. Random delays may change the worker order within each part.
