#pragma once

#include <array>
#include <atomic>
#include <cstddef>

template <typename T, size_t Capacity> class SPSCQueue {
public:
  explicit SPSCQueue() {}

  void push(T &&item) {
    auto const write_idx = write_idx_.load(std::memory_order_relaxed);
    auto next_write_idx = write_idx + 1;
    if (next_write_idx == buf_.size()) {
      next_write_idx = 0;
    }

    while (next_write_idx == read_idx_cached_) {
      read_idx_cached_ = read_idx_.load(std::memory_order_acquire);
    }

    buf_[write_idx] = std::move(item);
    write_idx_.store(next_write_idx, std::memory_order_release);
  }

  void push(const T &item) {
    auto const write_idx = write_idx_.load(std::memory_order_relaxed);
    auto next_write_idx = write_idx + 1;
    if (next_write_idx == buf_.size()) {
      next_write_idx = 0;
    }

    while (next_write_idx == read_idx_cached_) {
      read_idx_cached_ = read_idx_.load(std::memory_order_acquire);
    }

    buf_[write_idx] = item;
    write_idx_.store(next_write_idx, std::memory_order_release);
  }

  T pop() {
    auto const read_idx = read_idx_.load(std::memory_order_relaxed);
    auto next_read_idx = read_idx + 1;
    if (next_read_idx == buf_.size()) {
      next_read_idx = 0;
    }

    while (read_idx == write_idx_cached_) {
      write_idx_cached_ = write_idx_.load(std::memory_order_acquire);
    }

    auto item = std::move(buf_[read_idx]);
    read_idx_.store(next_read_idx, std::memory_order_release);
    return item;
  }

private:
  alignas(64) std::array<T, Capacity> buf_{};
  alignas(64) std::atomic<size_t> read_idx_{0};
  alignas(64) size_t write_idx_cached_{0};
  alignas(64) std::atomic<size_t> write_idx_{0};
  alignas(64) size_t read_idx_cached_{0};
};

