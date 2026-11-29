package file

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/Mr-xiaotian/CelestialForge/pkg/str"
	"github.com/Mr-xiaotian/CelestialForge/pkg/units"
	grow "github.com/Mr-xiaotian/CelestialGrow/pkg/api"
)

// ==== Pipeline Stages ====

// harvestStatusMap 将 plot 的生命周期状态还原为 path -> hash 映射。
func harvestStatusMap(plot *grow.SinglePlot[string, string]) (map[string]string, error) {
	records, err := plot.Harvest()
	if err != nil {
		return nil, err
	}

	resultMap := make(map[string]string, len(records))
	for _, record := range records {
		var path string
		if err := json.Unmarshal([]byte(record.SeedJSON), &path); err != nil {
			return nil, fmt.Errorf("解析任务路径失败: %w", err)
		}

		switch record.Status {
		case "ripen":
			var hash string
			if err := json.Unmarshal([]byte(record.FruitJSON), &hash); err != nil {
				return nil, fmt.Errorf("解析任务结果失败: %w", err)
			}
			resultMap[path] = hash
		case "wither":
			return nil, fmt.Errorf("处理文件失败 %q: %s", path, record.WitherMessage)
		default:
			return nil, fmt.Errorf("任务 %q 处于未完成状态: %s", path, record.Status)
		}
	}

	return resultMap, nil
}

// getSizeDuplicate 按文件大小分组，返回存在大小重复的文件路径。
func getSizeDuplicate(fileInfoMap FileInfoMap) []string {
	fileSizeMap := make(map[units.HumanBytes][]string)
	for path, fileInfo := range fileInfoMap {
		fileSizeMap[fileInfo.Size] = append(fileSizeMap[fileInfo.Size], path)
	}

	var fileSizeDuplicates []string
	for size, paths := range fileSizeMap {
		if len(paths) > 1 && size > 0 {
			for _, path := range paths {
				fileSizeDuplicates = append(fileSizeDuplicates, path)
			}
		}
	}
	return fileSizeDuplicates
}

// getSnapshotDuplicate 用 (文件大小, 前 4KB 快照哈希) 复合键进一步过滤重复候选。
// 同时保留大小维度，确保同组文件大小一致，避免跨大小分组合并产生假阳性。
func getSnapshotDuplicate(fileSizeDuplicates []string, fileInfoMap FileInfoMap, numTends int) (map[FileInfo][]string, error) {
	// 并行计算文件hash
	plot := grow.NewSinglePlot("SnapshotPlot", GetFileSnapshotSHA1, grow.WithTenders(numTends))
	progress := grow.NewProgress("Snapshoting files")
	progress.AttachTo(plot)
	plot.Run(fileSizeDuplicates, "INFO")

	fileSnapshotByPath, err := harvestStatusMap(plot)
	if err != nil {
		return nil, err
	}

	// 收集结果：以 (大小, 快照哈希) 为键分组，避免仅按快照哈希分组时把大小不同的文件误并为重复。
	type snapshotKey struct {
		size units.HumanBytes
		hash string
	}
	fileSnapshotMap := map[snapshotKey][]string{}
	for path, snapshot := range fileSnapshotByPath {
		key := snapshotKey{size: fileInfoMap[path].Size, hash: snapshot}
		fileSnapshotMap[key] = append(fileSnapshotMap[key], path)
	}

	var fileSnapshotDuplicates = map[FileInfo][]string{}
	for key, paths := range fileSnapshotMap {
		if len(paths) > 1 {
			fileSnapshotDuplicates[FileInfo{Hash: key.hash, Size: key.size}] = paths
		}
	}
	return fileSnapshotDuplicates, nil
}

