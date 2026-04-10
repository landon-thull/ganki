package ganki

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fixedTimestamp is the same timestamp used in gen_reference.py for determinism.
const fixedTimestamp = 1700000000

// extractDBFromAPKG is defined in package_test.go

// TestIntegration_BasicAPKGMatchesPython validates that a Go-generated basic APKG
// produces identical database contents to Python genanki's output.
func TestIntegration_BasicAPKGMatchesPython(t *testing.T) {
	timestamp := time.Unix(fixedTimestamp, 0)
	path := filepath.Join(t.TempDir(), "go_basic.apkg")

	deck := NewDeck(123456, "foodeck")
	deck.AddNote(NewNote(testModel, []string{"a", "b"}))

	if err := NewPackage([]*Deck{deck}).WriteToFile(path, WithTimestamp(timestamp)); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	db := extractDBFromAPKG(t, path)

	// Verify notes
	rows, err := db.Query("SELECT id, guid, mid, mod, usn, tags, flds, sfld, csum, flags, data FROM notes")
	if err != nil {
		t.Fatalf("query notes: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var noteCount int
	for rows.Next() {
		noteCount++
		var id, mid, mod int64
		var guid, tags, flds, sfld, data string
		var usn, csum, flags int
		if err := rows.Scan(&id, &guid, &mid, &mod, &usn, &tags, &flds, &sfld, &csum, &flags, &data); err != nil {
			t.Fatalf("scan note: %v", err)
		}

		// Verify against Python reference values
		assertEqual(t, "note.id", id, int64(1700000000000))
		assertEqual(t, "note.guid", guid, "q/([o$8RAO")
		assertEqual(t, "note.mid", mid, int64(234567))
		assertEqual(t, "note.mod", mod, int64(1700000000))
		assertEqual(t, "note.usn", usn, -1)
		assertEqual(t, "note.tags", tags, "  ")
		assertEqual(t, "note.flds", flds, "a\x1fb")
		assertEqual(t, "note.sfld", sfld, "a")
		assertEqual(t, "note.csum", csum, 0)
		assertEqual(t, "note.flags", flags, 0)
		assertEqual(t, "note.data", data, "")
	}
	assertEqual(t, "note count", noteCount, 1)

	// Verify cards
	rows2, err := db.Query("SELECT id, nid, did, ord, mod, usn, type, queue, due, ivl, factor, reps, lapses, left, odue, odid, flags, data FROM cards")
	if err != nil {
		t.Fatalf("query cards: %v", err)
	}
	defer func() { _ = rows2.Close() }()

	var cardCount int
	for rows2.Next() {
		cardCount++
		var id, nid, did, mod int64
		var ord, usn, typ, queue, due, ivl, factor, reps, lapses, left, odue, odid, flags int
		var data string
		if err := rows2.Scan(&id, &nid, &did, &ord, &mod, &usn, &typ, &queue, &due, &ivl, &factor, &reps, &lapses, &left, &odue, &odid, &flags, &data); err != nil {
			t.Fatalf("scan card: %v", err)
		}

		assertEqual(t, "card.id", id, int64(1700000000001))
		assertEqual(t, "card.nid", nid, int64(1700000000000))
		assertEqual(t, "card.did", did, int64(123456))
		assertEqual(t, "card.ord", ord, 0)
		assertEqual(t, "card.mod", mod, int64(1700000000))
		assertEqual(t, "card.usn", usn, -1)
		assertEqual(t, "card.type", typ, 0)
		assertEqual(t, "card.queue", queue, 0)
		assertEqual(t, "card.due", due, 0)
		assertEqual(t, "card.ivl", ivl, 0)
		assertEqual(t, "card.factor", factor, 0)
		assertEqual(t, "card.reps", reps, 0)
		assertEqual(t, "card.lapses", lapses, 0)
		assertEqual(t, "card.left", left, 0)
		assertEqual(t, "card.odue", odue, 0)
		assertEqual(t, "card.odid", odid, 0)
		assertEqual(t, "card.flags", flags, 0)
		assertEqual(t, "card.data", data, "")
	}
	assertEqual(t, "card count", cardCount, 1)

	// Verify models JSON structure
	var modelsJSON string
	if err := db.QueryRow("SELECT models FROM col").Scan(&modelsJSON); err != nil {
		t.Fatalf("query models: %v", err)
	}
	var models map[string]interface{}
	if err := json.Unmarshal([]byte(modelsJSON), &models); err != nil {
		t.Fatalf("parse models: %v", err)
	}
	assertEqual(t, "models count", len(models), 1)
	model, ok := models["234567"].(map[string]interface{})
	if !ok {
		t.Fatal("model 234567 not found")
	}
	assertEqual(t, "model.name", model["name"], "foomodel")
	assertEqual(t, "model.type", model["type"], float64(0))
	assertEqual(t, "model.sortf", model["sortf"], float64(0))
	assertEqual(t, "model.usn", model["usn"], float64(-1))
	assertEqual(t, "model.latexsvg", model["latexsvg"], false)

	// Verify req
	req, ok := model["req"].([]interface{})
	if !ok || len(req) != 1 {
		t.Fatalf("model.req = %v, expected 1 entry", req)
	}
	reqEntry, ok := req[0].([]interface{})
	if !ok || len(reqEntry) != 3 {
		t.Fatalf("req entry = %v", reqEntry)
	}
	assertEqual(t, "req[0]", reqEntry[0], float64(0)) // template ord
	assertEqual(t, "req[1]", reqEntry[1], "all")      // type
	ords, ok := reqEntry[2].([]interface{})
	if !ok || len(ords) != 1 || ords[0] != float64(0) {
		t.Fatalf("req field ords = %v, want [0]", ords)
	}

	// Verify decks JSON
	var decksJSON string
	if err := db.QueryRow("SELECT decks FROM col").Scan(&decksJSON); err != nil {
		t.Fatalf("query decks: %v", err)
	}
	var decks map[string]interface{}
	if err := json.Unmarshal([]byte(decksJSON), &decks); err != nil {
		t.Fatalf("parse decks: %v", err)
	}
	assertEqual(t, "decks count", len(decks), 2) // Default + foodeck
	foodeck, ok := decks["123456"].(map[string]interface{})
	if !ok {
		t.Fatal("deck 123456 not found")
	}
	assertEqual(t, "deck.name", foodeck["name"], "foodeck")
	assertEqual(t, "deck.desc", foodeck["desc"], "")
	assertEqual(t, "deck.dyn", foodeck["dyn"], float64(0))
	assertEqual(t, "deck.conf", foodeck["conf"], float64(1))
	assertEqual(t, "deck.usn", foodeck["usn"], float64(-1))
	assertEqual(t, "deck.extendNew", foodeck["extendNew"], float64(0))
	assertEqual(t, "deck.extendRev", foodeck["extendRev"], float64(50))
}

// TestIntegration_CNModelMatchesPython validates multi-card model behavior.
func TestIntegration_CNModelMatchesPython(t *testing.T) {
	timestamp := time.Unix(fixedTimestamp, 0)
	path := filepath.Join(t.TempDir(), "go_cn.apkg")

	deck := NewDeck(123456, "chinese_deck")
	deck.AddNote(NewNote(testCNModel, []string{"中國", "中国", "China"}))
	deck.AddNote(NewNote(testCNModel, []string{"你好", "", "hello"}))

	if err := NewPackage([]*Deck{deck}).WriteToFile(path, WithTimestamp(timestamp)); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	db := extractDBFromAPKG(t, path)

	// Should have 2 notes
	var noteCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM notes").Scan(&noteCount); err != nil {
		t.Fatalf("count notes: %v", err)
	}
	assertEqual(t, "note count", noteCount, 2)

	// Note 1: both fields filled → 2 cards; Note 2: Simplified empty → 1 card
	// Total cards: 3
	var cardCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM cards").Scan(&cardCount); err != nil {
		t.Fatalf("count cards: %v", err)
	}
	assertEqual(t, "card count", cardCount, 3)

	// Verify the second note only has 1 card (ord 0 = Traditional only)
	rows, err := db.Query("SELECT ord FROM cards WHERE nid = (SELECT id FROM notes WHERE guid = ?)", GUIDFor("你好", "", "hello"))
	if err != nil {
		t.Fatalf("query cards: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var ords []int
	for rows.Next() {
		var ord int
		if err := rows.Scan(&ord); err != nil {
			t.Fatalf("scan ord: %v", err)
		}
		ords = append(ords, ord)
	}
	if len(ords) != 1 || ords[0] != 0 {
		t.Fatalf("expected 1 card with ord 0, got %v", ords)
	}
}

// TestIntegration_SuspendMatchesPython validates card suspension.
func TestIntegration_SuspendMatchesPython(t *testing.T) {
	timestamp := time.Unix(fixedTimestamp, 0)
	path := filepath.Join(t.TempDir(), "go_suspend.apkg")

	deck := NewDeck(123456, "suspend_deck")
	note := NewNote(testCNModel, []string{"中國", "中国", "China"})
	cards, err := note.Cards()
	if err != nil {
		t.Fatalf("Cards: %v", err)
	}
	cards[1].Suspend = true
	deck.AddNote(note)

	if err := NewPackage([]*Deck{deck}).WriteToFile(path, WithTimestamp(timestamp)); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	db := extractDBFromAPKG(t, path)

	// Should have 2 cards, one with queue=-1
	var cardCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM cards").Scan(&cardCount); err != nil {
		t.Fatalf("count cards: %v", err)
	}
	assertEqual(t, "card count", cardCount, 2)

	// Check queue values
	rows, err := db.Query("SELECT ord, queue FROM cards ORDER BY ord")
	if err != nil {
		t.Fatalf("query cards: %v", err)
	}
	defer func() { _ = rows.Close() }()

	type cardInfo struct{ ord, queue int }
	var cards_info []cardInfo
	for rows.Next() {
		var ci cardInfo
		if err := rows.Scan(&ci.ord, &ci.queue); err != nil {
			t.Fatalf("scan: %v", err)
		}
		cards_info = append(cards_info, ci)
	}
	if len(cards_info) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(cards_info))
	}
	assertEqual(t, "card 0 queue", cards_info[0].queue, 0)
	assertEqual(t, "card 1 queue", cards_info[1].queue, -1)
}

