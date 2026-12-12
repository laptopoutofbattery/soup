package main

import(
	"fmt"
	"os"
	"github.com/laptopoutofbattery/soup/internal/scanner"
)


func main() {
	os.Exit(run())
}

func run() int {
	args := os.Args[1:]

	if len(args) < 2 || args[0] != "scan" {
		fmt.Printf("usage: soup scan <directory>")
		return 80
	}

	if args[0] == "scan" {
		path := args[1]

		fmt.Printf("%q\n\n", path)

		scanResult, err := scanner.Scan(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error scanning %q: %v", path, err)
			return 1
		}

		if len(scanResult.Warnings) > 0 {
			fmt.Printf("warnings:\n")
			for _, v := range scanResult.Warnings {
				fmt.Fprintf(os.Stderr, "%v\n", v)
			}
		}

		fmt.Printf("\nresults:\n")
		for _, v := range scanResult.Files {
			size := v.SizeMB()
			fmt.Fprintf(os.Stdout, "%s\t%.2f MB\t%d\n", v.Path, size, v.Metadata.BitRate)
		}
	}

	return 0
}