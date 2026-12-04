---
layout: default
title: "Barrier | Lab documentation"
permalink: /labs/barrier/documentation/
---

# Barrier Documentation

## Source

[barrier(2).go](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/Barrier/barrier%282%29.go)

## How it works

Each worker prints Part A and increments the arrival count under `countlock`. The last arrival puts a token in the barrier channel. Every worker receives and returns the token before printing Part B. The barrier opens once for the configured group.

## Verify

All ten Part A lines should come before the ten Part B lines. Each worker ID should appear once in each part.

[Run instructions](README.md)
