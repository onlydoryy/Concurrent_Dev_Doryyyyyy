---
layout: default
title: "Producer–Consumer | Run instructions"
permalink: /labs/prod-con/
---

# Producer–Consumer

Dorian Nowacki (C00288613)

This C++11 version uses the course semaphore to coordinate a bounded FIFO buffer. The producer creates 100 numbered events. The consumer processes them in order, and up to 20 events can wait in the buffer.

## Build and run

From this folder, build with a C++11 compiler with thread support.

```bash
g++ -std=c++11 -Wall -Wextra -Wpedantic -pthread main.cpp Semaphore.cpp -o prod-con
```

Run `./prod-con` in Linux or MSYS2, or `.\prod-con.exe` in Windows PowerShell.

See [COPYING](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy/blob/main/Joe%27s%20Labs/Essential%20labs/prod-con/COPYING) and the source notices for the applicable GPL terms.

## Documentation and GitHub

- [Lab documentation](DOCUMENTATION.md)
- [Concurrent Development GitHub repository](https://github.com/onlydoryy/Concurrent_Dev_Doryyyyyy)
