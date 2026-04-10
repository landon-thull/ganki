package ganki

var BasicModel = &Model{
	ID:   1559383000,
	Name: "Basic (genanki)",
	Fields: []Field{
		{Name: "Front", Font: "Arial"},
		{Name: "Back", Font: "Arial"},
	},
	Templates: []Template{
		{Name: "Card 1", QFmt: "{{Front}}", AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Back}}"},
	},
	CSS: ".card {\n font-family: arial;\n font-size: 20px;\n text-align: center;\n color: black;\n background-color: white;\n}\n",
}

var BasicAndReversedCardModel = &Model{
	ID:   1485830179,
	Name: "Basic (and reversed card) (genanki)",
	Fields: []Field{
		{Name: "Front", Font: "Arial"},
		{Name: "Back", Font: "Arial"},
	},
	Templates: []Template{
		{Name: "Card 1", QFmt: "{{Front}}", AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Back}}"},
		{Name: "Card 2", QFmt: "{{Back}}", AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Front}}"},
	},
	CSS: ".card {\n font-family: arial;\n font-size: 20px;\n text-align: center;\n color: black;\n background-color: white;\n}\n",
}

var BasicOptionalReversedCardModel = &Model{
	ID:   1382232460,
	Name: "Basic (optional reversed card) (genanki)",
	Fields: []Field{
		{Name: "Front", Font: "Arial"},
		{Name: "Back", Font: "Arial"},
		{Name: "Add Reverse", Font: "Arial"},
	},
	Templates: []Template{
		{Name: "Card 1", QFmt: "{{Front}}", AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Back}}"},
		{Name: "Card 2", QFmt: "{{#Add Reverse}}{{Back}}{{/Add Reverse}}", AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Front}}"},
	},
	CSS: ".card {\n font-family: arial;\n font-size: 20px;\n text-align: center;\n color: black;\n background-color: white;\n}\n",
}

var BasicTypeInTheAnswerModel = &Model{
	ID:   1305534440,
	Name: "Basic (type in the answer) (genanki)",
	Fields: []Field{
		{Name: "Front", Font: "Arial"},
		{Name: "Back", Font: "Arial"},
	},
	Templates: []Template{
		{Name: "Card 1", QFmt: "{{Front}}\n\n{{type:Back}}", AFmt: "{{Front}}\n\n<hr id=answer>\n\n{{type:Back}}"},
	},
	CSS: ".card {\n font-family: arial;\n font-size: 20px;\n text-align: center;\n color: black;\n background-color: white;\n}\n",
}

var ClozeModel = &Model{
	ID:        1550428389,
	Name:      "Cloze (genanki)",
	ModelType: ModelCloze,
	Fields: []Field{
		{Name: "Text", Font: "Arial"},
		{Name: "Back Extra", Font: "Arial"},
	},
	Templates: []Template{
		{Name: "Cloze", QFmt: "{{cloze:Text}}", AFmt: "{{cloze:Text}}<br>\n{{Back Extra}}"},
	},
	CSS: ".card {\n font-family: arial;\n font-size: 20px;\n text-align: center;\n color: black;\n background-color: white;\n}\n\n.cloze {\n font-weight: bold;\n color: blue;\n}\n.nightMode .cloze {\n color: lightblue;\n}",
}
