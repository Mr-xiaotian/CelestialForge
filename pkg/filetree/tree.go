package filetree

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
	"github.com/Mr-xiaotian/CelestialForge/pkg/str"
	"github.com/Mr-xiaotian/CelestialForge/pkg/units"
)

// FileTree 表示从磁盘目录构建的文件树。
type FileTree struct {
	root *DirNode
	path string
}

// Root 返回文件树的根目录节点。
func (t *FileTree) Root() *DirNode { return t.root }

// Path 返回文件树对应的根目录路径。
func (t *FileTree) Path() string { return t.path }

// NewTree 从 rootPath 递归构建文件树。
//
// excludeNames 为要排除的目录名集合（按目录基础名匹配），
// excludeExts 为要排除的文件扩展名集合（不区分大小写）。
// 被排除项不会展开为子节点，而是在所属目录下汇总为 ExcludedFilesNode 或 ExcludedDirsNode，
// 其大小与修改时间仍计入父目录。
func NewTree(rootPath string, excludeNames, excludeExts map[string]struct{}) (*FileTree, error) {
	rootPath = filepath.Clean(rootPath)
	rootInfo, err := os.Stat(rootPath)
	if err != nil {
		return nil, fmt.Errorf("无法获取路径信息 %s: %w", rootPath, err)
	}
	if !rootInfo.IsDir() {
		return nil, fmt.Errorf("路径不是目录: %s", rootPath)
	}

	normalizedExts := make(map[string]struct{}, len(excludeExts))
	for ext := range excludeExts {
		normalizedExts[strings.ToLower(ext)] = struct{}{}
	}

	var build func(nodePath string, info os.FileInfo, level int) (Node, error)
	build = func(nodePath string, info os.FileInfo, level int) (Node, error) {
		if !info.IsDir() {
			name := info.Name()
			return &FileNode{
				nodeBase: nodeBase{
					name:  name,
					path:  nodePath,
					size:  units.NewHumanBytes(info.Size()),
					mtime: info.ModTime(),
					icon:  fileIcon(name),
					level: level,
				},
				suffix: filepath.Ext(name),
			}, nil
		}

		entries, err := os.ReadDir(nodePath)
		if err != nil {
			return nil, fmt.Errorf("读取目录失败 %s: %w", nodePath, err)
		}

		children := make([]Node, 0, len(entries))
		var totalSize units.HumanBytes
		var dirModTime time.Time
		var excludedDirs []string
		var excludedFiles []string

		for _, entry := range entries {
			name := entry.Name()
			childPath := filepath.Join(nodePath, name)
			childInfo, err := os.Stat(childPath)
			if err != nil {
				return nil, fmt.Errorf("无法获取路径信息 %s: %w", childPath, err)
			}

			if childInfo.IsDir() {
				if _, ok := excludeNames[name]; ok {
					excludedDirs = append(excludedDirs, childPath)
					continue
				}
			} else if _, ok := normalizedExts[strings.ToLower(filepath.Ext(name))]; ok {
				excludedFiles = append(excludedFiles, childPath)
				continue
			}

			childNode, err := build(childPath, childInfo, level+1)
			if err != nil {
				return nil, err
			}
			children = append(children, childNode)
			totalSize += childNode.Size()
			if childNode.ModTime().After(dirModTime) {
				dirModTime = childNode.ModTime()
			}
		}

		if len(excludedDirs) > 0 {
			var excSize units.HumanBytes
			var excModTime time.Time
			for _, dir := range excludedDirs {
				size, err := file.DirSize(dir)
				if err != nil {
					return nil, err
				}
				excSize += size
				modTime, err := file.DirModTime(dir)
				if err != nil {
					return nil, err
				}
				if modTime.After(excModTime) {
					excModTime = modTime
				}
			}
			totalSize += excSize
			if excModTime.After(dirModTime) {
				dirModTime = excModTime
			}
			children = append(children, &ExcludedDirsNode{
				nodeBase: nodeBase{
					name:  fmt.Sprintf("[%d项排除的目录]", len(excludedDirs)),
					path:  nodePath,
					size:  excSize,
					mtime: excModTime,
					icon:  dirIcon,
					level: level + 1,
				},
				count: len(excludedDirs),
			})
		}

		if len(excludedFiles) > 0 {
			var excSize units.HumanBytes
			var excModTime time.Time
			for _, filePath := range excludedFiles {
				size, err := file.FileSize(filePath)
				if err != nil {
					return nil, err
				}
				excSize += size
				modTime, err := file.FileModTime(filePath)
				if err != nil {
					return nil, err
				}
				if modTime.After(excModTime) {
					excModTime = modTime
				}
			}
			totalSize += excSize
			if excModTime.After(dirModTime) {
				dirModTime = excModTime
			}
			children = append(children, &ExcludedFilesNode{
				nodeBase: nodeBase{
					name:  fmt.Sprintf("[%d项排除的文件]", len(excludedFiles)),
					path:  nodePath,
					size:  excSize,
					mtime: excModTime,
					icon:  excludedFilesIcon,
					level: level + 1,
				},
				count: len(excludedFiles),
			})
		}

		return &DirNode{
			nodeBase: nodeBase{
				name:  info.Name(),
				path:  nodePath,
				size:  totalSize,
				mtime: dirModTime,
				icon:  dirIcon,
				level: level,
			},
			children: children,
		}, nil
	}

	rootNode, err := build(rootPath, rootInfo, 0)
	if err != nil {
		return nil, err
	}
	root, ok := rootNode.(*DirNode)
	if !ok {
		return nil, fmt.Errorf("路径不是目录: %s", rootPath)
	}
	return &FileTree{root: root, path: rootPath}, nil
}

