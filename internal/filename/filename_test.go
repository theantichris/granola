package filename

import (
	"strings"
	"testing"
)

func TestLimitStem(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, input, want string }{
		{"empty", "", ""},
		{"ASCII", strings.Repeat("a", 101), strings.Repeat("a", 100)},
		{"Cyrillic", strings.Repeat("я", 101), strings.Repeat("я", 100)},
		{"CJK byte limit", strings.Repeat("界", 100), strings.Repeat("界", 77)},
		{"emoji byte limit", strings.Repeat("📄", 100), strings.Repeat("📄", 57)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := LimitStem(tc.input); got != tc.want {
				t.Errorf("LimitStem() = %q, want %q", got, tc.want)
			}
		})
	}
}
