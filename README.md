# ganki

A Go library for generating Anki `.apkg` files. ganki is functionally identical to the Python library [genanki](https://github.com/kerrickstaley/genanki) (v0.13.1), producing `.apkg` files that can be imported by Anki.

[![Go Reference](https://pkg.go.dev/badge/github.com/landon-thull/ganki.svg)](https://pkg.go.dev/github.com/landon-thull/ganki)
[![CI](https://github.com/landon-thull/ganki/actions/workflows/ci.yml/badge.svg)](https://github.com/landon-thull/ganki/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/landon-thull/ganki)](https://goreportcard.com/report/github.com/landon-thull/ganki)

## Installation

```bash
go get github.com/landon-thull/ganki
```

## Quick Start

```go
package main

import (
	"fmt"
	"log"

	"github.com/landon-thull/ganki"
)

func main() {
	// Create a model
	model := &ganki.Model{
		ID:   1559383000,
		Name: "Basic (genanki)",
		Fields: []ganki.Field{
			{Name: "Front", Font: "Arial"},
			{Name: "Back", Font: "Arial"},
		},
		Templates: []ganki.Template{
			{Name: "Card 1", QFmt: "{{Front}}", AFmt: "{{FrontSide}}\n\n<hr id=answer>\n\n{{Back}}"},
		},
		CSS: `.card {
 font-family: arial;
 font-size: 20px;
 text-align: center;
 color: black;
 background-color: white;
}
`,
	}

	// Create notes
	note := ganki.NewNote(model, []string{"What is 2+2?", "4"})

	// Create a deck
	deck := ganki.NewDeck(123456, "My Deck")
	deck.AddNote(note)

	// Create a package and write to file
	pkg := ganki.NewPackage([]*ganki.Deck{deck})
	if err := pkg.WriteToFile("output.apkg"); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Created output.apkg")
}
```

## Built-in Models

ganki provides the same built-in models as genanki:

```go
ganki.BasicModel                       // Basic (genanki)
ganki.BasicAndReversedCardModel        // Basic (and reversed card) (genanki)
ganki.BasicOptionalReversedCardModel   // Basic (optional reversed card) (genanki)
ganki.BasicTypeInTheAnswerModel        // Basic (type in the answer) (genanki)
ganki.ClozeModel                       // Cloze (genanki)
```

## GUID Generation

Use `GUIDFor` to generate deterministic GUIDs from field values:

```go
guid := ganki.GUIDFor("field1", "field2")
```

This is useful when you need consistent GUIDs for the same note content.

## Development

### Prerequisites

- Go 1.26+

### Running Tests

```bash
# Run all tests
make test

# Run tests with verbose output
make test-verbose

# Run tests with race detection
make test-race
```

### Linting

```bash
# Run linter
make lint

# Fix linting issues automatically
make lint-fix
```

### Security

```bash
# Run security scan
make security
```

### Building

```bash
# Build the library
make build

# Run go vet
make vet
```

### Cleanup

```bash
# Remove build artifacts
make clean

# Clean up module cache
make tidy-all
```

## License

MIT License - see LICENSE file for details.
