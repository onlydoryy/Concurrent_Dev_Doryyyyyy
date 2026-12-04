# Barrier Struct Documentation

## Source

[barrierStruct.go](barrierStruct.go)

## How it works

The struct stores the channel, mutex, arrival count and total. Workers share a pointer so they use the same mutex. They record arrival under the mutex and wait outside it. The last worker closes the channel, which releases every receiver. This is a one-use barrier.

## Verify

All five Part A lines should appear before any Part B line.
