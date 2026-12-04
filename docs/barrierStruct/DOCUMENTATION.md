---
layout: default
title: "Barrier Struct | Lab documentation"
permalink: /labs/barrierstruct/documentation/
---

# Barrier Struct Documentation

## Source

[barrierStruct.go](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/barrierStruct/barrierStruct.go)

## How it works

The struct stores the channel, mutex, arrival count and total. Workers share a pointer so they use the same mutex. They record arrival under the mutex and wait outside it. The last worker closes the channel, which releases every receiver. This is a one-use barrier.

## Verify

All five Part A lines should appear before any Part B line.

[Run instructions](README.md)
