---
layout: default
title: "Signalling | Lab documentation"
permalink: /labs/signalling/documentation/
---

# Signalling Documentation

## Source

[signalling.go](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/signalling/signalling.go)

## How it works

Worker One prints Part A and sends on an unbuffered channel. Worker Two prints its Part A after a short delay, then receives the signal. Both workers must reach the channel operation before either moves on to Part B.

## Verify

Both Part A lines should appear before either Part B line. Either worker can print Part B first.

[Run instructions](README.md)
