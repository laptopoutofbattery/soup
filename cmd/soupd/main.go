package main

import (
	"flag"
	"log"
	"os"

	"github.com/laptopoutofbattery/soup/internal/api"
	"github.com/laptopoutofbattery/soup/internal/library"
)


func main() {
	os.Exit(run())
}


func run() int {
	addrPtr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()

	lib := library.New()
	srv := api.NewServices(lib, api.Scan)
	server := api.NewServer(*addrPtr, srv)

	server.SetUpRoute()
	if err := server.ListenAndServe(); err != nil {
		log.Printf("Listen And Serve: %v", err)
		return 1
	}

	return 0
}