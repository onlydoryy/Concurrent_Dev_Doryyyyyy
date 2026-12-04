// Dorian Nowacki (C00288613)
// Copyright (c) 2026 Dorian Nowacki (student contributions)
// Completed from the Producer–Consumer course starter.

#include "Event.h"
#include "SafeBuffer.h"

#include <memory>
#include <thread>

using EventBuffer = SafeBuffer<std::shared_ptr<Event>>;

void producer(EventBuffer& buffer, int eventCount) {
    for (int id = 0; id < eventCount; ++id) {
        buffer.put(std::make_shared<Event>(id));
    }
}

void consumer(EventBuffer& buffer, int eventCount) {
    for (int count = 0; count < eventCount; ++count) {
        buffer.get()->consume();
    }
}

int main() {
    constexpr unsigned int capacity = 20;
    constexpr int eventCount = 100;
    EventBuffer buffer(capacity);

    // Both threads use the same buffer and agree on how many events to process.
    std::thread producerThread([&] { producer(buffer, eventCount); });
    std::thread consumerThread([&] { consumer(buffer, eventCount); });

    producerThread.join();
    consumerThread.join();
}
