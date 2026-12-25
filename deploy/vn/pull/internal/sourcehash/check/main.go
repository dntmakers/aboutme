package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"danny.vn/aboutme/deploy/vn/pull/internal/sourcehash"
)

func main() {
	root := flag.String("root", "", "tree to check")
	basePath := flag.String("base", "", "versions.json of the comparison base")
	flag.Parse()
	base, err := os.ReadFile(*basePath)
	if err == nil {
		hash, checkErr := sourcehash.Check(context.Background(), *root, base)
		if err = checkErr; err == nil {
			fmt.Printf("control version check passed; source hash %s\n", hash)
			return
		}
	}
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
