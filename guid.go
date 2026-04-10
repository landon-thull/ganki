package ganki

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"strings"
)

// base91Table is the character alphabet used for Anki's GUID encoding.
// This is NOT standard base91 — it's a specific 91-character alphabet used by Anki/genanki.
// Ported directly from genanki's util.py BASE91_TABLE.
var base91Table = []rune{
	'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm',
	'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z',
	'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M',
	'N', 'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z',
	'0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
	'!', '#', '$', '%', '&', '(', ')', '*', '+', ',', '-', '.', '/',
	':', ';', '<', '=', '>', '?', '@', '[', ']', '^', '_', '`', '{', '|', '}', '~',
}

// base91Base is the radix for the base91 encoding.
const base91Base = 91

// GUIDFor generates a globally unique identifier from the given values.
// The algorithm matches genanki's guid_for exactly:
//  1. Join values with "__"
//  2. SHA256 hash
//  3. Take first 8 bytes
//  4. Convert to big integer (big-endian)
//  5. Encode in Anki's custom base91
//
// If no values are provided, returns the GUID for an empty string.
func GUIDFor(values ...string) string {
	hashStr := strings.Join(values, "__")

	h := sha256.New()
	h.Write([]byte(hashStr))
	hashBytes := h.Sum(nil)[:8]

	// Convert first 8 bytes to big.Int (big-endian)
	hashInt := new(big.Int).SetBytes(hashBytes)

	// Encode in base91 by repeated division
	var reversed []rune
	base := big.NewInt(base91Base)
	zero := big.NewInt(0)
	mod := new(big.Int)

	for hashInt.Cmp(zero) > 0 {
		hashInt.DivMod(hashInt, base, mod)
		reversed = append(reversed, base91Table[mod.Int64()])
	}

	// Reverse to get the correct order
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}

	result := string(reversed)
	if result == "" {
		return ""
	}
	return result
}

// formatFields joins note fields with the unit separator character (0x1F),
// matching genanki's Note._format_fields().
func formatFields(fields []string) string {
	return strings.Join(fields, "\x1f")
}

// formatTags formats tags with leading/trailing spaces,
// matching genanki's Note._format_tags().
func formatTags(tags []string) string {
	return " " + strings.Join(tags, " ") + " "
}

// validateTag checks that a tag doesn't contain spaces.
func validateTag(tag string) error {
	if strings.Contains(tag, " ") {
		return fmt.Errorf("tag %q contains a space; this is not allowed", tag)
	}
	return nil
}

// validateTags checks all tags for spaces.
func validateTags(tags []string) error {
	for _, tag := range tags {
		if err := validateTag(tag); err != nil {
			return err
		}
	}
	return nil
}
