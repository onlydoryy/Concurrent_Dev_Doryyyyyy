/* SafeBuffer.h --- 
 * 
 * Filename: SafeBuffer.h
 * Description: 
 * Author: Joseph
 * Maintainer: 
 * Created: Tue Jan  8 12:30:23 2019 (+0000)
 * Version: 
 * Package-Requires: ()
 * Last-Updated: Tue Jan  8 12:30:25 2019 (+0000)
 *           By: Joseph
 *     Update #: 1
 * URL: 
 * Doc URL: 
 * Keywords: 
 * Compatibility: 
 * 
 */

/* Commentary: 
 * 
 * 
 * 
 */

/* Change Log:
 * 
 * 
 */

/* This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or (at
 * your option) any later version.
 * 
 * This program is distributed in the hope that it will be useful, but
 * WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the GNU
 * General Public License for more details.
 * 
 * You should have received a copy of the GNU General Public License
 * along with GNU Emacs.  If not, see <http://www.gnu.org/licenses/>.
 */

/* Completed by Dorian Nowacki (C00288613). */

#ifndef SAFE_BUFFER_H
#define SAFE_BUFFER_H

#include "Semaphore.h"

#include <mutex>
#include <queue>
#include <stdexcept>
#include <type_traits>
#include <utility>

template<typename T>
class SafeBuffer {
public:
    // SafeBuffer starts with capacity available slots and zero ready items.
    explicit SafeBuffer(unsigned int capacity) : spaces_(capacity), ready_(0) {
        if (capacity == 0) {
            throw std::invalid_argument("buffer capacity must be positive");
        }
    }

    // put waits for space, adds the item to the queue, and signals the consumer.
    void put(T item) {
        // Wait for space outside the queue lock so the consumer can free a slot.
        spaces_.Wait();
        try {
            std::lock_guard<std::mutex> lock(mutex_);
            items_.push(std::move(item));
        } catch (...) {
            spaces_.Signal();
            throw;
        }
        ready_.Signal();
    }

    // get waits for a ready item, removes the oldest item, and frees its slot.
    T get() {
        static_assert(std::is_nothrow_move_constructible<T>::value,
                      "buffer elements must be safely movable");

        // A ready token represents one queued item. Return a space after popping it.
        ready_.Wait();
        std::unique_lock<std::mutex> lock(mutex_);
        T item = std::move(items_.front());
        items_.pop();
        lock.unlock();
        spaces_.Signal();
        return item;
    }

private:
    std::queue<T> items_;
    std::mutex mutex_;
    Semaphore spaces_;
    Semaphore ready_;
};

#endif
