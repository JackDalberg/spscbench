#include <iostream>
#include <stdexcept>
#include <thread>

#include "spscqueue.hpp"

template <typename T> void test_correctness();

// How to run the benchmark.
/*
 g++ -Wall -O2 -march=native -std=c++26 -pthread -fexperimental-library \
  spscqueue_test.cpp && ./a.out
*/
int main() {
  test_correctness<int64_t>();
  return 0;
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
