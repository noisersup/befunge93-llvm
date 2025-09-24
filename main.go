package main

import (
	"bufio"
	"flag"
	"io"
	"log"
	"os"

	"github.com/noisersup/befunge93-llvm/parser"
)

func main() {
	var stdin bool
	var inFilePath string
	var outFilePath string
	var target string

	flag.BoolVar(&stdin, "stdin", false, "Read input from stdin; write to stdout")
	flag.StringVar(&inFilePath, "in", "", "Input file")
	flag.StringVar(&outFilePath, "out", "out.ll", "Output file")
	flag.StringVar(&target, "target", "", "Target architecture")
	flag.Parse()

	switch {
	case stdin && inFilePath != "":
		log.Fatal("Cannot use both --stdin and --in")
	case !stdin && inFilePath == "":
		log.Fatal("Either --stdin or --in must be provided")
	}

	var r io.Reader = os.Stdin
	var w io.Writer = os.Stdout

	if inFilePath != "" {
		inFile, err := os.Open(inFilePath)
		if err != nil {
			log.Fatalf("Failed to open file %s: %v", inFilePath, err)
		}
		defer inFile.Close()

		err = os.RemoveAll(outFilePath)
		if err != nil {
			log.Fatalf("Failed to remove existing %s: %v", outFilePath, err)
		}

		outFile, err := os.Create(outFilePath)
		if err != nil {
			log.Fatalf("Failed to create output file: %v", err)
		}
		defer outFile.Close()

		r = inFile
		w = outFile
	}

	bufR := bufio.NewReader(r)

	parser := parser.NewParser("out", target)
	defer parser.Close()

	err := parser.LoadProgram(bufR)
	if err != nil {
		log.Fatalf("Failed to load program: %v", err)
	}

	err = parser.Parse(w)
	if err != nil {
		log.Fatalf("Failed to parse program: %v", err)
	}
}
