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
	base := flag.String("base", "", "commit to compare with")
	flag.Parse()
	hash, err := sourcehash.Check(context.Background(), *root, *base)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("control version check passed; source hash %s\n", hash)
}
