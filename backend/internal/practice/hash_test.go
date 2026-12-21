package practice

import "testing"

// Expected values were printed by the real bash lab-hash script (copied from
// a lab's setup, salt changed to fs-apt:practice-fake-lab, run with bash,
// GNU sed and sha256sum in the POSIX locale). Inputs are made up.
func TestHashMatchesBash(t *testing.T) {
	const salt = "fs-apt:practice-fake-lab"
	cases := []struct {
		in   string
		want string
	}{
		{"₹240", "aed670d9f13b29bf"},
		{"Rs. 240", "aed670d9f13b29bf"},
		{"rs240", "aed670d9f13b29bf"},
		{"RS 240", "aed670d9f13b29bf"},
		{"0.50", "361d58a6fd955183"},
		{"(b)", "772b145cad096630"},
		{"Option C", "efef6fc4d3b4a8ad"},
		{"-07", "4a1cda0e28c84939"},
		{"007", "87289471edf4fcf0"},
		{"12.50", "e7fb2f1da4403309"},
		{"10.0", "f0e1f6cf0bcf7332"},
		{".5", "361d58a6fd955183"},
		{"-.50", "c214c7b611f5b959"},
		{"0.0", "f6f7ccb687d3dae9"},
		{"50%", "6b1b7de49e9a886e"},
		{"1,200", "cd223bdca5dcafd2"},
		{"₹ 1,200.00", "cd223bdca5dcafd2"},
		{"3/4", "5ae1657d2dd737fd"},
		{"B", "772b145cad096630"},
		{"  42  ", "57e8922073d0ce0d"},
		{"Rs.₹0.5", "361d58a6fd955183"},
		{"option(d)", "06186633a66e9f12"},
		{"000", "f6f7ccb687d3dae9"},
		{"-0", "c842f0a79527567e"},
		{"1.2.3", "5e5c1ad047265bcb"},
		{"rs", "3076f82454ca6732"},
		{"%", "3076f82454ca6732"},
		{"x", "733d369f6e407a4e"},
		{"", "3076f82454ca6732"}, // a saved empty line (the web treats it as blank instead)
		{"abc\nsecond", "bde5c77ef8f9d2c1"},
		{"12.", "8e0c24d6d4342fa8"},
		{"-007.10", "d29b31b58511def2"},
		{"ÄB", "225a8243111a26ee"},
		{"3 : 4", "3708cfc654fdcda5"},
	}
	for _, c := range cases {
		if got := Hash(salt, 7, c.in); got != c.want {
			t.Errorf("Hash(%q) = %s, want %s (normalised %q)", c.in, got, c.want, Normalize(c.in))
		}
	}
	if got := Hash(salt, 12, "5"); got != "eaaf5d520638e973" {
		t.Errorf("two-digit step: got %s", got)
	}
}

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Rs. 1,200.50": "1200.5",
		"₹ 0.250":      "0.25",
		"Option (B)":   "b",
		"-007.10":      "-7.1",
		"-.5":          "-0.5",
		"25%":          "25",
		"12.":          "12.",
		"3 : 4":        "3:4",
		"ÄB":           "Äb", // only ASCII is lowered, like tr 'A-Z' 'a-z'
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
	if !Blank("  \t") || !Blank("\nsecond") || Blank("0") {
		t.Error("Blank")
	}
}
