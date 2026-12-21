package audio

import "testing"

func TestPrintableName(t *testing.T) {
	cases := map[string]string{
		"Zoran’s AirPods Pro":                   "Zoran’s AirPods Pro",
		"Evil\x1b]0;pwned\x07":                  "Evil]0;pwned",
		"Two\nLines\r\t":                        "TwoLines",
		"C1" + string(rune(0x9b)):               "C1",
		"bidi" + string(rune(0x202e)) + "ffo":   "bidiffo",
		"zero" + string(rune(0x200b)) + "width": "zerowidth",
		"line" + string(rune(0x2028)) + "sep":   "linesep",
		"Café Speakers 🎧":                       "Café Speakers 🎧",
	}
	for in, want := range cases {
		if got := PrintableName(in); got != want {
			t.Errorf("PrintableName(%q) = %q, want %q", in, got, want)
		}
	}
}
