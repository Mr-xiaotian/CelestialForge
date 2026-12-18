package file_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func TestHashBytes(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{"hello", []byte("hello"), "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"},
		{"空数据", []byte{}, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := file.HashBytes(tt.data); got != tt.want {
				t.Errorf("HashBytes(%q) = %q, want %q", tt.data, got, tt.want)
			}
		})
	}
}

func TestHashFile(t *testing.T) {
	dir := t.TempDir()

	helloPath := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(helloPath, []byte("hello"), 0o644); err != nil {
		t.Fatalf("准备测试文件失败: %v", err)
	}
	emptyPath := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(emptyPath, nil, 0o644); err != nil {
		t.Fatalf("准备空文件失败: %v", err)
	}

	tests := []struct {
		name     string
		path     string
		wantHash string
		wantErr  bool
	}{
		{"普通文本文件", helloPath, "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824", false},
		{"空文件", emptyPath, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", false},
		{"不存在的文件", filepath.Join(dir, "nonexistent.txt"), "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := file.HashFile(tt.path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("HashFile(%q) error = %v, wantErr %v", tt.path, err, tt.wantErr)
			}
			if !tt.wantErr && hash != tt.wantHash {
				t.Errorf("HashFile(%q) = %q, want %q", tt.path, hash, tt.wantHash)
			}
		})
	}
}

func TestHashFileSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "large.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("a", 5000)), 0o644); err != nil {
		t.Fatalf("准备测试文件失败: %v", err)
	}

	got, err := file.HashFileSnapshot(path)
	if err != nil {
		t.Fatalf("HashFileSnapshot(%q) error = %v", path, err)
	}
	want := file.HashBytes([]byte(strings.Repeat("a", 4096)))
	if got != want {
		t.Errorf("HashFileSnapshot(%q) = %q, want %q", path, got, want)
	}
}
