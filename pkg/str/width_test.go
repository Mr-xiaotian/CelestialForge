package str_test

import (
	"testing"

	"github.com/Mr-xiaotian/CelestialForge/pkg/str"
)

func TestDisplayWidth(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{"abc", 3},
		{"中文.txt", 8},
		{"📁", 2},
		{"", 0},
	}

	for _, tt := range tests {
		if got := str.DisplayWidth(tt.s); got != tt.want {
			t.Errorf("DisplayWidth(%q) = %d, want %d", tt.s, got, tt.want)
		}
	}
}

func TestPadRight(t *testing.T) {
	tests := []struct {
		s     string
		width int
		want  string
	}{
		{"abc", 5, "abc  "},
		{"中文", 5, "中文 "},
		{"abcdef", 3, "abcdef"},
	}

	for _, tt := range tests {
		if got := str.PadRight(tt.s, tt.width); got != tt.want {
			t.Errorf("PadRight(%q, %d) = %q, want %q", tt.s, tt.width, got, tt.want)
		}
	}
}
