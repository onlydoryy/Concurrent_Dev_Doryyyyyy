# Signalling Documentation

## Source

[signalling.go](signalling.go)

## How it works

Worker One prints Part A and sends on an unbuffered channel. Worker Two prints its Part A after a short delay, then receives the signal. Both workers must reach the channel operation before either moves on to Part B.

## Verify

Both Part A lines should appear before either Part B line. Either worker can print Part B first.