// WriteTree 将文件树按目录在前、文件在后的顺序写入 w。
// maxDepth <= 0 表示不限制深度，否则超过 maxDepth 的目录显示为 [已折叠]。
// showFiles 为 false 时只显示目录节点。
func (t *FileTree) WriteTree(w io.Writer, maxDepth int, showFiles bool) error {
	return writeTreeNode(w, t.root, 0, maxDepth, showFiles, 0)
}

// PrintTree 将文件树直接打印到标准输出。
func (t *FileTree) PrintTree(maxDepth int, showFiles bool) {
	_ = t.WriteTree(os.Stdout, maxDepth, showFiles)
}

func writeTreeNode(w io.Writer, node Node, depth, maxDepth int, showFiles bool, nameWidth int) error {
	displayName := treeDisplayName(node, depth, maxDepth)
	line := strings.Repeat("    ", depth) + node.Icon() + " " + str.PadRight(displayName, nameWidth) + "\t(" + node.Size().String() + ")\n"
	if _, err := io.WriteString(w, line); err != nil {
		return err
	}

	if isExcludedNode(node) || shouldFold(node, depth, maxDepth) || !node.IsDir() || len(node.Children()) == 0 {
		return nil
	}

	dirs := make([]Node, 0, len(node.Children()))
	files := make([]Node, 0, len(node.Children()))
	for _, child := range node.Children() {
		if !showFiles && !child.IsDir() {
			continue
		}
		if child.IsDir() {
			dirs = append(dirs, child)
		} else {
			files = append(files, child)
		}
	}

	childWidth := 0
	for _, child := range dirs {
		if w := str.DisplayWidth(treeDisplayName(child, depth+1, maxDepth)); w > childWidth {
			childWidth = w
		}
	}
	for _, child := range files {
		if w := str.DisplayWidth(treeDisplayName(child, depth+1, maxDepth)); w > childWidth {
			childWidth = w
		}
	}

	for _, child := range dirs {
		if err := writeTreeNode(w, child, depth+1, maxDepth, showFiles, childWidth); err != nil {
			return err
		}
	}
	for _, child := range files {
		if err := writeTreeNode(w, child, depth+1, maxDepth, showFiles, childWidth); err != nil {
			return err
		}
	}
	return nil
}

func treeDisplayName(node Node, depth, maxDepth int) string {
	if shouldFold(node, depth, maxDepth) {
		return node.Name() + "[已折叠]"
	}
	return node.Name()
}

func shouldFold(node Node, depth, maxDepth int) bool {
	return maxDepth > 0 && depth >= maxDepth && node.IsDir() && len(node.Children()) > 0
}

func isExcludedNode(node Node) bool {
	switch node.(type) {
	case *ExcludedFilesNode, *ExcludedDirsNode:
		return true
	}
	return false
}
