package filetree

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
	"github.com/Mr-xiaotian/CelestialForge/pkg/units"
)

// Node 文件树节点接口。
type Node interface {
	Name() string
	Path() string
	Size() units.HumanBytes
	ModTime() time.Time
	Icon() string
	Level() int
	IsDir() bool
	Children() []Node
	Hash() (string, error)
}

// nodeBase 提供所有节点共享的字段与只读访问器。
type nodeBase struct {
	name  string
	path  string
	size  units.HumanBytes
	mtime time.Time
	icon  string
	level int

	hash string // 惰性缓存，未导出
}

func (b *nodeBase) Name() string           { return b.name }
func (b *nodeBase) Path() string           { return b.path }
func (b *nodeBase) Size() units.HumanBytes { return b.size }
func (b *nodeBase) ModTime() time.Time     { return b.mtime }
func (b *nodeBase) Icon() string           { return b.icon }
func (b *nodeBase) Level() int             { return b.level }

// FileNode 表示文件节点。
type FileNode struct {
	nodeBase
	suffix string
}

func (f *FileNode) IsDir() bool      { return false }
func (f *FileNode) Children() []Node { return nil }

// Hash 返回文件 SHA-256 哈希，按 mtime 缓存并在变化时重新计算。
func (f *FileNode) Hash() (string, error) {
	info, err := os.Stat(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		f.hash = ""
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("无法获取文件信息: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("路径是目录而非文件: %s", f.path)
	}

	modTime := info.ModTime()
	if f.hash != "" && modTime.Equal(f.mtime) {
		return f.hash, nil
	}

	h, err := file.HashFile(f.path)
	if err != nil {
		return "", err
	}
	f.mtime = modTime
	f.hash = h
	return f.hash, nil
}

// DirNode 表示目录节点。
type DirNode struct {
	nodeBase
	children []Node
}

func (d *DirNode) IsDir() bool      { return true }
func (d *DirNode) Children() []Node { return d.children }

// Hash 返回与官方 dirhash.Hash1 一致的目录哈希。
// 哈希基于节点树中的文件哈希（复用 FileNode.Hash 缓存），排除节点不参与计算。
func (d *DirNode) Hash() (string, error) {
	info, err := os.Stat(d.path)
	if errors.Is(err, fs.ErrNotExist) {
		d.hash = ""
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("无法获取文件信息: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("路径不是目录: %s", d.path)
	}

	modTime, err := file.DirModTime(d.path)
	if err != nil {
		return "", err
	}
	if d.hash != "" && modTime.Equal(d.mtime) {
		return d.hash, nil
	}

	h, err := d.computeHash()
	if err != nil {
		return "", err
	}
	d.mtime = modTime
	d.hash = h
	return d.hash, nil
}

// computeHash 按 dirhash.Hash1 的格式计算当前节点目录的哈希：
// 扁平收集所有后代文件，按相对斜杠路径排序，逐行写入
// "<sha256hex>  <relpath>\n" 构成清单，再对清单做 SHA-256 并 base64 编码，
// 结果加 "h1:" 前缀。空目录得到空清单的哈希。
func (d *DirNode) computeHash() (string, error) {
	files := make(map[string]string)
	if err := collectFileHashes(d, "", files); err != nil {
		return "", err
	}

	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var manifest strings.Builder
	for _, p := range paths {
		if strings.Contains(p, "\n") {
			return "", errors.New("dirhash: filenames with newlines are not supported")
		}
		manifest.WriteString(files[p])
		manifest.WriteString("  ")
		manifest.WriteString(p)
		manifest.WriteByte('\n')
	}

	sum := sha256.Sum256([]byte(manifest.String()))
	return "h1:" + base64.StdEncoding.EncodeToString(sum[:]), nil
}

// collectFileHashes 递归收集 node 下所有文件节点的相对斜杠路径与哈希，
// 跳过被排除节点。
func collectFileHashes(node Node, prefix string, files map[string]string) error {
	for _, child := range node.Children() {
		switch child.(type) {
		case *ExcludedFilesNode, *ExcludedDirsNode:
			continue
		}

		rel := prefix + child.Name()
		if child.IsDir() {
			if err := collectFileHashes(child, rel+"/", files); err != nil {
				return err
			}
			continue
		}

		h, err := child.Hash()
		if err != nil {
			return err
		}
		if h == "" {
			return fmt.Errorf("文件不存在: %s", child.Path())
		}
		files[rel] = h
	}
	return nil
}

// ExcludedFilesNode 被排除文件的汇总节点。
type ExcludedFilesNode struct {
	nodeBase
	count int
}

func (e *ExcludedFilesNode) IsDir() bool           { return false }
func (e *ExcludedFilesNode) Children() []Node      { return nil }
func (e *ExcludedFilesNode) Hash() (string, error) { return "", nil }

// ExcludedDirsNode 被排除目录的汇总节点。
type ExcludedDirsNode struct {
	nodeBase
	count int
}

func (e *ExcludedDirsNode) IsDir() bool           { return true }
func (e *ExcludedDirsNode) Children() []Node      { return nil }
func (e *ExcludedDirsNode) Hash() (string, error) { return "", nil }
