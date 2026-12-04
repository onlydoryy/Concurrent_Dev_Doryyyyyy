---
layout: default
title: "Mutex | Lab documentation"
permalink: /labs/mutex/documentation/
---

# Mutex Documentation

## Source

[mutex.go](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/mutex/mutex.go)

## How it works

Ten workers share an integer and the same `sync.Mutex`. Every worker locks around the whole increment, then unlocks before the next iteration. The wait group keeps `main` from reading the final value until every worker has finished.

## Verify

The final line should be `10000`, from ten workers doing 1,000 increments each.

[Run instructions](README.md)
