package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	input := flag.String("input", "", "path to raw cuisines.csv")
	output := flag.String("output", "cuisines.sanitized.csv", "path to write sanitized CSV")
	flag.Parse()

	if *input == "" {
		fmt.Fprintln(os.Stderr, "usage: recipes-sanitizer -input cuisines.csv [-output cuisines.sanitized.csv]")
		os.Exit(1)
	}

	in, err := os.Open(*input)
	if err != nil {
		log.Fatalf("open input: %v", err)
	}
	defer in.Close()

	out, err := os.Create(*output)
	if err != nil {
		log.Fatalf("create output: %v", err)
	}
	defer out.Close()

	if err := Sanitize(in, out); err != nil {
		log.Fatalf("sanitize: %v", err)
	}

	log.Printf("wrote sanitized output to %s", *output)
}
