package filetree

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/mod/sumdb/dirhash"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("创建目录失败: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("写入文件失败: %v", err)
	}
}

func TestNewTree(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "hello.txt"), "hello")
	writeTestFile(t, filepath.Join(dir, "empty.txt"), "")
	writeTestFile(t, filepath.Join(dir, "sub", "a.txt"), "aaa")
	if err := os.MkdirAll(filepath.Join(dir, "emptyDir"), 0o755); err != nil {
		t.Fatalf("创建空目录失败: %v", err)
	}

	tree, err := NewTree(dir, nil, nil)
	if err != nil {
		t.Fatalf("NewTree() error = %v", err)
	}

	root := tree.Root()
	if root.Name() != filepath.Base(dir) {
		t.Errorf("root.Name() = %q, want %q", root.Name(), filepath.Base(dir))
	}
	if root.Path() != filepath.Clean(dir) {
		t.Errorf("root.Path() = %q, want %q", root.Path(), filepath.Clean(dir))
	}
	if tree.Path() != filepath.Clean(dir) {
		t.Errorf("tree.Path() = %q, want %q", tree.Path(), filepath.Clean(dir))
	}
	if root.Level() != 0 {
		t.Errorf("root.Level() = %d, want 0", root.Level())
	}
	if root.Icon() != dirIcon {
		t.Errorf("root.Icon() = %q, want %q", root.Icon(), dirIcon)
	}
	if root.Size() != 8 {
		t.Errorf("root.Size() = %d, want 8", root.Size())
	}

	dirModTime, err := file.DirModTime(dir)
	if err != nil {
		t.Fatalf("DirModTime() error = %v", err)
	}
	if !root.ModTime().Equal(dirModTime) {
		t.Errorf("root.ModTime() = %v, want %v", root.ModTime(), dirModTime)
	}

	byName := make(map[string]Node)
	for _, child := range root.Children() {
		byName[child.Name()] = child
	}

	hello, ok := byName["hello.txt"].(*FileNode)
	if !ok {
		t.Fatalf("hello.txt 节点类型错误: %T", byName["hello.txt"])
	}
	if hello.Size() != 5 || hello.Level() != 1 || hello.Icon() != "📝" {
		t.Errorf("hello.txt 节点属性错误: size=%d level=%d icon=%q", hello.Size(), hello.Level(), hello.Icon())
	}

	emptyDir, ok := byName["emptyDir"].(*DirNode)
	if !ok {
		t.Fatalf("emptyDir 节点类型错误: %T", byName["emptyDir"])
	}
	if emptyDir.Size() != 0 || !emptyDir.ModTime().IsZero() {
		t.Errorf("emptyDir 节点属性错误: size=%d mtime=%v", emptyDir.Size(), emptyDir.ModTime())
	}

	sub, ok := byName["sub"].(*DirNode)
	if !ok {
		t.Fatalf("sub 节点类型错误: %T", byName["sub"])
	}
	if sub.Size() != 3 || len(sub.Children()) != 1 {
		t.Fatalf("sub 节点属性错误: size=%d children=%d", sub.Size(), len(sub.Children()))
	}
	aNode, ok := sub.Children()[0].(*FileNode)
	if !ok || aNode.Level() != 2 {
		t.Errorf("sub/a.txt 节点属性错误: %T level=%d", sub.Children()[0], sub.Children()[0].Level())
	}

	got, err := root.Hash()
	if err != nil {
		t.Fatalf("root.Hash() error = %v", err)
	}
	want, err := dirhash.HashDir(dir, "", dirhash.Hash1)
	if err != nil {
		t.Fatalf("dirhash.HashDir() error = %v", err)
	}
	if got != want {
		t.Errorf("root.Hash() = %q, want %q", got, want)
	}
}

