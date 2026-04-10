package ganki

import (
	"errors"
	"strconv"
	"strings"
	"sync"
)

const (
	defaultFieldFont = "Liberation Sans"
	defaultFieldSize = 20
	modelReqSentinel = "SeNtInEl"
)

var modelReqErrorCache sync.Map

type Field struct {
	Name   string
	Font   string
	Media  []string
	RTL    bool
	Size   int
	Sticky bool
}

type Template struct {
	Name  string
	QFmt  string
	AFmt  string
	BAFmt string
	BQFmt string
	BFont string
	BSize int
	DID   *int64
}

type ReqEntry struct {
	TemplateOrd int
	Type        string
	FieldOrds   []int
}

type Model struct {
	ID             int64
	Name           string
	Fields         []Field
	Templates      []Template
	CSS            string
	ModelType      ModelType
	LatexPre       string
	LatexPost      string
	SortFieldIndex int
	reqOnce        sync.Once
	reqCache       []ReqEntry
}

func (m *Model) Req() ([]ReqEntry, error) {
	m.reqOnce.Do(func() {
		req, err := m.computeReq()
		if err != nil {
			modelReqErrorCache.Store(m, err)
			return
		}
		m.reqCache = req
		modelReqErrorCache.Delete(m)
	})

	if err, ok := modelReqErrorCache.Load(m); ok {
		return nil, err.(error)
	}

	return append([]ReqEntry(nil), m.reqCache...), nil
}

func (m *Model) ToJSON(timestamp int64, deckID int64) map[string]any {
	reqEntries, _ := m.Req()

	latexPre := m.LatexPre
	if latexPre == "" {
		latexPre = DefaultLatexPre
	}

	latexPost := m.LatexPost
	if latexPost == "" {
		latexPost = DefaultLatexPost
	}

	fields := make([]any, 0, len(m.Fields))
	for i, field := range m.Fields {
		font := field.Font
		if font == "" {
			font = defaultFieldFont
		}

		size := field.Size
		if size == 0 {
			size = defaultFieldSize
		}

		media := append([]string{}, field.Media...)
		if media == nil {
			media = []string{}
		}

		fields = append(fields, map[string]any{
			"name":   field.Name,
			"ord":    i,
			"font":   font,
			"media":  media,
			"rtl":    field.RTL,
			"size":   size,
			"sticky": field.Sticky,
		})
	}

	templates := make([]any, 0, len(m.Templates))
	for i, tmpl := range m.Templates {
		var did any
		if tmpl.DID != nil {
			did = *tmpl.DID
		}

		templates = append(templates, map[string]any{
			"name":  tmpl.Name,
			"qfmt":  tmpl.QFmt,
			"afmt":  tmpl.AFmt,
			"ord":   i,
			"bafmt": tmpl.BAFmt,
			"bqfmt": tmpl.BQFmt,
			"bfont": tmpl.BFont,
			"bsize": tmpl.BSize,
			"did":   did,
		})
	}

	req := make([]any, 0, len(reqEntries))
	for _, entry := range reqEntries {
		fieldOrds := make([]any, 0, len(entry.FieldOrds))
		for _, ord := range entry.FieldOrds {
			fieldOrds = append(fieldOrds, ord)
		}

		req = append(req, []any{entry.TemplateOrd, entry.Type, fieldOrds})
	}

	return map[string]any{
		"css":       m.CSS,
		"did":       deckID,
		"flds":      fields,
		"id":        strconv.FormatInt(m.ID, 10),
		"latexPost": latexPost,
		"latexPre":  latexPre,
		"latexsvg":  false,
		"mod":       int(timestamp),
		"name":      m.Name,
		"req":       req,
		"sortf":     m.SortFieldIndex,
		"tags":      []any{},
		"tmpls":     templates,
		"type":      int(m.ModelType),
		"usn":       -1,
		"vers":      []any{},
	}
}

func (m *Model) computeReq() ([]ReqEntry, error) {
	fieldNames := make([]string, len(m.Fields))
	for i, field := range m.Fields {
		fieldNames[i] = field.Name
	}

	req := make([]ReqEntry, 0, len(m.Templates))
	for templateOrd, tmpl := range m.Templates {
		requiredFields := make([]int, 0, len(fieldNames))

		for fieldOrd, fieldName := range fieldNames {
			fieldValues := make(map[string]string, len(fieldNames))
			for _, name := range fieldNames {
				fieldValues[name] = modelReqSentinel
			}
			fieldValues[fieldName] = ""

			rendered := MustacheRender(tmpl.QFmt, fieldValues)
			if !strings.Contains(rendered, modelReqSentinel) {
				requiredFields = append(requiredFields, fieldOrd)
			}
		}

		if len(requiredFields) > 0 {
			req = append(req, ReqEntry{TemplateOrd: templateOrd, Type: "all", FieldOrds: requiredFields})
			continue
		}

		for fieldOrd, fieldName := range fieldNames {
			fieldValues := make(map[string]string, len(fieldNames))
			for _, name := range fieldNames {
				fieldValues[name] = ""
			}
			fieldValues[fieldName] = modelReqSentinel

			rendered := MustacheRender(tmpl.QFmt, fieldValues)
			if strings.Contains(rendered, modelReqSentinel) {
				requiredFields = append(requiredFields, fieldOrd)
			}
		}

		if len(requiredFields) == 0 {
			return nil, errors.New("model has no required fields for template")
		}

		req = append(req, ReqEntry{TemplateOrd: templateOrd, Type: "any", FieldOrds: requiredFields})
	}

	return req, nil
}
