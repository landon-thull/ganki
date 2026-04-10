package ganki

import "testing"

var chineseModel = &Model{
	ID:        1607392319,
	Name:      "Chinese",
	ModelType: ModelFrontBack,
	Fields: []Field{
		{Name: "Traditional"},
		{Name: "Simplified"},
		{Name: "English"},
	},
	Templates: []Template{
		{Name: "Recognition", QFmt: "{{Traditional}}", AFmt: "{{English}}"},
		{Name: "Recognition Simplified", QFmt: "{{Simplified}}", AFmt: "{{English}}"},
	},
}

var modelWithHint = &Model{
	ID:        1122334455,
	Name:      "With Hint",
	ModelType: ModelFrontBack,
	Fields: []Field{
		{Name: "Question"},
		{Name: "Hint"},
		{Name: "Answer"},
	},
	Templates: []Template{
		{Name: "Card 1", QFmt: "{{Question}}{{#Hint}}<br>Hint: {{Hint}}{{/Hint}}", AFmt: "{{Answer}}"},
	},
}

var myClozeModel = &Model{
	ID:        998877661,
	Name:      "My Cloze Model",
	ModelType: ModelCloze,
	Fields:    []Field{{Name: "Text"}, {Name: "Extra"}},
	Templates: []Template{{Name: "My Cloze Card", QFmt: "{{cloze:Text}}", AFmt: "{{cloze:Text}}<br>{{Extra}}"}},
}

var multiFieldClozeModel = &Model{
	ID:        1047194615,
	Name:      "Multi Field Cloze Model",
	ModelType: ModelCloze,
	Fields:    []Field{{Name: "Text1"}, {Name: "Text2"}},
	Templates: []Template{{Name: "Cloze", QFmt: "{{cloze:Text1}} and {{cloze:Text2}}", AFmt: "{{cloze:Text1}} and {{cloze:Text2}}"}},
}

func TestNoteCards_CNModel(t *testing.T) {
	tests := []struct {
		name   string
		fields []string
		want   []int
	}{
		{name: "both cards", fields: []string{"中國", "中国", "China"}, want: []int{0, 1}},
		{name: "traditional only", fields: []string{"你好", "", "hello"}, want: []int{0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			note := NewNote(chineseModel, tt.fields)
			cards, err := note.Cards()
			if err != nil {
				t.Fatalf("Cards() error = %v", err)
			}
			assertCardOrds(t, cards, tt.want)
		})
	}
}

func TestNoteCards_WithHint(t *testing.T) {
	tests := []struct {
		name   string
		fields []string
		want   []int
	}{
		{name: "without hint", fields: []string{"capital of California", "", "Sacramento"}, want: []int{0}},
		{name: "with hint", fields: []string{"capital of Iowa", `French for "The Moines"`, "Des Moines"}, want: []int{0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			note := NewNote(modelWithHint, tt.fields)
			cards, err := note.Cards()
			if err != nil {
				t.Fatalf("Cards() error = %v", err)
			}
			assertCardOrds(t, cards, tt.want)
		})
	}
}

func TestNoteCloze_SingleDeletion(t *testing.T) {
	note := NewNote(myClozeModel, []string{"NOTE ONE: {{c1::single deletion}}", ""})
	cards, err := note.Cards()
	if err != nil {
		t.Fatalf("Cards() error = %v", err)
	}
	assertCardOrds(t, cards, []int{0})
}

func TestNoteCloze_MultipleDeletion(t *testing.T) {
	note := NewNote(myClozeModel, []string{"NOTE TWO: {{c1::1st}} {{c2::2nd}} {{c3::3rd}}", ""})
	cards, err := note.Cards()
	if err != nil {
		t.Fatalf("Cards() error = %v", err)
	}
	assertCardOrds(t, cards, []int{0, 1, 2})
}

func TestNoteCloze_MultiField(t *testing.T) {
	note := NewNote(multiFieldClozeModel, []string{
		"{{c1::first}} {{c2::second}}",
		"{{c3::third}} {{c4::fourth}}",
	})
	cards, err := note.Cards()
	if err != nil {
		t.Fatalf("Cards() error = %v", err)
	}
	assertCardOrds(t, cards, []int{0, 1, 2, 3})
}

func TestNoteCloze_NonOneStart(t *testing.T) {
	note := NewNote(myClozeModel, []string{"{{c2::Mitochondria}} are the {{c3::powerhouses}}", ""})
	cards, err := note.Cards()
	if err != nil {
		t.Fatalf("Cards() error = %v", err)
	}
	assertCardOrds(t, cards, []int{1, 2})
}

func TestNoteCloze_NewlinesInDeletion(t *testing.T) {
	note := NewNote(myClozeModel, []string{"{{c1::Washington, D.C.}} is the capital of {{c2::the\nUnited States\nof America}}", ""})
	cards, err := note.Cards()
	if err != nil {
		t.Fatalf("Cards() error = %v", err)
	}
	assertCardOrds(t, cards, []int{0, 1})
}

func assertCardOrds(t *testing.T, cards []*Card, want []int) {
	t.Helper()
	if len(cards) != len(want) {
		t.Fatalf("len(cards) = %d, want %d", len(cards), len(want))
	}
	for i, card := range cards {
		if card.Ord != want[i] {
			t.Fatalf("cards[%d].Ord = %d, want %d", i, card.Ord, want[i])
		}
	}
}
