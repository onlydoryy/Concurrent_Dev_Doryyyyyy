# Mutex Documentation

## Source

[mutex.go](mutex.go)

## How it works

Ten workers share an integer and the same `sync.Mutex`. Every worker locks around the whole increment, then unlocks before the next iteration. The wait group keeps `main` from reading the final value until every worker has finished.

## Verify

The final line should be `10000`, from ten workers doing 1,000 increments each.
