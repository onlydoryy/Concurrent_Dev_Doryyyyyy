# Semaphore Documentation

## Source

[semaphore.go](semaphore.go)

## How it works

The channel has five slots. `Acquire` sends a token and blocks when all slots are occupied. `Release` receives a token and frees a slot. Workers defer `Release` after acquiring a slot, so a slot is freed before the worker signals completion to the wait group.

## Verify

Expect one task line for each ID from 0 to 19. The order can vary and at most five tasks can hold a slot at once.
