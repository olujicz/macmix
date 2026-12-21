package audio

import (
	"strings"
	"unicode"
)

// PrintableName drops control and invisible format characters from a device
// name before it is shown. Bluetooth names are chosen by whoever owns the
// device: an ESC or newline in one would reach the terminal as an escape
// sequence or split a line, and a bidi override or line separator could make
// it display as a different name.
func PrintableName(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return -1
		}
		return r
	}, name)
}
