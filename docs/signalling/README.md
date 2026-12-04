---
layout: default
title: "Signalling | Run instructions"
permalink: /labs/signalling/
---

# Signalling Exercise

## Overview

This exercise demonstrates basic synchronisation between two goroutines using an unbuffered channel. One goroutine signals that **Part A** is complete, while the second goroutine waits for that signal before continuing.

## Requirements

- Go **1.27.1** or later, matching the version declared in the parent `go.mod`.

## How to Run

Open a terminal in the `Essential labs` directory and run:

```bash
go run ./signalling
```

Alternatively, open a terminal in this folder and run:

```bash
go run .
```

## Expected Output

Both Part A messages appear before either Part B message. The two Part B messages can appear in either order. One possible run is:

```text
StuffOne - Part A
StuffTwo - Part A
StuffTwo - PartB
StuffOne - PartB
```

The second goroutine sleeps for five seconds, prints its Part A message, and then receives the signal from the first goroutine.

## Implementation Notes

- Two goroutines perform separate tasks.
- An unbuffered channel passes a synchronisation signal between them.
- A `sync.WaitGroup` waits for both goroutines to finish.

## Documentation and GitHub

- [Lab documentation](DOCUMENTATION.md)
- [Concurrent Development GitHub repository](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy)
