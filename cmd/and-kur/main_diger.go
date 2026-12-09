//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "and-kur yalnızca Windows içindir.")
	os.Exit(1)
}
