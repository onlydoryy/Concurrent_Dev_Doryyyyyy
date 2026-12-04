#ifndef SEMAPHORE_H
#define SEMAPHORE_H 
#include <mutex>
#include <condition_variable>
#include <chrono>
/*! \class Semaphore
    \brief A Semaphore Implementation

   Uses C++11 features such as mutex and condition variables to implement Semaphore

*/


class Semaphore
{
private:
    unsigned int m_uiCount; /*!< Holds the Semaphore count */
    std::mutex m_mutex;
    std::condition_variable m_condition;

public:
    // Semaphore sets the initial number of permits.
    Semaphore(unsigned int uiCount=0)
          : m_uiCount(uiCount) { };
    // Wait claims a permit, blocking while none are available.
    void Wait();
    // Wait claims a permit before the timeout and returns whether it succeeded.
    template< typename R,typename P >
    bool Wait(const std::chrono::duration<R,P>& crRelTime);
    // Signal returns a permit to the semaphore.
    void Signal();

};

// Dorian Nowacki (C00288613)
// Define the timed overload in the header so callers can instantiate it.
// Wait consumes a permit only if one becomes available within the given duration.
template< typename R,typename P >
bool Semaphore::Wait(const std::chrono::duration<R,P>& crRelTime)
{
      std::unique_lock< std::mutex > lock(m_mutex);
      if (!m_condition.wait_for(lock,crRelTime,[&]()->bool{ return m_uiCount>0; })){
	  return false;
      }
      --m_uiCount;
      return true;
}

#endif
