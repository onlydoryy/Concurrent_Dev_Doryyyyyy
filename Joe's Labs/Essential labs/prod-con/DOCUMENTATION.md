# Producer–Consumer Documentation

## Source

[main.cpp](main.cpp), [Event.h](Event.h), [SafeBuffer.h](SafeBuffer.h), [Semaphore.h](Semaphore.h) and [Semaphore.cpp](Semaphore.cpp)

## How it works

The bounded FIFO queue starts with 20 space permits and zero ready permits. The producer waits for space, pushes under the queue mutex, and signals that an item is ready. The consumer waits for an item, pops it under the mutex, and returns a space permit. Both semaphore waits happen outside the queue mutex.

## Verify

The C++ program should print `Consumed event 0` through `Consumed event 99` in order and exit.
