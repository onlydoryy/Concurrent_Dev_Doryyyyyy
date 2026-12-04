---
layout: default
title: "Barrier | Run instructions"
permalink: /labs/barrier/
---

# Barrier Exercise

## Overview

This exercise demonstrates how to coordinate multiple goroutines using a barrier. Ten goroutines complete **Part A** before any of them proceed to **Part B**. A mutex protects the shared counter, while a channel is used to release the waiting goroutines.

## Requirements

- Go **1.27.1** or later, matching the version declared in the parent `go.mod`.

## How to Run

Open a terminal in the `Essential labs` directory and run:

```bash
go run ./Barrier
```

Alternatively, open a terminal in this folder and run:

```bash
go run .
```

## Expected Behaviour

The program starts ten goroutines. The output should show all ten `Part A` messages before the `PartB` messages begin. The order of goroutine numbers may vary because goroutines execute concurrently.

## Implementation Notes

- A `sync.Mutex` protects access to the shared counter.
- The last goroutine to arrive puts a token on the channel. Each goroutine passes the token on before starting Part B.
- A `sync.WaitGroup` keeps the main function running until all goroutines finish.

## Documentation and GitHub

- [Lab documentation](DOCUMENTATION.md)
- [Concurrent Development GitHub repository](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy)
