// Package filename provides shared filename limits for notes and transcripts.
package filename

import "unicode/utf8"

// LimitStem keeps up to 100 code points without splitting a UTF-8 character.
func LimitStem(name string) string {
	// Leave space within a 255-byte component for the longest duplicate
	// counter and extension, even when a title consists entirely of emoji.
	const maxBytes = 255 - len("_9223372036854775807.txt")
	count := 0
	for i, r := range name {
		if count == 100 || i+utf8.RuneLen(r) > maxBytes {
			return name[:i]
		}
		count++
	}
	return name
}
