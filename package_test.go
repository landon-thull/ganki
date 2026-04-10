package ganki

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestPackageSingleDeck(t *testing.T) {
	path := filepath.Join(t.TempDir(), "single.apkg")
	deck := NewDeck(1, "single")
	deck.AddNote(NewNote(BasicModel, []string{"front", "back"}))

	if err := NewPackage([]*Deck{deck}).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile() error = %v", err)
	}

	entries := zipEntryNames(t, path)
	if !contains(entries, "collection.anki2") {
		t.Fatalf("zip missing collection.anki2: %v", entries)
	}
	if !contains(entries, "media") {
		t.Fatalf("zip missing media: %v", entries)
	}
}

func TestPackageMultiDeck(t *testing.T) {
	path := filepath.Join(t.TempDir(), "multi.apkg")

	deck1 := NewDeck(1, "deck1")
	deck1.AddNote(NewNote(BasicModel, []string{"front1", "back1"}))

	deck2 := NewDeck(2, "deck2")
	deck2.AddNote(NewNote(BasicModel, []string{"front2", "back2"}))

	if err := NewPackage([]*Deck{deck1, deck2}).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile() error = %v", err)
	}

	db := extractDBFromAPKG(t, path)
	defer func() { _ = db.Close() }()

	var decksJSON string
	if err := db.QueryRow("SELECT decks FROM col").Scan(&decksJSON); err != nil {
		t.Fatalf("Scan decks error = %v", err)
	}

	var decks map[string]interface{}
	if err := json.Unmarshal([]byte(decksJSON), &decks); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if _, ok := decks["1"]; !ok {
		t.Fatalf("deck 1 missing from decks JSON: %#v", decks)
	}
	if _, ok := decks["2"]; !ok {
		t.Fatalf("deck 2 missing from decks JSON: %#v", decks)
	}
}

func TestPackageMediaFiles(t *testing.T) {
	dir := t.TempDir()
	media1 := filepath.Join(dir, "a.txt")
	media2 := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(media1, []byte("a"), 0o644); err != nil {
		t.Fatalf("WriteFile(media1) error = %v", err)
	}
	if err := os.WriteFile(media2, []byte("b"), 0o644); err != nil {
		t.Fatalf("WriteFile(media2) error = %v", err)
	}

	path := filepath.Join(dir, "media.apkg")
	deck := NewDeck(1, "media")
	deck.AddNote(NewNote(BasicModel, []string{"front", "back"}))

	if err := NewPackage([]*Deck{deck}, WithMediaFiles([]string{media1, media2, media1})).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile() error = %v", err)
	}

	entries := zipEntryNames(t, path)
	for _, name := range []string{"media", "0", "1"} {
		if !contains(entries, name) {
			t.Fatalf("zip missing %q: %v", name, entries)
		}
	}

	mediaJSON := readZipEntry(t, path, "media")
	var media map[string]string
	if err := json.Unmarshal(mediaJSON, &media); err != nil {
		t.Fatalf("json.Unmarshal(media) error = %v", err)
	}
	if len(media) != 2 {
		t.Fatalf("len(media) = %d, want 2", len(media))
	}
	if media["0"] != "a.txt" || media["1"] != "b.txt" {
		t.Fatalf("media map = %#v, want indexes for a.txt and b.txt", media)
	}
}

func TestPackageSQLiteContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "content.apkg")
	deck := NewDeck(1, "content")
	deck.AddNote(NewNote(BasicModel, []string{"front1", "back1"}))
	deck.AddNote(NewNote(BasicAndReversedCardModel, []string{"front2", "back2"}))

	if err := NewPackage([]*Deck{deck}).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile() error = %v", err)
	}

	db := extractDBFromAPKG(t, path)
	defer func() { _ = db.Close() }()

	var notesCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM notes").Scan(&notesCount); err != nil {
		t.Fatalf("COUNT(notes) error = %v", err)
	}
	if notesCount != 2 {
		t.Fatalf("notes count = %d, want 2", notesCount)
	}

	var cardsCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM cards").Scan(&cardsCount); err != nil {
		t.Fatalf("COUNT(cards) error = %v", err)
	}
	if cardsCount != 3 {
		t.Fatalf("cards count = %d, want 3", cardsCount)
	}
}

