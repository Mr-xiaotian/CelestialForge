package filetree

import (
	"path/filepath"
	"strings"
)

const (
	dirIcon           = "📁"
	excludedFilesIcon = "📄"
	defaultFileIcon   = "❓"
)

var fileIcons = buildFileIcons()

// fileIcon 按完整文件名、后按小写扩展名查找文件图标，找不到返回默认图标。
func fileIcon(name string) string {
	if icon, ok := fileIcons[name]; ok {
		return icon
	}
	if icon, ok := fileIcons[strings.ToLower(filepath.Ext(name))]; ok {
		return icon
	}
	return defaultFileIcon
}

func buildFileIcons() map[string]string {
	icons := make(map[string]string)
	add := func(icon string, exts ...string) {
		for _, ext := range exts {
			icons[ext] = icon
		}
	}

	add("📷", ".jpg", ".png", ".jpeg", ".heic", ".bmp", ".tiff", ".webp", ".svg", ".gif")
	add("🎬",
		".mp4", ".avi", ".mov", ".mkv", ".divx", ".mpg", ".flv", ".rm", ".rmvb",
		".mpeg", ".wmv", ".3gp", ".vob", ".ogm", ".ogv", ".asf", ".ts", ".webm",
		".mts", ".m2t", ".f4v", ".m4a", ".ogg", ".skm", ".mpe", ".asx", ".vdat",
	)
	add("🎧", ".mp3", ".wav", ".aac", ".flac", ".ogg", ".wma", ".m4a", ".alac", ".aiff", ".opus")
	add("📦", ".zip", ".rar", ".tar", ".7z", ".gz", ".bz2", ".xz", ".zipx", ".tar.gz")
	add("📝",
		".txt", ".md", ".json", ".xml", ".csv", ".tsv", ".yaml", ".yml", ".ini",
		".conf", ".config", ".properties", ".prop", ".props",
	)

	// 覆盖分类默认值，保持与 Python 版 FILE_ICONS 的最终结果一致。
	overrides := map[string]string{
		".md": "📝", ".txt": "📝",
		".doc": "📄", ".docx": "📄",
		".xls": "📊", ".xlsx": "📊",
		".ppt": "📽️", ".pptx": "📽️",
		".pdf":  "📚",
		".html": "🌐", ".css": "🎨", ".js": "📜",
		".json": "🗄️", ".xml": "🗂️",
		".ini": "⚙️", ".toml": "⚙️", ".cfg": "⚙️", ".editorconfig": "⚙️",
		".log": "📋", ".lock": "🔒", ".env": "🔐",
		".gitignore": "🙈", ".dockerignore": "🙈",
		".flac": "🎧", ".alac": "🎧",
		".mp3": "🎵", ".aac": "🎵",
		".wav": "🔊", ".wma": "🔊", ".ogg": "🔊",
		".gif": "🎞️", ".bak": "🛡️", ".iso": "💿",
		".py": "🐍", ".pyc": "⚡", ".pyw": "🐍",
		".java": "☕", ".cpp": "🖥️", ".c": "📟", ".hpp": "🖥️", ".h": "📟",
		".cs": "🔷", ".rb": "💎", ".php": "🐘", ".sh": "📜", ".bat": "⚙️",
		".makefile": "🔨", "Makefile": "🔨", ".cmake": "🔨", ".gradle": "🐘",
		".dockerfile": "🐳", "Dockerfile": "🐳",
		".go": "🌀", ".rs": "🦀", ".swift": "🦅", ".kt": "🔶",
		".ts": "📘", ".jsx": "⚛️", ".tsx": "📘", ".vue": "💚", ".svelte": "🧡",
		".zig": "⚡", ".elm": "🌳", ".r": "📊", ".lua": "🌙", ".scala": "🔴", ".dart": "🎯",
		".exe": "⚙️", ".dll": "🔗", ".so": "🔗", ".dylib": "🔗", ".wasm": "🌐",
		".ipynb": "📓",
		".sql":   "🗃️", ".db": "🗄️", ".sqlite": "🗄️", ".sqlite3": "🗄️",
		".mdb": "🗃️", ".accdb": "🗃️",
		".psd": "🎨", ".ai": "🖌️", ".xcf": "🖼️",
	}
	for ext, icon := range overrides {
		icons[ext] = icon
	}

	return icons
}
