---
layout: default
title: "Rendezvous | Run instructions"
permalink: /labs/randezvous/
---

# Rendezvous Exercise

## Overview

This exercise explores the rendezvous synchronisation pattern, where concurrent tasks must reach a synchronisation point before proceeding. Five goroutines perform **Part A** and then wait on a channel before attempting **Part B**.

## Requirements

- Go **1.27.1** or later, matching the version declared in the parent `go.mod`.

## How to Run

Open a terminal in the `Essential labs` directory and run:

```bash
go run ./Randezvous
```

Alternatively, open a terminal in this folder and run:

```bash
go run .
```

## Expected Behaviour

Each of the five goroutines prints Part A, sends an arrival signal on `aArrived`, and waits on `bArrived`. After receiving all five arrival signals, the main goroutine sends one release signal per worker. All five Part A messages therefore appear before any Part B message.

## Implementation Notes

- Goroutines represent the concurrent tasks.
- Unbuffered channels are used for synchronisation.
- A `sync.WaitGroup` waits for all five goroutines to finish.

## Documentation and GitHub

- [Lab documentation](DOCUMENTATION.md)
- [Concurrent Development GitHub repository](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy)
