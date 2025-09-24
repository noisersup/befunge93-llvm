# Befunge93 compiler

Simple Befunge-93 LLVM compiler with limited instruction set written in Go.

## Usage

```
Usage of ./befunge93-llvm:
  -in string
        Input file
  -out string
        Output file (default "out.ll")
  -stdin
        Read input from stdin; write to stdout
  -target string
        Target architecture
```

- `make run` to compile the example Befunge program to LLVM IR
- `make clang` to compile the generated LLVM IR to a binary executable using Clang
    - ( or `make clang-opt` to use optimizations )
- `make run-bin` to run the compiled Befunge program

## Prerequisites
The provided shell.nix file can be used to set up a Nix shell with the required dependencies.
If you are not using Nix, ensure you have the following installed:

- Go 1.23+
- LLVM 21
- Clang
