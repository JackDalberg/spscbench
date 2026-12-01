#include <iostream>
#include <stdexcept>
#include <thread>

#include "spscqueue.hpp"

void bench();

// How to run the benchmark.
/*
 g++ -Wall -O2 -march=native -std=c++26 -pthread -fexperimental-library \
  spscqueue_bench.cpp && ./a.out
*/
int main() {
  const auto count = 3;
  for (size_t i = 0; i < count; ++i)
    bench();
  return 0;
}

void bench() {
  const size_t queueSize = 10000;
  const int64_t iters = 100000000;

  auto q = SPSCQueue<int64_t, queueSize>();
  int64_t sum = 0;
  auto t = std::jthread([&]() {
    for (size_t i = 0; i < iters; ++i) {
      sum += q.pop();
    }
  });

  int64_t correct_sum = 0;
  auto start = std::chrono::steady_clock::now();
  for (int64_t i = 0; i < iters; ++i) {
    q.push(i & 31);
    correct_sum += i & 31;
  }
  // Effectively wg.Wait()
  t.join();
  if (sum != correct_sum)
    throw std::runtime_error("sum is not correct");

  auto stop = std::chrono::steady_clock::now();
  std::cout << std::chrono::duration_cast<std::chrono::nanoseconds>(stop -
                                                                    start)
                       .count() /
                   static_cast<double>(iters)
            << " ns/op" << std::endl;
}
