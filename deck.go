package ganki

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

type Deck struct {
	ID          int64
	Name        string
	Description string
	Notes       []*Note
	Models      map[int64]*Model
}

type DeckOption func(*deckConfig)

type deckConfig struct {
	description string
}

func WithDescription(description string) DeckOption {
	return func(cfg *deckConfig) {
		cfg.description = description
	}
}

func NewDeck(id int64, name string, opts ...DeckOption) *Deck {
	cfg := deckConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	return &Deck{
		ID:          id,
		Name:        name,
		Description: cfg.description,
		Notes:       []*Note{},
		Models:      make(map[int64]*Model),
	}
}

func (d *Deck) AddNote(n *Note) {
	if n == nil {
		return
	}
	d.Notes = append(d.Notes, n)
}

func (d *Deck) AddModel(m *Model) {
	if m == nil {
		return
	}
	if d.Models == nil {
		d.Models = make(map[int64]*Model)
	}
	d.Models[m.ID] = m
}

func (d *Deck) ToJSON() map[string]interface{} {
	return map[string]interface{}{
		"collapsed": false,
		"conf":      1,
		"desc":      d.Description,
		"dyn":       0,
		"extendNew": 0,
		"extendRev": 50,
		"id":        d.ID,
		"lrnToday":  []interface{}{163, 2},
		"mod":       int64(1425278051),
		"name":      d.Name,
		"newToday":  []interface{}{163, 2},
		"revToday":  []interface{}{163, 0},
		"timeToday": []interface{}{163, 23598},
		"usn":       -1,
	}
}

func (d *Deck) writeToDB(tx *sql.Tx, timestamp int64, idGen *IDGenerator) error {
	if d.Name == "" {
		return errors.New("deck name must not be empty")
	}

	decks, err := readJSONMap(tx, "SELECT decks FROM col")
	if err != nil {
		return err
	}
	decks[strconv.FormatInt(d.ID, 10)] = d.ToJSON()
	if err := writeJSONMap(tx, "UPDATE col SET decks = ?", decks); err != nil {
		return err
	}

	models, err := readJSONMap(tx, "SELECT models FROM col")
	if err != nil {
		return err
	}
	for _, note := range d.Notes {
		if note == nil || note.Model == nil {
			continue
		}
		d.AddModel(note.Model)
	}
	for _, model := range d.Models {
		if model == nil {
			continue
		}
		models[strconv.FormatInt(model.ID, 10)] = model.ToJSON(timestamp, d.ID)
	}
	if err := writeJSONMap(tx, "UPDATE col SET models = ?", models); err != nil {
		return err
	}

	for _, note := range d.Notes {
		if note == nil {
			return fmt.Errorf("deck %q contains nil note", d.Name)
		}
		if err := note.writeToDB(tx, timestamp, d.ID, idGen); err != nil {
			return err
		}
	}

	return nil
}

func readJSONMap(tx *sql.Tx, query string) (map[string]interface{}, error) {
	var raw string
	if err := tx.QueryRow(query).Scan(&raw); err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	if raw == "" {
		return result, nil
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, err
	}
	return result, nil
}

func writeJSONMap(tx *sql.Tx, query string, value map[string]interface{}) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = tx.Exec(query, string(encoded))
	return err
}
