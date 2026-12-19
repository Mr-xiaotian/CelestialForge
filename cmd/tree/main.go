package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Mr-xiaotian/CelestialForge/pkg/filetree"
)

func parseSet(raw string) map[string]struct{} {
	set := make(map[string]struct{})
	for _, item := range strings.Split(raw, ",") {
		if item = strings.TrimSpace(item); item != "" {
			set[item] = struct{}{}
		}
	}
	return set
}

func main() {
	path := flag.String("path", ".", "directory path to print")
	excludeNames := flag.String("exclude-names", "", "comma-separated directory names to exclude")
	excludeExts := flag.String("exclude-exts", "", "comma-separated file extensions to exclude")
	maxDepth := flag.Int("max-depth", 3, "max depth to print (<= 0 means unlimited)")
	showFiles := flag.Bool("show-files", true, "whether to print file nodes")
	flag.Parse()

	tree, err := filetree.NewTree(*path, parseSet(*excludeNames), parseSet(*excludeExts))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error building file tree:", err)
		os.Exit(1)
	}

	tree.PrintTree(*maxDepth, *showFiles)
}