func TestNewTreeExclusions(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "keep", "a.txt"), "aaaa")
	writeTestFile(t, filepath.Join(dir, "skipdir", "b.txt"), "bb")
	writeTestFile(t, filepath.Join(dir, "skip.tmp"), "x")
	writeTestFile(t, filepath.Join(dir, "c.go"), "g")

	excludeNames := map[string]struct{}{"skipdir": {}}
	excludeExts := map[string]struct{}{".TMP": {}}

	tree, err := NewTree(dir, excludeNames, excludeExts)
	if err != nil {
		t.Fatalf("NewTree() error = %v", err)
	}
	root := tree.Root()

	if root.Size() != 8 {
		t.Errorf("root.Size() = %d, want 8", root.Size())
	}
	dirModTime, err := file.DirModTime(dir)
	if err != nil {
		t.Fatalf("DirModTime() error = %v", err)
	}
	if !root.ModTime().Equal(dirModTime) {
		t.Errorf("root.ModTime() = %v, want %v", root.ModTime(), dirModTime)
	}

	var excludedDirs *ExcludedDirsNode
	var excludedFiles *ExcludedFilesNode
	for _, child := range root.Children() {
		switch n := child.(type) {
		case *ExcludedDirsNode:
			excludedDirs = n
		case *ExcludedFilesNode:
			excludedFiles = n
		}
	}
	if excludedDirs == nil {
		t.Fatal("缺少 ExcludedDirsNode")
	}
	if excludedDirs.count != 1 || excludedDirs.Size() != 2 || excludedDirs.Level() != 1 ||
		excludedDirs.Name() != "[1项排除的目录]" || excludedDirs.Icon() != dirIcon ||
		excludedDirs.Path() != root.Path() || !excludedDirs.IsDir() {
		t.Errorf("ExcludedDirsNode 属性错误: count=%d size=%d level=%d name=%q icon=%q path=%q isDir=%v",
			excludedDirs.count, excludedDirs.Size(), excludedDirs.Level(), excludedDirs.Name(),
			excludedDirs.Icon(), excludedDirs.Path(), excludedDirs.IsDir())
	}

	if excludedFiles == nil {
		t.Fatal("缺少 ExcludedFilesNode")
	}
	if excludedFiles.count != 1 || excludedFiles.Size() != 1 || excludedFiles.Level() != 1 ||
		excludedFiles.Name() != "[1项排除的文件]" || excludedFiles.Icon() != excludedFilesIcon ||
		excludedFiles.Path() != root.Path() || excludedFiles.IsDir() {
		t.Errorf("ExcludedFilesNode 属性错误: count=%d size=%d level=%d name=%q icon=%q path=%q isDir=%v",
			excludedFiles.count, excludedFiles.Size(), excludedFiles.Level(), excludedFiles.Name(),
			excludedFiles.Icon(), excludedFiles.Path(), excludedFiles.IsDir())
	}

	// 目录哈希应只包含未被排除的文件。
	expectedDir := t.TempDir()
	writeTestFile(t, filepath.Join(expectedDir, "keep", "a.txt"), "aaaa")
	writeTestFile(t, filepath.Join(expectedDir, "c.go"), "g")

	got, err := root.Hash()
	if err != nil {
		t.Fatalf("root.Hash() error = %v", err)
	}
	want, err := dirhash.HashDir(expectedDir, "", dirhash.Hash1)
	if err != nil {
		t.Fatalf("dirhash.HashDir() error = %v", err)
	}
	if got != want {
		t.Errorf("root.Hash() = %q, want %q", got, want)
	}
}

func TestDirNodeHashMatchesDirhash(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "hello.txt"), "hello")
	writeTestFile(t, filepath.Join(dir, "empty.txt"), "")
	writeTestFile(t, filepath.Join(dir, "z.txt"), "zzz")
	writeTestFile(t, filepath.Join(dir, "a", "a.txt"), "aaa")
	writeTestFile(t, filepath.Join(dir, "a", "b", "deep.txt"), strings.Repeat("x", 5000))
	if err := os.MkdirAll(filepath.Join(dir, "empty_dir"), 0o755); err != nil {
		t.Fatalf("创建空目录失败: %v", err)
	}

	tree, err := NewTree(dir, nil, nil)
	if err != nil {
		t.Fatalf("NewTree() error = %v", err)
	}
	root := tree.Root()

	got, err := root.Hash()
	if err != nil {
		t.Fatalf("DirNode.Hash() error = %v", err)
	}
	want, err := dirhash.HashDir(dir, "", dirhash.Hash1)
	if err != nil {
		t.Fatalf("dirhash.HashDir() error = %v", err)
	}
	if got != want {
		t.Errorf("DirNode.Hash() = %q, want %q", got, want)
	}

	// 子目录哈希同样应与官方结果一致（相对路径以子目录为根）。
	for _, child := range root.Children() {
		sub, ok := child.(*DirNode)
		if !ok || sub.Name() != "a" {
			continue
		}
		got, err := sub.Hash()
		if err != nil {
			t.Fatalf("子目录 Hash() error = %v", err)
		}
		want, err := dirhash.HashDir(filepath.Join(dir, "a"), "", dirhash.Hash1)
		if err != nil {
			t.Fatalf("dirhash.HashDir() error = %v", err)
		}
		if got != want {
			t.Errorf("子目录 Hash() = %q, want %q", got, want)
		}
	}
}

func TestDirNodeHashEmptyDir(t *testing.T) {
	dir := t.TempDir()
	tree, err := NewTree(dir, nil, nil)
	if err != nil {
		t.Fatalf("NewTree() error = %v", err)
	}

	got, err := tree.Root().Hash()
	if err != nil {
		t.Fatalf("DirNode.Hash() error = %v", err)
	}
	want, err := dirhash.HashDir(dir, "", dirhash.Hash1)
	if err != nil {
		t.Fatalf("dirhash.HashDir() error = %v", err)
	}
	if got != want {
		t.Errorf("DirNode.Hash() = %q, want %q", got, want)
	}
}

