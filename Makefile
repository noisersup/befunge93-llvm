run:
	mkdir -p bin ir_files
	go run ./... -in examples/hello.bf -out ir_files/out.ll

clang:
	clang -o bin/out ir_files/out.ll -Qunused-arguments -O1

clang-opt:
	clang -o bin/out ir_files/out.ll -Qunused-arguments -O3

run-bin:
	./bin/out