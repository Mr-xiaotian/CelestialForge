package file_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func TestExists(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(filePath, []byte("hello"), 0o644); err != nil {
		t.Fatalf("准备测试文件失败: %v", err)
	}

	tests := []struct {
		name string
		path string
		want bool
	}{
		{"存在的文件", filePath, true},
		{"存在的目录", dir, true},
		{"不存在的路径", filepath.Join(dir, "missing.txt"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := file.Exists(tt.path)
			if err != nil {
				t.Fatalf("Exists(%q) error = %v", tt.path, err)
			}
			if got != tt.want {
				t.Errorf("Exists(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
