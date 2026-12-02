UNAME_S := $(shell uname -s)

CXX = g++
CXX_FLAGS = -Wall -O2 -march=native -std=c++26 -pthread -o ./cpp/a.out
BENCH_FILE = ./cpp/spscqueue_bench.cpp
TEST_FILE = ./cpp/spscqueue_test.cpp

ifeq ($(UNAME_S),Darwin)
    CXX_FLAGS += -fexperimental-library 
endif


bench: go-bench cpp-bench bench-clean

go-bench:
	go test -run="^$$" -bench=. -benchtime=100000000x -count=3 -cpu=4 

cpp-bench:
	$(CXX) $(CXX_FLAGS) $(BENCH_FILE)
	 ./cpp/a.out

bench-clean:
	rm ./cpp/a.out

test: go-test cpp-test test-clean

go-test:
	go test .

cpp-test:
	$(CXX) $(CXX_FLAGS) $(TEST_FILE)
	./cpp/a.out

test-clean: 
	rm ./cpp/a.out