func TestPackageCardSuspend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "suspend.apkg")
	deck := NewDeck(1, "suspend")
	note := NewNote(BasicModel, []string{"front", "back"})
	cards, err := note.Cards()
	if err != nil {
		t.Fatalf("Cards() error = %v", err)
	}
	cards[0].Suspend = true
	deck.AddNote(note)

	if err := NewPackage([]*Deck{deck}).WriteToFile(path); err != nil {
		t.Fatalf("WriteToFile() error = %v", err)
	}

	db := extractDBFromAPKG(t, path)
	defer func() { _ = db.Close() }()

	var queue int
	if err := db.QueryRow("SELECT queue FROM cards LIMIT 1").Scan(&queue); err != nil {
		t.Fatalf("SELECT queue error = %v", err)
	}
	if queue != -1 {
		t.Fatalf("queue = %d, want -1", queue)
	}
}

func TestPackageDeterministic(t *testing.T) {
	timestamp := time.Unix(1700000000, 0)
	path1 := filepath.Join(t.TempDir(), "one.apkg")
	path2 := filepath.Join(t.TempDir(), "two.apkg")

	buildDeck := func() *Deck {
		deck := NewDeck(1, "deterministic")
		deck.AddNote(NewNote(BasicModel, []string{"front", "back"}))
		return deck
	}

	if err := NewPackage([]*Deck{buildDeck()}).WriteToFile(path1, WithTimestamp(timestamp)); err != nil {
		t.Fatalf("WriteToFile(path1) error = %v", err)
	}
	if err := NewPackage([]*Deck{buildDeck()}).WriteToFile(path2, WithTimestamp(timestamp)); err != nil {
		t.Fatalf("WriteToFile(path2) error = %v", err)
	}

	db1 := extractDBFromAPKG(t, path1)
	defer func() { _ = db1.Close() }()
	db2 := extractDBFromAPKG(t, path2)
	defer func() { _ = db2.Close() }()

	ids1 := fetchIDs(t, db1)
	ids2 := fetchIDs(t, db2)
	if len(ids1) != len(ids2) {
		t.Fatalf("id lengths differ: %v vs %v", ids1, ids2)
	}
	for i := range ids1 {
		if ids1[i] != ids2[i] {
			t.Fatalf("ids differ: %v vs %v", ids1, ids2)
		}
	}
}

func extractDBFromAPKG(t *testing.T, apkgPath string) *sql.DB {
	t.Helper()

	reader, err := zip.OpenReader(apkgPath)
	if err != nil {
		t.Fatalf("zip.OpenReader() error = %v", err)
	}
	t.Cleanup(func() { _ = reader.Close() })

	tempPath := filepath.Join(t.TempDir(), "collection.anki2")
	for _, file := range reader.File {
		if file.Name != "collection.anki2" {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatalf("file.Open() error = %v", err)
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("ReadAll(collection.anki2) error = %v", err)
		}
		if err := os.WriteFile(tempPath, data, 0o644); err != nil {
			t.Fatalf("WriteFile(collection.anki2) error = %v", err)
		}

		db, err := sql.Open("sqlite", tempPath)
		if err != nil {
			t.Fatalf("sql.Open() error = %v", err)
		}
		return db
	}

	t.Fatalf("collection.anki2 missing from %s", apkgPath)
	return nil
}

func zipEntryNames(t *testing.T, apkgPath string) []string {
	t.Helper()
	reader, err := zip.OpenReader(apkgPath)
	if err != nil {
		t.Fatalf("zip.OpenReader() error = %v", err)
	}
	defer func() { _ = reader.Close() }()

	names := make([]string, 0, len(reader.File))
	for _, file := range reader.File {
		names = append(names, file.Name)
	}
	sort.Strings(names)
	return names
}

func readZipEntry(t *testing.T, apkgPath string, entryName string) []byte {
	t.Helper()
	reader, err := zip.OpenReader(apkgPath)
	if err != nil {
		t.Fatalf("zip.OpenReader() error = %v", err)
	}
	defer func() { _ = reader.Close() }()

	for _, file := range reader.File {
		if file.Name != entryName {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatalf("file.Open() error = %v", err)
		}
		defer func() { _ = rc.Close() }()
		data, err := io.ReadAll(rc)
		if err != nil {
			t.Fatalf("ReadAll(%s) error = %v", entryName, err)
		}
		return data
	}

	t.Fatalf("entry %q missing from zip", entryName)
	return nil
}

func fetchIDs(t *testing.T, db *sql.DB) []int64 {
	t.Helper()
	var ids []int64

	rows, err := db.Query("SELECT id FROM notes UNION ALL SELECT id FROM cards ORDER BY id")
	if err != nil {
		t.Fatalf("Query(ids) error = %v", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("rows.Scan() error = %v", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows.Err() error = %v", err)
	}
	return ids
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
