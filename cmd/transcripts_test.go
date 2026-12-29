package cmd

import (
	"strings"
	"testing"
)

func TestSanitizeFilename(t *testing.T) {
	t.Parallel()

	title := strings.Repeat("a", 99) + "📄"
	if got := sanitizeFilename(title + "!"); got != title {
		t.Errorf("sanitizeFilename() = %q, want %q", got, title)
	}
}
