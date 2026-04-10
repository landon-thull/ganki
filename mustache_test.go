package ganki

import (
	"strings"
	"testing"
)

func TestMustacheRender_SimpleVar(t *testing.T) {
	got := MustacheRender("{{Foo}}", map[string]string{"Foo": "bar"})
	want := "bar"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_UnknownVar(t *testing.T) {
	got := MustacheRender("{{Unknown}}", map[string]string{})
	want := ""
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_SectionTruthy(t *testing.T) {
	got := MustacheRender("{{#Foo}}content{{/Foo}}", map[string]string{"Foo": "x"})
	want := "content"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_SectionFalsy(t *testing.T) {
	got := MustacheRender("{{#Foo}}content{{/Foo}}", map[string]string{"Foo": ""})
	want := ""
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_SectionMissing(t *testing.T) {
	got := MustacheRender("{{#Foo}}content{{/Foo}}", map[string]string{})
	want := ""
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_InvertedTruthy(t *testing.T) {
	got := MustacheRender("{{^Foo}}content{{/Foo}}", map[string]string{"Foo": "x"})
	want := ""
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_InvertedFalsy(t *testing.T) {
	got := MustacheRender("{{^Foo}}content{{/Foo}}", map[string]string{"Foo": ""})
	want := "content"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_InvertedMissing(t *testing.T) {
	got := MustacheRender("{{^Foo}}content{{/Foo}}", map[string]string{})
	want := "content"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_MixedContent(t *testing.T) {
	template := "Hello {{name}}, {{#greeting}}welcome!{{/greeting}}{{^greeting}}goodbye!{{/greeting}}"
	got := MustacheRender(template, map[string]string{"name": "World", "greeting": "yes"})
	want := "Hello World, welcome!"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_SentinelDetection(t *testing.T) {
	// This is the core use case: detecting whether a sentinel value appears in output
	sentinel := "SeNtInEl"

	// All fields have sentinel, Front is empty → sentinel should NOT appear
	ctx := map[string]string{"Front": "", "Back": sentinel}
	rendered := MustacheRender("{{Front}}", ctx)
	if strings.Contains(rendered, sentinel) {
		t.Error("sentinel should not appear when Front is empty")
	}

	// All fields have sentinel, Front has sentinel → sentinel SHOULD appear
	ctx = map[string]string{"Front": sentinel, "Back": sentinel}
	rendered = MustacheRender("{{Front}}", ctx)
	if !strings.Contains(rendered, sentinel) {
		t.Error("sentinel should appear when Front has sentinel value")
	}
}

func TestMustacheRender_ColonPrefix(t *testing.T) {
	// {{type:Back}} should be treated as variable lookup for "type:Back"
	// which is not in context → empty string
	got := MustacheRender("{{type:Back}}", map[string]string{"Back": "hello"})
	want := ""
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_NestedSections(t *testing.T) {
	template := "{{#A}}{{#B}}inner{{/B}}{{/A}}"
	got := MustacheRender(template, map[string]string{"A": "yes", "B": "yes"})
	want := "inner"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMustacheRender_HintSection(t *testing.T) {
	// Matches genanki's TEST_MODEL_WITH_HINT template
	template := "{{Question}}{{#Hint}}<br>Hint: {{Hint}}{{/Hint}}"
	ctx := map[string]string{"Question": "Q", "Hint": "my hint", "Answer": "A"}
	got := MustacheRender(template, ctx)
	want := "Q<br>Hint: my hint"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	// With empty hint
	ctx = map[string]string{"Question": "Q", "Hint": "", "Answer": "A"}
	got = MustacheRender(template, ctx)
	want = "Q"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
