package ganki

import (
	"path/filepath"
	"testing"
)

func TestBuiltinModelIDs(t *testing.T) {
	tests := []struct {
		name string
		got  int64
		want int64
	}{
		{name: "BasicModel", got: BasicModel.ID, want: 1559383000},
		{name: "BasicAndReversedCardModel", got: BasicAndReversedCardModel.ID, want: 1485830179},
		{name: "BasicOptionalReversedCardModel", got: BasicOptionalReversedCardModel.ID, want: 1382232460},
		{name: "BasicTypeInTheAnswerModel", got: BasicTypeInTheAnswerModel.ID, want: 1305534440},
		{name: "ClozeModel", got: ClozeModel.ID, want: 1550428389},
	}

	for _, tt := range tests {
		if tt.got != tt.want {
			t.Fatalf("%s ID = %d, want %d", tt.name, tt.got, tt.want)
		}
	}
}

func TestBuiltinModelsValid(t *testing.T) {
	models := []*Model{
		BasicModel,
		BasicAndReversedCardModel,
		BasicOptionalReversedCardModel,
		BasicTypeInTheAnswerModel,
		ClozeModel,
	}

	for _, model := range models {
		if _, err := model.Req(); err != nil {
			t.Fatalf("Req() for %q error = %v", model.Name, err)
		}
	}
}

func TestBuiltinModelWriteAPKG(t *testing.T) {
	deck := NewDeck(1234, "builtin")
	deck.AddNote(NewNote(BasicModel, []string{"front", "back"}))
	deck.AddNote(NewNote(BasicAndReversedCardModel, []string{"front", "back"}))
	deck.AddNote(NewNote(BasicOptionalReversedCardModel, []string{"front", "back", "yes"}))
	deck.AddNote(NewNote(BasicTypeInTheAnswerModel, []string{"front", "back"}))
	deck.AddNote(NewNote(ClozeModel, []string{"{{c1::answer}}", "extra"}))

	path := filepath.Join(t.TempDir(), "builtin.apkg")
	if err := NewPackage([]*Deck{deck}).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile() error = %v", err)
	}
}
