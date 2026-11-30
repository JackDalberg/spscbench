#include <iostream>
#include <thread>

#include "spscqueue.hpp"

template <typename T> void bench();

// How to run the benchmark.
/*
 g++ -Wall -O2 -march=native -std=c++26 -pthread -fexperimental-library \
  spscqueue_bench.cpp && ./a.out
*/
int main() {
  const auto count = 3;
  for (size_t i = 0; i < count; ++i)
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
}
