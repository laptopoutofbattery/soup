package main

import(
	"fmt"
	"os"
	"github.com/laptopoutofbattery/soup/internal/scanner"
)

func main() {
	args := os.Args[1:]

	if args[0] == "scan" {
		path := args[1]

		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			fmt.Fprintf(os.Stderr, "error: %q is not a readable directory\n", path)
			os.Exit(1)
		}

		files := scanner.Scan(path)
		for _, v := range files {
			size := float64(v.Size) / 1000000.0
			fmt.Printf("%s\t%.2f mb\n", v.Path, size)
		}
	}
}
