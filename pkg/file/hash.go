package file

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// HashBytes 计算字节切片的 SHA-256 哈希并返回十六进制字符串
func HashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// HashFile 计算文件哈希值
func HashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open file failed: %w", err)
	}
	defer file.Close()

	h := sha256.New()

	buf := make([]byte, 1024*1024) // 1MB 缓冲区
	if _, err := io.CopyBuffer(h, file, buf); err != nil {
		return "", fmt.Errorf("calculate file hash failed: %w", err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// HashFileSnapshot 获取文件快照哈希值
func HashFileSnapshot(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open file failed: %w", err)
	}
	defer file.Close()

	h := sha256.New()

	// 限制读取量：最大只读取前 4KB
	const limit = 4096
	if _, err := io.Copy(h, io.LimitReader(file, limit)); err != nil {
		return "", fmt.Errorf("calculate snapshot hash failed: %w", err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
