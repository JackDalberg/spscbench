#include "spscqueue.hpp"
#include <iostream>
#include <stdexcept>
#include <thread>

template <typename T> void bench();
template <typename T> void test_correctness();

// How to run the benchmark.
/*
 g++ -Wall -O2 -march=native -std=c++23 -pthread -fexperimental-library \
  spscqueue_test.cpp && ./a.out
*/
int main() {
  test_correctness<int64_t>();
  bench<int64_t>();
  return 0;
}

template <typename T> void bench() {
  const size_t queueSize = 10000;
  const int64_t iters = 100000000;

  auto q = SPSCQueue<T, queueSize>();
  T sink;
  auto t = std::jthread([&]() {
    for (size_t i = 0; i < iters; ++i) {
      sink = q.pop();
    }
  });

  auto start = std::chrono::steady_clock::now();
  for (size_t i = 0; i < iters; ++i) {
    T zero{0};
    q.push(zero);
  }
  // Effectively wg.Wait()
  t.join();
  auto stop = std::chrono::steady_clock::now();
  std::cout << std::chrono::duration_cast<std::chrono::nanoseconds>(stop -
                                                                    start)
                       .count() /
                   static_cast<double>(iters)
            << " ns/op" << std::endl;
  //  std::cout << iters * 1000000000 /
  //                   std::chrono::duration_cast<std::chrono::nanoseconds>(stop
  //                   -
  //                                                                        start)
  //                       .count()
  //            << " ops/s" << std::endl;
}

template <typename T>
void test_correctness() {
  const size_t size = 100;
  const size_t iters = 10000000;

  auto q = SPSCQueue<T, size>();
  auto t = std::jthread([&](){
    for (int64_t i = 0; i < iters; ++i) {
      auto val = q.pop();
      if (val != i)
        throw std::logic_error("SPSCQueue popped values in wrong order");
    }
  });
  for (int64_t i = 0; i < iters; ++i) 
    q.push(i);

  t.join();
  std::cout << "SPSCQueue is at least correct" << std::endl;
}
