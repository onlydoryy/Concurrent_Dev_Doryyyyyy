---
layout: default
title: "Mutex | Run instructions"
permalink: /labs/mutex/
---

# Mutex Exercise

## Overview

This exercise demonstrates how a mutex protects shared data when multiple goroutines access the same variable. Ten goroutines each increment a shared counter 1,000 times.

## Requirements

- Go **1.27.1** or later, matching the version declared in the parent `go.mod`.

## How to Run

Open a terminal in the `Essential labs` directory and run:

```bash
go run ./mutex
```

Alternatively, open a terminal in this folder and run:

```bash
go run .
```

## Expected Output

The program prints the goroutine numbers and then the final counter value:

```text
10000
```

The launch loop prints the worker IDs in order.

## Implementation Notes

- A shared `int64` variable stores the counter.
- A `sync.Mutex` ensures only one goroutine increments the counter at a time.
- A `sync.WaitGroup` waits for all ten goroutines to finish.

## Documentation and GitHub

- [Lab documentation](DOCUMENTATION.md)
- [Concurrent Development GitHub repository](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy)
