package ganki

import (
	"database/sql"
	"encoding/json"
	"reflect"
	"testing"

	_ "modernc.org/sqlite"
)

func TestDeckToJSON(t *testing.T) {
	deck := NewDeck(123, "Test Deck", WithDescription("desc"))

	want := map[string]interface{}{
		"collapsed": false,
		"conf":      1,
		"desc":      "desc",
		"dyn":       0,
		"extendNew": 0,
		"extendRev": 50,
		"id":        int64(123),
		"lrnToday":  []interface{}{163, 2},
		"mod":       int64(1425278051),
		"name":      "Test Deck",
		"newToday":  []interface{}{163, 2},
		"revToday":  []interface{}{163, 0},
		"timeToday": []interface{}{163, 23598},
		"usn":       -1,
	}

	if got := deck.ToJSON(); !reflect.DeepEqual(got, want) {
		t.Fatalf("ToJSON() = %#v, want %#v", got, want)
	}
}

func TestDeckWriteToDB(t *testing.T) {
	db := openTestSQLite(t)
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Begin() error = %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })

	deck := NewDeck(123, "Test Deck", WithDescription("desc"))
	if err := deck.writeToDB(tx, 1700000000, NewIDGenerator(1700000000000)); err != nil {
		t.Fatalf("writeToDB() error = %v", err)
	}

	var decksJSON string
	if err := tx.QueryRow("SELECT decks FROM col").Scan(&decksJSON); err != nil {
		t.Fatalf("Scan decks error = %v", err)
	}

	var decks map[string]interface{}
	if err := json.Unmarshal([]byte(decksJSON), &decks); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	rawDeck, ok := decks["123"]
	if !ok {
		t.Fatalf("deck id 123 missing from decks JSON: %#v", decks)
	}

	got, ok := rawDeck.(map[string]interface{})
	if !ok {
		t.Fatalf("deck JSON type = %T, want map[string]interface{}", rawDeck)
	}

	if got["name"] != "Test Deck" {
		t.Fatalf("deck name = %v, want %q", got["name"], "Test Deck")
	}
	if got["desc"] != "desc" {
		t.Fatalf("deck desc = %v, want %q", got["desc"], "desc")
	}
}

func openTestSQLite(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := execMulti(db, apkgSchema); err != nil {
		t.Fatalf("execMulti(apkgSchema) error = %v", err)
	}
	if err := execMulti(db, apkgCol); err != nil {
		t.Fatalf("execMulti(apkgCol) error = %v", err)
	}

	return db
}
