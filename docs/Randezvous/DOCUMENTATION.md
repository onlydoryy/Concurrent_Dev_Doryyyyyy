---
layout: default
title: "Rendezvous | Lab documentation"
permalink: /labs/randezvous/documentation/
---

# Rendezvous Documentation

## Source

[rendezvous.go](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/Randezvous/rendezvous.go)

## How it works

Workers print Part A and send an arrival on `aArrived`. Each then waits on `bArrived`. The main goroutine receives all five arrivals before sending five release signals. Each worker prints Part B after its release.

## Verify

Expect five messages for Part A followed by five for Part B. Random delays may change the worker order within each part.

[Run instructions](README.md)
