package ganki

import "testing"

func TestGUIDFor_SingleValue(t *testing.T) {
	// Verify that GUIDFor produces a deterministic result
	got := GUIDFor("hello")
	if got == "" {
		t.Fatal("GUIDFor returned empty string for non-empty input")
	}
	// Verify determinism
	got2 := GUIDFor("hello")
	if got != got2 {
		t.Fatalf("GUIDFor is not deterministic: %q != %q", got, got2)
	}
}

func TestGUIDFor_MultipleValues(t *testing.T) {
	got := GUIDFor("foo", "bar")
	if got == "" {
		t.Fatal("GUIDFor returned empty string for non-empty input")
	}
	// Should differ from single value
	got1 := GUIDFor("foo")
	if got == got1 {
		t.Fatal("GUIDFor('foo','bar') should differ from GUIDFor('foo')")
	}
}

func TestGUIDFor_Empty(t *testing.T) {
	got := GUIDFor("")
	// Empty string input should still produce a hash
	if got == "" {
		t.Fatal("GUIDFor returned empty string for empty input")
	}
}

func TestGUIDFor_NoArgs(t *testing.T) {
	got := GUIDFor()
	// No args → join of nothing = ""
	if got == "" {
		t.Fatal("GUIDFor returned empty string for no args")
	}
}

func TestGUIDFor_Unicode(t *testing.T) {
	got := GUIDFor("你好", "世界")
	if got == "" {
		t.Fatal("GUIDFor returned empty string for unicode input")
	}
}

func TestGUIDFor_OnlyBase91Chars(t *testing.T) {
	got := GUIDFor("test value")
	// All characters must be from the base91 alphabet
	validChars := make(map[rune]bool)
	for _, c := range base91Table {
		validChars[c] = true
	}
	for _, c := range got {
		if !validChars[c] {
			t.Fatalf("GUIDFor produced character %q not in base91 alphabet", c)
		}
	}
}

func TestGUIDFor_MatchesGenanki(t *testing.T) {
	// These expected values are computed from Python genanki's guid_for function:
	//   guid_for("hello")           => "hZ%+.BW-%^"
	//   guid_for("foo", "bar")      => "BY#j^qU/}3"
	//   guid_for("Capital of Argentina", "Buenos Aires") => "HSnG{z%dU<"
	tests := []struct {
		input    []string
		expected string
	}{
		{[]string{"hello"}, "hZ%+.BW-%^"},
		{[]string{"foo", "bar"}, "BY#j^qU/}3"},
		{[]string{"Capital of Argentina", "Buenos Aires"}, "HSnG{z%dU<"},
	}
	for _, tt := range tests {
		got := GUIDFor(tt.input...)
		if got != tt.expected {
			t.Errorf("GUIDFor(%v) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestFormatFields(t *testing.T) {
	got := formatFields([]string{"a", "b", "c"})
	want := "a\x1fb\x1fc"
	if got != want {
		t.Errorf("formatFields = %q, want %q", got, want)
	}
}

func TestFormatTags(t *testing.T) {
	tests := []struct {
		tags []string
		want string
	}{
		{[]string{}, "  "},
		{[]string{"foo"}, " foo "},
		{[]string{"foo", "bar"}, " foo bar "},
		{[]string{"foo", "bar", "baz"}, " foo bar baz "},
	}
	for _, tt := range tests {
		got := formatTags(tt.tags)
		if got != tt.want {
			t.Errorf("formatTags(%v) = %q, want %q", tt.tags, got, tt.want)
		}
	}
}

func TestValidateTags(t *testing.T) {
	tests := []struct {
		tags   []string
		hasErr bool
	}{
		{[]string{"foo", "bar"}, false},
		{[]string{"foo", "b ar"}, true},
		{[]string{"foo", " bar"}, true},
		{[]string{"foo ", "bar"}, true},
		{[]string{}, false},
	}
	for _, tt := range tests {
		err := validateTags(tt.tags)
		if (err != nil) != tt.hasErr {
			t.Errorf("validateTags(%v) error = %v, hasErr %v", tt.tags, err, tt.hasErr)
		}
	}
}
