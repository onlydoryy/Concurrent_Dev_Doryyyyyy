// Dorian Nowacki (C00288613)
// Copyright (c) 2026 Dorian Nowacki (student contributions)
// Completed from the Producer–Consumer course starter.

// CLASSMATES I WORKED WITH:
// Sean McGrath

#include "Event.h"
#include "SafeBuffer.h"

#include <memory>
#include <thread>

using EventBuffer = SafeBuffer<std::shared_ptr<Event>>;

// producer creates numbered events and puts them into the shared buffer.
void producer(EventBuffer& buffer, int eventCount) {
    for (int id = 0; id < eventCount; ++id) {
        buffer.put(std::make_shared<Event>(id));
    }
}

// consumer reads the requested number of events from the buffer in FIFO order.
void consumer(EventBuffer& buffer, int eventCount) {
    for (int count = 0; count < eventCount; ++count) {
        buffer.get()->consume();
    }
}

// main creates the buffer, starts the two workers, and joins both threads.
int main() {
    constexpr unsigned int capacity = 20;
    constexpr int eventCount = 100;
    EventBuffer buffer(capacity);

    // Both threads use the same buffer and agree on how many events to process.
    std::thread producerThread([&] { producer(buffer, eventCount); });
    // The consumer pulls the same number of events that the producer creates.
    std::thread consumerThread([&] { consumer(buffer, eventCount); });

    producerThread.join();
    consumerThread.join();
}
