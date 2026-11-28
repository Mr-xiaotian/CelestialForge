package main

import (
	"fmt"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
	"github.com/Mr-xiaotian/CelestialForge/pkg/units"
)

func debug_info() {
	files, _ := file.GetFilesInfoRecursive(`Q:\Project\CelestialForge\tests\testdata`)
	for _, file := range files {
		fmt.Println(file)
	}
}

func debug_duplicate_snapshot() {
	identicalMap, _ := file.ScanSnapshotDuplicateFile(`.`, 4)
	identicalReport := file.DuplicateReport(identicalMap)
	fmt.Println(identicalReport)
}

func debug_duplicate_hash() {
	identicalMap, _ := file.ScanHashDuplicateFile(`.`, 4)
	identicalReport := file.DuplicateReport(identicalMap)
	fmt.Println(identicalReport)
}

func debug_bytes() {
	a := units.HumanBytes(1500 * 1024 * 1024) // 1.5 GB
	b := 500 * units.HumanBytes(1024)         // 500 MB

	sum := a.Add(b)
	fmt.Printf("a = %s\n", a)     // 1.50 GB
	fmt.Printf("b = %s\n", b)     // 500.00 MB
	fmt.Printf("sum = %s\n", sum) // 1.95 GB

	// 原始值
	fmt.Printf("bytes = %d\n", sum.Int64()) // 2097152000
}

func debug_size() {
	dirSize, err := file.GetDirSize(`.`)
	if err != nil {
		fmt.Printf("GetDirSize error: %v\n", err)
		return
	}
	fmt.Printf("dirSize = %s\n", dirSize)
}

func debug_mtime() {
	dirMtime, err := file.GetDirMtime(`.`)
	if err != nil {
		fmt.Printf("GetDirMtime error: %v\n", err)
		return
	}
	fmt.Printf("dirMtime = %s\n", dirMtime)
}

func debug_hash() {
	filePath := `.\temp\duplicate.txt`
	md5, err := file.GetFileMD5(filePath)
	snapshotMD5, err := file.GetFileSnapshotMD5(filePath)
	if err != nil {
		fmt.Printf("GetFileMD5 error: %v\n", err)
		return
	}
	fmt.Printf("md5 = %s\n", md5)
	fmt.Printf("snapshotMD5 = %s\n", snapshotMD5)
}

func main() {
	// debug_info()
	debug_duplicate_hash()
	// debug_duplicate_snapshot()
	// debug_bytes()
	// debug_size()
	// debug_mtime()
	// debug_hash()
}
