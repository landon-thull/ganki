package ganki

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

type Package struct {
	Decks      []*Deck
	MediaFiles []string
}

type PackageOption func(*packageConfig)

type packageConfig struct {
	timestamp  *time.Time
	mediaFiles []string
}

func WithTimestamp(t time.Time) PackageOption {
	return func(cfg *packageConfig) {
		tt := t
		cfg.timestamp = &tt
	}
}

func WithMediaFiles(files []string) PackageOption {
	return func(cfg *packageConfig) {
		cfg.mediaFiles = append([]string(nil), files...)
	}
}

func NewPackage(decks []*Deck, opts ...PackageOption) *Package {
	cfg := packageConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	return &Package{
		Decks:      append([]*Deck(nil), decks...),
		MediaFiles: append([]string(nil), cfg.mediaFiles...),
	}
}

func (p *Package) WriteToFile(path string, opts ...PackageOption) error {
	cfg := packageConfig{mediaFiles: append([]string(nil), p.MediaFiles...)}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	now := time.Now()
	timestamp := now
	if cfg.timestamp != nil {
		timestamp = *cfg.timestamp
	}

	sqliteFile, err := os.CreateTemp("", "ganki-*.collection.anki2")
	if err != nil {
		return err
	}
	sqlitePath := sqliteFile.Name()
	if err := sqliteFile.Close(); err != nil {
		_ = os.Remove(sqlitePath) //nolint:errcheck
		return err
	}
	defer func() { _ = os.Remove(sqlitePath) }()

	db, err := sql.Open("sqlite", sqlitePath)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	if err := execMulti(db, apkgSchema); err != nil {
		return err
	}
	if err := execMulti(db, apkgCol); err != nil {
		return err
	}

	idGen := NewIDGenerator(timestamp.UnixMilli())
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback() //nolint:errcheck
		}
	}()

	for _, deck := range p.Decks {
		if deck == nil {
			return fmt.Errorf("package contains nil deck")
		}
		if err := deck.writeToDB(tx, timestamp.Unix(), idGen); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true

	if err := db.Close(); err != nil {
		return err
	}

	return writeAPKG(path, sqlitePath, cfg.mediaFiles)
}

func writeAPKG(path string, sqlitePath string, mediaFiles []string) error {
	zipFile, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = zipFile.Close() }()

	zw := zip.NewWriter(zipFile)
	defer func() { _ = zw.Close() }()

	if err := addFileToZip(zw, "collection.anki2", sqlitePath); err != nil {
		return err
	}

	uniqueMedia := dedupeStrings(mediaFiles)
	mediaMap := make(map[string]string, len(uniqueMedia))
	for i, mediaPath := range uniqueMedia {
		index := strconv.Itoa(i)
		mediaMap[index] = filepath.Base(mediaPath)
		if err := addFileToZip(zw, index, mediaPath); err != nil {
			return err
		}
	}

	mediaJSON, err := json.Marshal(mediaMap)
	if err != nil {
		return err
	}
	writer, err := zw.Create("media")
	if err != nil {
		return err
	}
	if _, err := writer.Write(mediaJSON); err != nil {
		return err
	}

	return nil
}

func addFileToZip(zw *zip.Writer, name string, filePath string) error {
	writer, err := zw.Create(name)
	if err != nil {
		return err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	_, err = io.Copy(writer, file)
	return err
}

func dedupeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
