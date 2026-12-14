package version

import "testing"

func TestIsDottedNumber(t *testing.T) {
	tests := map[string]bool{
		"1.0.0.3.3":  true,
		"0.5.1.2.3":  true,
		"4.1.0.6.2":  true,
		"3.30.0.9.2": true,
		"1.0":        true,
		"":           false,
		"1":          false,
		"1.":         false,
		".1":         false,
		"1..2":       false,
		"1.0.0a":     false,
		"1.0/evil":   false,
		"https://patch-poe2.example.com/1.0.0.3.3": false,
	}
	for in, want := range tests {
		if got := isDottedNumber(in); got != want {
			t.Errorf("isDottedNumber(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestParseExamples(t *testing.T) {
	for name, tc := range map[string]struct {
		data []byte
		want string
	}{
		"poe1": {poe1example, "3.25.3.4"},
		"poe2": {poe2example, "4.1.0.6.2"},
	} {
		got, err := parse(tc.data)
		if err != nil {
			t.Errorf("%s: parse: %v", name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: parse = %q, want %q", name, got, tc.want)
		}
		if !isDottedNumber(got) {
			t.Errorf("%s: %q is not a dotted number", name, got)
		}
	}
}
