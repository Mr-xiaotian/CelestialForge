package file

import (
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/Mr-xiaotian/CelestialForge/pkg/units"
)

// WalkFileInfos 递归收集 root 下所有文件的大小和修改时间。
func WalkFileInfos(root string) (FileInfoMap, error) {
	if isExist, err := Exists(root); !isExist || err != nil {
		return nil, fmt.Errorf("目录不存在: %w", err)
	}

	files := make(FileInfoMap)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err // 跳过无法访问的文件
		}
		if d.IsDir() {
			return nil // 跳过目录
		}
		info, _ := d.Info()
		files[path] = FileInfo{
			Size:    units.NewHumanBytes(info.Size()),
			ModTime: info.ModTime(),
		} // 完整路径作为键，包含大小和修改时间
		return nil
	})

	return files, err
}
