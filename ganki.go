// Package ganki provides a Go library for generating Anki .apkg files.
//
// ganki is functionally identical to the Python library genanki (v0.13.1),
// producing .apkg files that can be imported by Anki.
//
// # Quick Start
//
// Create a model, notes, deck, and package:
//
//	model := &ganki.Model{
//	    ID:   1559383000,
//	    Name: "Basic (genanki)",
//	    Fields: []ganki.Field{
//	        {Name: "Front", Font: "Arial"},
//	        {Name: "Back", Font: "Arial"},
//	    },
//	    Templates: []ganki.Template{
//	        {Name: "Card 1", QFmt: "{{Front}}", AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Back}}"},
//	    },
//	    CSS: ".card {\n font-family: arial;\n font-size: 20px;\n text-align: center;\n color: black;\n background-color: white;\n}\n",
//	}
//
//	note := ganki.NewNote(model, []string{"What is 2+2?", "4"})
//
//	deck := ganki.NewDeck(123456, "My Deck")
//	deck.AddNote(note)
//
//	pkg := ganki.NewPackage([]*ganki.Deck{deck})
//	if err := pkg.WriteToFile("output.apkg"); err != nil {
//	    log.Fatal(err)
//	}
//
// # Built-in Models
//
// ganki provides the same built-in models as genanki:
//
//	ganki.BasicModel                       // Basic (genanki)
//	ganki.BasicAndReversedCardModel        // Basic (and reversed card) (genanki)
//	ganki.BasicOptionalReversedCardModel   // Basic (optional reversed card) (genanki)
//	ganki.BasicTypeInTheAnswerModel        // Basic (type in the answer) (genanki)
//	ganki.ClozeModel                       // Cloze (genanki)
//
// # GUID Generation
//
// Use [GUIDFor] to generate deterministic GUIDs from field values:
//
//	guid := ganki.GUIDFor("field1", "field2")
package ganki

// ModelType represents the type of an Anki note model.
type ModelType int

const (
	// ModelFrontBack is the standard front/back card model (type 0).
	ModelFrontBack ModelType = 0
	// ModelCloze is the cloze deletion model (type 1).
	ModelCloze ModelType = 1
)

// DefaultLatexPre is the default LaTeX preamble used by Anki models.
var DefaultLatexPre = "\\documentclass[12pt]{article}\n\\special{papersize=3in,5in}\n\\usepackage[utf8]{inputenc}\n" +
	"\\usepackage{amssymb,amsmath}\n\\pagestyle{empty}\n\\setlength{\\parindent}{0in}\n" +
	"\\begin{document}\n"

// DefaultLatexPost is the default LaTeX postamble used by Anki models.
var DefaultLatexPost = "\\end{document}"
