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

		files, err := scanner.Scan(path)
		if err != nil {
			fmt.Printf("error: %v\n", err)
			return
		}

		for _, v := range files {
			size := v.SizeMB()
			fmt.Printf("%s\t%.2f mb\n", v.Path, size)
		}
	}
}