// getHashDuplicate 用完整文件哈希确认最终重复文件。
func getHashDuplicate(fileSizeDuplicates []string, fileInfoMap FileInfoMap, numTends int) (map[FileInfo][]string, error) {
	// 并行计算文件hash
	plot := grow.NewSinglePlot("HashPlot", GetFileSHA1, grow.WithTenders(numTends))
	progress := grow.NewProgress("Hashing files")
	progress.AttachTo(plot)
	plot.Run(fileSizeDuplicates, "INFO")

	fileHashByPath, err := harvestStatusMap(plot)
	if err != nil {
		return nil, err
	}

	// 收集结果
	fileHashMap := map[string][]string{}
	for path, hash := range fileHashByPath {
		fileHashMap[hash] = append(fileHashMap[hash], path)
	}
	fileHashDuplicates := map[FileInfo][]string{}
	for hash, paths := range fileHashMap {
		if len(paths) > 1 {
			fileInfo := FileInfo{
				Hash: hash,
				Size: fileInfoMap[paths[0]].Size,
			}
			fileHashDuplicates[fileInfo] = paths
		}
	}
	return fileHashDuplicates, nil
}

// ==== Public API ====

// ScanSnapshotDuplicateFile 扫描目录下的重复文件。
// 通过二级过滤（大小 -> 快照哈希）逐步缩小候选集。
func ScanSnapshotDuplicateFile(path string, numTends int) (map[FileInfo][]string, error) {
	fileInfoMap, err := GetFilesInfoRecursive(path)
	if err != nil {
		return nil, err
	}
	// 这里根据文件的大小来初步判断是否可能是重复文件
	fileSizeDuplicates := getSizeDuplicate(fileInfoMap)

	// 利用短hash(4KB)来进行二次判断
	fileSnapshotDuplicates, err := getSnapshotDuplicate(fileSizeDuplicates, fileInfoMap, numTends)
	if err != nil {
		return nil, err
	}

	return fileSnapshotDuplicates, nil
}

// ScanHashDuplicateFile 扫描目录下的重复文件。
// 通过二级过滤（大小 -> 完整哈希）逐步缩小候选集。
func ScanHashDuplicateFile(path string, numTends int) (map[FileInfo][]string, error) {
	fileInfoMap, err := GetFilesInfoRecursive(path)
	if err != nil {
		return nil, err
	}
	// 这里根据文件的大小来初步判断是否可能是重复文件
	fileSizeDuplicates := getSizeDuplicate(fileInfoMap)

	// 利用hash来进行二次判断
	fileHashDuplicates, err := getHashDuplicate(fileSizeDuplicates, fileInfoMap, numTends)
	if err != nil {
		return nil, err
	}

	return fileHashDuplicates, nil
}

// ==== Report ====

// DuplicateReport 生成重复文件的详细报告
func DuplicateReport(identicalMap map[FileInfo][]string) string {
	if len(identicalMap) == 0 {
		fmt.Println("\nNo identical items found.")
		return ""
	}

	// 按总占用大小降序排序
	type entry struct {
		info  FileInfo
		paths []string
	}
	entries := make([]entry, 0, len(identicalMap))
	for info, paths := range identicalMap {
		entries = append(entries, entry{info: info, paths: paths})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].info.Size*units.NewHumanBytes(int64(len(entries[i].paths))) >
			entries[j].info.Size*units.NewHumanBytes(int64(len(entries[j].paths)))
	})

	var report []string
	var totalSize units.HumanBytes
	var totalItemNum int
	var maxItemNum int
	var maxItemEntry entry

	report = append(report, "\nIdentical items found:\n")

	for idx, e := range entries {
		itemNum := len(e.paths)
		itemsSize := e.info.Size * units.NewHumanBytes(int64(itemNum))
		totalSize += itemsSize
		totalItemNum += itemNum

		if itemNum > maxItemNum {
			maxItemNum = itemNum
			maxItemEntry = e
		}

		data := make([][]string, len(e.paths))
		for i, p := range e.paths {
			data[i] = []string{p, e.info.Size.String()}
		}
		tableText := str.FormatTable(data, []string{"Item", "Size"})

		report = append(report, fmt.Sprintf("%d.Hash: %s (Size: %s)", idx, e.info.Hash, itemsSize))
		report = append(report, tableText)
	}

	report = append(report, fmt.Sprintf("Total size of duplicate items: %s", totalSize))
	report = append(report, fmt.Sprintf("Total number of duplicate items: %d", totalItemNum))
	report = append(report, fmt.Sprintf("Item with the most duplicates: %s(hash) %s(size) %d(number)",
		maxItemEntry.info.Hash, maxItemEntry.info.Size, maxItemNum))

	return strings.Join(report, "\n")
}
