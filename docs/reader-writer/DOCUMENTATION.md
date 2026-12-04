---
layout: default
title: "Readers–Writers | Lab documentation"
permalink: /labs/reader-writer/documentation/
---

# Readers–Writers Documentation

## Source

[reader-writer.go](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/reader-writer/reader-writer.go)

## How it works

`rMutex` protects the active-reader count. The first reader takes `wMutex` for the group, and the last reader releases it. Readers release `rMutex` before reading, so several can read together. Writers take `wMutex` before each update and hold it for the whole write. A steady stream of readers can delay a writer in this reader-preference design.

## Verify

Expect five read lines and three updates, ending with `Final value: 3`. A count above one in a read line shows that readers overlapped.

[Run instructions](README.md)
