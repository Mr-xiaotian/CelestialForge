package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func main() {
	scanPath := flag.String("scan-path", "", "path to scan")
	scanType := flag.String("scan-type", "snapshot", "scan mode: `snapshot` (first 4KB hash) or `hash` (full-file hash)")
	outputPath := flag.String("output-path", "duplicate_report.txt", "output file path")
	numTends := flag.Int("num-tends", 4, "number of tends to use")
	flag.Parse()

	var err error
	var identicalMap map[file.FileInfo][]string

	switch *scanType {
	case "snapshot":
		identicalMap, err = file.ScanDuplicateFilesBySnapshot(*scanPath, *numTends)
	case "hash":
		identicalMap, err = file.ScanDuplicateFilesByHash(*scanPath, *numTends)
	default:
		fmt.Println("Error `scan-type`, just allow `snapshot/hash`")
		return
	}

	if err != nil {
		fmt.Println("Error scanning duplicate files:", err)
		return
	}
	identicalReport := file.DuplicateReport(identicalMap)

	err = os.WriteFile(*outputPath, []byte(identicalReport), 0644)
	if err != nil {
		fmt.Println("Error writing output file:", err)
		return
	}
}
