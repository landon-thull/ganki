package ganki

import (
	"database/sql"
)

// Card represents a single card within an Anki note.
// Each card corresponds to a template in the note's model.
type Card struct {
	// Ord is the card ordinal (0-based), corresponding to the template index.
	Ord int

	// Suspend indicates whether the card should be suspended when imported.
	// Suspended cards have queue=-1 instead of queue=0.
	Suspend bool
}

// writeToDB inserts the card into the cards table of the Anki collection database.
// This matches genanki's Card.write_to_db exactly.
func (c *Card) writeToDB(tx *sql.Tx, timestamp int64, deckID int64, noteID int64, idGen *IDGenerator, due int) error {
	queue := 0
	if c.Suspend {
		queue = -1
	}

	_, err := tx.Exec(`INSERT INTO cards VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		idGen.Next(), // id
		noteID,       // nid
		deckID,       // did
		c.Ord,        // ord
		timestamp,    // mod (int(timestamp) in Python)
		-1,           // usn
		0,            // type (0=non-cloze)
		queue,        // queue (-1=suspended, 0=new)
		due,          // due
		0,            // ivl
		0,            // factor
		0,            // reps
		0,            // lapses
		0,            // left
		0,            // odue
		0,            // odid
		0,            // flags
		"",           // data
	)
	return err
}
