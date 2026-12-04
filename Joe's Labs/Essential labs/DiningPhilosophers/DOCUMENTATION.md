# Dining Philosophers Documentation

## Source

[dinPhil(1).go](dinPhil%281%29.go)

## How it works

Each fork is a channel with capacity one. A philosopher sends a token to take a fork and receives its token to put it back. Philosopher 4 takes fork 0 before fork 4, so all five acquire their forks in increasing numeric order. That breaks circular wait. A wait group waits for all philosophers to finish.

## Verify

Expect 25 eating messages, five per philosopher. The final line says `All philosophers have finished eating.`
