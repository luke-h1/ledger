package main

import (
	"fmt"
	"os"

	"github.com/luke-h1/ledger/internal/gateway/http"
)

func main() {
	spec, err := http.OpenAPI("http://localhost:8080")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := os.Stdout.Write(append(spec, '\n')); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
