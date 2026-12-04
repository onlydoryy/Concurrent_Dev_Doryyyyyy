---
layout: default
title: "Producer–Consumer | Lab documentation"
permalink: /labs/prod-con/documentation/
---

# Producer–Consumer Documentation

## Source

[main.cpp](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/prod-con/main.cpp), [Event.h](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/prod-con/Event.h), [SafeBuffer.h](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/prod-con/SafeBuffer.h), [Semaphore.h](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/prod-con/Semaphore.h) and [Semaphore.cpp](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/prod-con/Semaphore.cpp)

## How it works

The bounded FIFO queue starts with 20 space permits and zero ready permits. The producer waits for space, pushes under the queue mutex, and signals that an item is ready. The consumer waits for an item, pops it under the mutex, and returns a space permit. Both semaphore waits happen outside the queue mutex.

## Verify

The C++ program should print `Consumed event 0` through `Consumed event 99` in order and exit.

[Run instructions](README.md)
