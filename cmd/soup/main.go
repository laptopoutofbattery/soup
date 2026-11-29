package main

import(
	"fmt"
	"os"
	"github.com/laptopoutofbattery/soup/internal/scanner"
)


func main() {
	args := os.Args[1:]

	if len(args) < 2 {
		fmt.Printf("usage: soup scan <directory>")
		return
	}

	if args[0] == "scan" {
		path := args[1]

		fmt.Printf("%q\n\n", path)

		scanResult, err := scanner.Scan(path)
		if err != nil {
			fmt.Printf("error scanning %q: %v", path, err)
			return
		}

		fmt.Printf("warnings:\n")
		for _, v := range scanResult.Warnings {
			fmt.Printf("%v\n", v)
		}

		fmt.Printf("\nresults:\n")
		for _, v := range scanResult.Files {
			size := v.SizeMB()
			fmt.Printf("%s\t%.2f mb\t%d\n", v.Path, size, v.Metadata.BitRate)
		}
	}
}
