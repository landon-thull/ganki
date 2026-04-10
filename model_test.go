package ganki

import (
	"reflect"
	"testing"
)

var testModel = &Model{
	ID:   234567,
	Name: "foomodel",
	Fields: []Field{
		{Name: "AField"},
		{Name: "BField"},
	},
	Templates: []Template{
		{Name: "card1", QFmt: "{{AField}}", AFmt: "{{FrontSide}}<hr id=\"answer\">{{BField}}"},
	},
}

var testCNModel = &Model{
	ID:   345678,
	Name: "Chinese",
	Fields: []Field{
		{Name: "Traditional"},
		{Name: "Simplified"},
		{Name: "English"},
	},
	Templates: []Template{
		{Name: "Traditional", QFmt: "{{Traditional}}", AFmt: "{{FrontSide}}<hr id=\"answer\">{{English}}"},
		{Name: "Simplified", QFmt: "{{Simplified}}", AFmt: "{{FrontSide}}<hr id=\"answer\">{{English}}"},
	},
}

var testModelWithHint = &Model{
	ID:   456789,
	Name: "with hint",
	Fields: []Field{
		{Name: "Question"},
		{Name: "Hint"},
		{Name: "Answer"},
	},
	Templates: []Template{
		{Name: "card1", QFmt: "{{Question}}{{#Hint}}<br>Hint: {{Hint}}{{/Hint}}", AFmt: "{{Answer}}"},
	},
}

func TestModelReq_Basic(t *testing.T) {
	want := []ReqEntry{{TemplateOrd: 0, Type: "all", FieldOrds: []int{0}}}

	got, err := testModel.Req()
	if err != nil {
		t.Fatalf("Req() error = %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Req() = %#v, want %#v", got, want)
	}
}

func TestModelReq_CN(t *testing.T) {
	want := []ReqEntry{
		{TemplateOrd: 0, Type: "all", FieldOrds: []int{0}},
		{TemplateOrd: 1, Type: "all", FieldOrds: []int{1}},
	}

	got, err := testCNModel.Req()
	if err != nil {
		t.Fatalf("Req() error = %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Req() = %#v, want %#v", got, want)
	}
}

func TestModelReq_WithHint(t *testing.T) {
	want := []ReqEntry{{TemplateOrd: 0, Type: "any", FieldOrds: []int{0, 1}}}

	got, err := testModelWithHint.Req()
	if err != nil {
		t.Fatalf("Req() error = %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Req() = %#v, want %#v", got, want)
	}
}