// TestIntegration_MultiDeckMatchesPython validates multi-deck packages.
func TestIntegration_MultiDeckMatchesPython(t *testing.T) {
	timestamp := time.Unix(fixedTimestamp, 0)
	path := filepath.Join(t.TempDir(), "go_multideck.apkg")

	deck1 := NewDeck(123456, "foodeck")
	deck2 := NewDeck(654321, "bardeck")
	note := NewNote(testModel, []string{"a", "b"})
	deck1.AddNote(note)
	deck2.AddNote(note)

	if err := NewPackage([]*Deck{deck1, deck2}).WriteToFile(path, WithTimestamp(timestamp)); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	db := extractDBFromAPKG(t, path)

	// Should have 2 notes (same note added to 2 decks)
	var noteCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM notes").Scan(&noteCount); err != nil {
		t.Fatalf("count notes: %v", err)
	}
	assertEqual(t, "note count", noteCount, 2)

	// Should have 2 cards (one per deck)
	var cardCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM cards").Scan(&cardCount); err != nil {
		t.Fatalf("count cards: %v", err)
	}
	assertEqual(t, "card count", cardCount, 2)

	// Verify decks
	var decksJSON string
	if err := db.QueryRow("SELECT decks FROM col").Scan(&decksJSON); err != nil {
		t.Fatalf("query decks: %v", err)
	}
	var decks map[string]interface{}
	if err := json.Unmarshal([]byte(decksJSON), &decks); err != nil {
		t.Fatalf("parse decks: %v", err)
	}
	assertEqual(t, "decks count", len(decks), 3) // Default + foodeck + bardeck
}

