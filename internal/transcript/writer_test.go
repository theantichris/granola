package transcript

import (
	"strings"
	"testing"
)

func TestSanitizeFilename(t *testing.T) {
	t.Parallel()

	title := "Справочники и проекты: обсуждение текущих задач разработки"
	want := strings.ReplaceAll(title, ":", "_")
	if got := sanitizeFilename(title); got != want {
		t.Errorf("sanitizeFilename() = %q, want %q", got, want)
	}
}
