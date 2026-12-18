package file_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

// assertDuplicateReport 校验重复文件报告包含预期内容。
func assertDuplicateReport(t *testing.T, duplicates map[file.FileInfo][]string) {
	t.Helper()

	report := file.DuplicateReport(duplicates)
	if report == "" {
		t.Fatal("DuplicateReport 返回了空报告")
	}

	// 验证报告包含关键内容
	checks := []string{
		"Identical items found:",
		"Hash:",
		"Total size of duplicate items:",
		"Total number of duplicate items:",
		"Item with the most duplicates:",
		"dup_a1.txt",
		"dup_b1.txt",
	}
	for _, s := range checks {
		if !strings.Contains(report, s) {
			t.Errorf("报告中缺少 %q", s)
		}
	}

	t.Logf("生成的报告:\n%s", report)
}

func TestScanDuplicateFilesBySnapshot(t *testing.T) {
	duplicates, err := file.ScanDuplicateFilesBySnapshot(filepath.Join("../../testdata", "duplicate"), 4)
	if err != nil {
		t.Fatalf("ScanDuplicateFilesBySnapshot 失败: %v", err)
	}

	assertDuplicateReport(t, duplicates)
}

func TestScanDuplicateFilesByHash(t *testing.T) {
	duplicates, err := file.ScanDuplicateFilesByHash(filepath.Join("../../testdata", "duplicate"), 4)
	if err != nil {
		t.Fatalf("ScanDuplicateFilesByHash 失败: %v", err)
	}

	assertDuplicateReport(t, duplicates)
}

func TestDuplicateReportEmpty(t *testing.T) {
	report := file.DuplicateReport(nil)
	if report != "" {
		t.Errorf("空输入应返回空字符串, 实际得到: %q", report)
	}
}
