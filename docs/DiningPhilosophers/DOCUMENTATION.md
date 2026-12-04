---
layout: default
title: "Dining Philosophers | Lab documentation"
permalink: /labs/diningphilosophers/documentation/
---

# Dining Philosophers Documentation

## Source

[dinPhil(1).go](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/DiningPhilosophers/dinPhil%281%29.go)

## How it works

Each fork is a channel with capacity one. A philosopher sends a token to take a fork and receives its token to put it back. Philosopher 4 takes fork 0 before fork 4, so all five acquire their forks in increasing numeric order. That breaks circular wait. A wait group waits for all philosophers to finish.

## Verify

Expect 25 eating messages, five per philosopher. The final line says `All philosophers have finished eating.`

[Run instructions](README.md)
