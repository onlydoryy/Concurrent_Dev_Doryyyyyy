---
layout: default
title: "Reusable Barrier | Lab documentation"
permalink: /labs/barrier2/documentation/
---

# Reusable Barrier Documentation

## Source

[barrier2.go](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/barrier2/barrier2.go)

## How it works

Each gate is a buffered channel with room for one token. The last arrival removes the departure token and opens the arrival gate. Workers pass the arrival token and atomically decrement the count. The last departure empties the arrival gate and opens the departure gate, resetting the barrier for reuse.

## Verify

Each of the three rounds has ten Part A lines before that round’s first Part B line. Lines from different rounds may interleave.

[Run instructions](README.md)