// TestIntegration_GUIDMatchesPython verifies Go GUIDs match Python GUIDs exactly.
func TestIntegration_GUIDMatchesPython(t *testing.T) {
	tests := []struct {
		fields   []string
		expected string
	}{
		{[]string{"a", "b"}, "q/([o$8RAO"},
		{[]string{"你好", "", "hello"}, "l8kHQP@iC]"},
		{[]string{"中國", "中国", "China"}, "E3]xZJOW$^"},
	}
	for _, tt := range tests {
		got := GUIDFor(tt.fields...)
		if got != tt.expected {
			t.Errorf("GUIDFor(%v) = %q, want %q", tt.fields, got, tt.expected)
		}
	}
}

// TestIntegration_APKGZipStructure verifies the ZIP structure is valid.
func TestIntegration_APKGZipStructure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "structure.apkg")

	deck := NewDeck(123456, "test")
	deck.AddNote(NewNote(BasicModel, []string{"Q", "A"}))

	if err := NewPackage([]*Deck{deck}).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	defer func() { _ = r.Close() }()

	// Must have collection.anki2 and media
	var hasCollection, hasMedia bool
	for _, f := range r.File {
		switch f.Name {
		case "collection.anki2":
			hasCollection = true
		case "media":
			hasMedia = true
		}
	}
	if !hasCollection {
		t.Error("missing collection.anki2 in apkg")
	}
	if !hasMedia {
		t.Error("missing media in apkg")
	}

	// media should be a JSON object
	for _, f := range r.File {
		if f.Name == "media" {
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("open media: %v", err)
			}
			var media map[string]string
			if err := json.NewDecoder(rc).Decode(&media); err != nil {
				_ = rc.Close()
				t.Fatalf("parse media JSON: %v", err)
			}
			if err := rc.Close(); err != nil {
				t.Logf("closing media entry: %v", err)
			}
			// No media files, so should be empty
			if len(media) != 0 {
				t.Errorf("media = %v, expected empty", media)
			}
		}
	}
}