func TestDirNodeHashMissingFile(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "missing.txt")
	writeTestFile(t, filePath, "x")

	tree, err := NewTree(dir, nil, nil)
	if err != nil {
		t.Fatalf("NewTree() error = %v", err)
	}
	if err := os.Remove(filePath); err != nil {
		t.Fatalf("删除测试文件失败: %v", err)
	}

	if _, err := tree.Root().Hash(); err == nil {
		t.Error("DirNode.Hash() 期望返回错误，实际为 nil")
	}
}

func TestNewTreeErrors(t *testing.T) {
	t.Run("路径不存在", func(t *testing.T) {
		if _, err := NewTree(filepath.Join(t.TempDir(), "missing"), nil, nil); err == nil {
			t.Error("期望返回错误，实际为 nil")
		}
	})

	t.Run("路径不是目录", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "file.txt")
		writeTestFile(t, path, "x")
		if _, err := NewTree(path, nil, nil); err == nil {
			t.Error("期望返回错误，实际为 nil")
		}
	})
}

func newPrintTestTree(t *testing.T) (*FileTree, string) {
	t.Helper()
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "a.txt"), "x")
	writeTestFile(t, filepath.Join(dir, "sub", "b.txt"), "x")
	writeTestFile(t, filepath.Join(dir, "中文.txt"), "x")
	if err := os.MkdirAll(filepath.Join(dir, "empty"), 0o755); err != nil {
		t.Fatalf("创建空目录失败: %v", err)
	}
	tree, err := NewTree(dir, nil, nil)
	if err != nil {
		t.Fatalf("NewTree() error = %v", err)
	}
	return tree, filepath.Base(dir)
}

func TestWriteTree(t *testing.T) {
	rootName := ""

	t.Run("完整输出", func(t *testing.T) {
		tree, base := newPrintTestTree(t)
		rootName = base
		var buf bytes.Buffer
		if err := tree.WriteTree(&buf, 0, true); err != nil {
			t.Fatalf("WriteTree() error = %v", err)
		}
		want := fmt.Sprintf("📁 %s\t(3B)\n"+
			"    📁 empty   \t(0B)\n"+
			"    📁 sub     \t(1B)\n"+
			"        📝 b.txt\t(1B)\n"+
			"    📝 a.txt   \t(1B)\n"+
			"    📝 中文.txt\t(1B)\n", rootName)
		if buf.String() != want {
			t.Errorf("WriteTree() 输出不匹配\n got:\n%q\nwant:\n%q", buf.String(), want)
		}
	})

	t.Run("深度折叠", func(t *testing.T) {
		tree, base := newPrintTestTree(t)
		var buf bytes.Buffer
		if err := tree.WriteTree(&buf, 1, true); err != nil {
			t.Fatalf("WriteTree() error = %v", err)
		}
		want := fmt.Sprintf("📁 %s\t(3B)\n"+
			"    📁 empty      \t(0B)\n"+
			"    📁 sub[已折叠]\t(1B)\n"+
			"    📝 a.txt      \t(1B)\n"+
			"    📝 中文.txt   \t(1B)\n", base)
		if buf.String() != want {
			t.Errorf("WriteTree() 输出不匹配\n got:\n%q\nwant:\n%q", buf.String(), want)
		}
	})

	t.Run("只显示目录", func(t *testing.T) {
		tree, base := newPrintTestTree(t)
		var buf bytes.Buffer
		if err := tree.WriteTree(&buf, 0, false); err != nil {
			t.Fatalf("WriteTree() error = %v", err)
		}
		want := fmt.Sprintf("📁 %s\t(3B)\n"+
			"    📁 empty\t(0B)\n"+
			"    📁 sub  \t(1B)\n", base)
		if buf.String() != want {
			t.Errorf("WriteTree() 输出不匹配\n got:\n%q\nwant:\n%q", buf.String(), want)
		}
	})

	t.Run("写入失败", func(t *testing.T) {
		tree, _ := newPrintTestTree(t)
		if err := tree.WriteTree(errWriter{}, 0, true); err == nil {
			t.Error("期望返回写入错误，实际为 nil")
		}
	})
}

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestFileIcon(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"main.go", "🌀"},
		{"Makefile", "🔨"},
		{"photo.JPG", "📷"},
		{".gitignore", "🙈"},
		{"unknown.zzz", defaultFileIcon},
	}

	for _, tt := range tests {
		if got := fileIcon(tt.name); got != tt.want {
			t.Errorf("fileIcon(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
