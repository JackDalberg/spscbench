bench: go-bench cpp-bench bench-clean

go-bench:
	go test -run="^$$" -bench=. -benchtime=100000000x -count=3 -cpu=4 

cpp-bench:
	 g++ -Wall -O2 -march=native -std=c++26 -pthread -fexperimental-library -o ./cpp/a.out ./cpp/spscqueue_bench.cpp
	 ./cpp/a.out

bench-clean:
	rm ./cpp/a.out

test: go-test cpp-test test-clean

go-test:
	go test .

cpp-test:
	g++ -Wall -O2 -march=native -std=c++26 -pthread -fexperimental-library -o ./cpp/a.out ./cpp/spscqueue_test.cpp 
	./cpp/a.out

test-clean: 
	rm ./cpp/a.out