// TestIntegration_MediaFilesInAPKG verifies media files are correctly included.
func TestIntegration_MediaFilesInAPKG(t *testing.T) {
	tmpDir := t.TempDir()
	mediaPath := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(mediaPath, []byte("test content"), 0644); err != nil {
		t.Fatalf("write media: %v", err)
	}

	apkgPath := filepath.Join(tmpDir, "media.apkg")
	deck := NewDeck(123456, "test")
	deck.AddNote(NewNote(BasicModel, []string{"Q", "A"}))

	if err := NewPackage([]*Deck{deck}, WithMediaFiles([]string{mediaPath})).WriteToFile(apkgPath); err != nil {
		t.Fatalf("WriteToFile: %v", err)
	}

	r, err := zip.OpenReader(apkgPath)
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	defer func() { _ = r.Close() }()

	// Verify media JSON maps 0 -> test.txt
	var mediaContent []byte
	var fileContent []byte
	for _, f := range r.File {
		if f.Name == "media" {
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("open media: %v", err)
			}
			mediaContent = make([]byte, f.UncompressedSize64)
			n, _ := rc.Read(mediaContent)
			mediaContent = mediaContent[:n]
			if err := rc.Close(); err != nil {
				t.Logf("closing media entry: %v", err)
			}
		}
		if f.Name == "0" {
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("open file 0: %v", err)
			}
			fileContent = make([]byte, f.UncompressedSize64)
			n, _ := rc.Read(fileContent)
			fileContent = fileContent[:n]
			if err := rc.Close(); err != nil {
				t.Logf("closing file entry: %v", err)
			}
		}
	}

	var media map[string]string
	if err := json.Unmarshal(mediaContent, &media); err != nil {
		t.Fatalf("parse media: %v", err)
	}
	assertEqual(t, "media count", len(media), 1)
	assertEqual(t, "media[0]", media["0"], "test.txt")
	assertEqual(t, "file content", string(fileContent), "test content")
}

func assertEqual(t *testing.T, name string, got, want interface{}) {
	t.Helper()
	if fmt.Sprintf("%v", got) != fmt.Sprintf("%v", want) {
		t.Errorf("%s: got %v (%T), want %v (%T)", name, got, got, want, want)
	}
}
