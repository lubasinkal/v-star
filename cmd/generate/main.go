// Command generate writes a deterministic census CSV fixture for benchmarks.
package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/lubasinkal/v-star/internal/benchgen"
)

func main() {
	rows := flag.Int("rows", 10_000_000, "number of data rows to write")
	seed := flag.Uint64("seed", benchgen.DefaultSeed, "PRNG seed")
	out := flag.String("out", "10M.csv", "output path")
	flag.Parse()

	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create: %v\n", err)
		os.Exit(1)
	}
	if err := benchgen.Census(f, *rows, *seed); err != nil {
		f.Close()
		fmt.Fprintf(os.Stderr, "generate: %v\n", err)
		os.Exit(1)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close: %v\n", err)
		os.Exit(1)
	}

	f, err = os.Open(*out)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "hash: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%s: %d rows, %d bytes, sha256=%x\n", *out, *rows, size, h.Sum(nil))
}
