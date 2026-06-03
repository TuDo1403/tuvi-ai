package main

import (
	"context"
	"log"
	"os"

	"tuvi/internal/core/convention"
	"tuvi/internal/mcpserver"
)

func main() {
	log.SetOutput(os.Stderr)
	srv := mcpserver.New(convention.CohocVNReference())
	if err := srv.Serve(context.Background(), os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
