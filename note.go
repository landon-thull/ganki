package ganki

import (
	"database/sql"
	"fmt"
	"regexp"
	"sort"
)

var (
	clozeTemplateFieldPattern       = regexp.MustCompile(`{{[^}]*?cloze:(?:[^}]?:)*(.+?)}}`)
	clozeTemplateLegacyFieldPattern = regexp.MustCompile(`<%cloze:(.+?)%>`)
	clozeOrdinalPattern             = regexp.MustCompile(`(?s){{c(\d+)::.+?}}`)
)

type Note struct {
	Model     *Model
	Fields    []string
	SortField string
	Tags      []string
	GUID_     string
	Due       int
	cards     []*Card
}

type NoteOption func(*Note)

func WithSortField(sf string) NoteOption { return func(n *Note) { n.SortField = sf } }
func WithTags(tags []string) NoteOption  { return func(n *Note) { n.Tags = tags } }
func WithGUID(g string) NoteOption       { return func(n *Note) { n.GUID_ = g } }
func WithDue(d int) NoteOption           { return func(n *Note) { n.Due = d } }

func NewNote(model *Model, fields []string, opts ...NoteOption) *Note {
	n := &Note{
		Model:  model,
		Fields: append([]string(nil), fields...),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(n)
		}
	}
	return n
}

func (n *Note) GetSortField() string {
	if n == nil {
		return ""
	}
	if n.SortField != "" {
		return n.SortField
	}
	if n.Model == nil || n.Model.SortFieldIndex < 0 || n.Model.SortFieldIndex >= len(n.Fields) {
		return ""
	}
	return n.Fields[n.Model.SortFieldIndex]
}

func (n *Note) GetGUID() string {
	if n == nil {
		return ""
	}
	if n.GUID_ != "" {
		return n.GUID_
	}
	return GUIDFor(n.Fields...)
}

func (n *Note) Cards() ([]*Card, error) {
	if n == nil {
		return nil, fmt.Errorf("note is nil")
	}
	if n.Model == nil {
		return nil, fmt.Errorf("note model is nil")
	}
	if n.cards != nil {
		return n.cards, nil
	}

	switch n.Model.ModelType {
	case ModelFrontBack:
		cards, err := n.frontBackCards()
		if err != nil {
			return nil, err
		}
		n.cards = cards
		return n.cards, nil
	case ModelCloze:
		n.cards = n.clozeCards()
		return n.cards, nil
	default:
		return nil, fmt.Errorf("unsupported model type: %d", n.Model.ModelType)
	}
}

func (n *Note) frontBackCards() ([]*Card, error) {
	reqs, err := n.Model.Req()
	if err != nil {
		return nil, err
	}

	var cards []*Card
	for _, req := range reqs {
		include := false
		switch req.Type {
		case "all":
			include = true
			for _, ord := range req.FieldOrds {
				if ord < 0 || ord >= len(n.Fields) || n.Fields[ord] == "" {
					include = false
					break
				}
			}
		case "any":
			for _, ord := range req.FieldOrds {
				if ord >= 0 && ord < len(n.Fields) && n.Fields[ord] != "" {
					include = true
					break
				}
			}
		}
		if include {
			cards = append(cards, &Card{Ord: req.TemplateOrd})
		}
	}
	return cards, nil
}

func (n *Note) clozeCards() []*Card {
	cardOrds := make(map[int]struct{})
	if len(n.Model.Templates) == 0 {
		return []*Card{{Ord: 0}}
	}

	fieldNames := make(map[string]struct{})
	for _, match := range clozeTemplateFieldPattern.FindAllStringSubmatch(n.Model.Templates[0].QFmt, -1) {
		if len(match) > 1 {
			fieldNames[match[1]] = struct{}{}
		}
	}
	for _, match := range clozeTemplateLegacyFieldPattern.FindAllStringSubmatch(n.Model.Templates[0].QFmt, -1) {
		if len(match) > 1 {
			fieldNames[match[1]] = struct{}{}
		}
	}

	for fieldName := range fieldNames {
		fieldIndex := -1
		for i, field := range n.Model.Fields {
			if field.Name == fieldName {
				fieldIndex = i
				break
			}
		}

		fieldValue := ""
		if fieldIndex >= 0 && fieldIndex < len(n.Fields) {
			fieldValue = n.Fields[fieldIndex]
		}

		for _, match := range clozeOrdinalPattern.FindAllStringSubmatch(fieldValue, -1) {
			if len(match) <= 1 {
				continue
			}
			var ord int
			if _, err := fmt.Sscanf(match[1], "%d", &ord); err == nil && ord > 0 {
				cardOrds[ord-1] = struct{}{}
			}
		}
	}

	if len(cardOrds) == 0 {
		cardOrds[0] = struct{}{}
	}

	ords := make([]int, 0, len(cardOrds))
	for ord := range cardOrds {
		ords = append(ords, ord)
	}
	sort.Ints(ords)

	cards := make([]*Card, 0, len(ords))
	for _, ord := range ords {
		cards = append(cards, &Card{Ord: ord})
	}
	return cards
}

func (n *Note) writeToDB(tx *sql.Tx, timestamp int64, deckID int64, idGen *IDGenerator) error {
	if n == nil {
		return fmt.Errorf("note is nil")
	}
	if n.Model == nil {
		return fmt.Errorf("note model is nil")
	}
	if len(n.Fields) != len(n.Model.Fields) {
		return fmt.Errorf("note has %d fields, but model %q expects %d", len(n.Fields), n.Model.Name, len(n.Model.Fields))
	}
	if err := validateTags(n.Tags); err != nil {
		return err
	}

	cards, err := n.Cards()
	if err != nil {
		return err
	}

	noteID := idGen.Next()
	if _, err := tx.Exec(`INSERT INTO notes VALUES(?,?,?,?,?,?,?,?,?,?,?);`,
		noteID,
		n.GetGUID(),
		n.Model.ID,
		timestamp,
		-1,
		formatTags(n.Tags),
		formatFields(n.Fields),
		n.GetSortField(),
		0,
		0,
		"",
	); err != nil {
		return err
	}

	for _, card := range cards {
		if err := card.writeToDB(tx, timestamp, deckID, noteID, idGen, n.Due); err != nil {
			return err
		}
	}

	return nil
}
