package file

import (
	"errors"
	"os"
)

// Exists 判断路径是否存在（跟随符号链接）。
// 存在返回 (true, nil)，不存在返回 (false, nil)，其他错误（如权限不足）原样返回。
func Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil // 路径存在
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil // 路径不存在
	}
	return false, err // 其他错误（如权限不足）
}

// IsDir 判断路径是否为目录（跟随符号链接）。
// 路径不存在返回 (false, nil)，其他错误原样返回。
func IsDir(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil // 路径不存在
		}
		return false, err // 其他错误（权限等）
	}
	return info.IsDir(), nil
}
