package challenge

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

const currentSchemaVersion = 1

type challengeFile struct {
	SchemaVersion int         `json:"schema_version"`
	Challenges    []Challenge `json:"challenges"`
}

// Catalog is a read-only collection of challenges loaded from JSON files.
type Catalog struct {
	challenges []Challenge
	byID       map[string]Challenge
	files      int
}

// Filter narrows a catalog. An empty field means "any".
type Filter struct {
	Language   string
	Difficulty Difficulty
	Category   string
}

// Load reads every *.json file in fsys in sorted path order and validates its
// contents. The resulting catalog is immutable and safe for concurrent reads.
func Load(fsys fs.FS) (*Catalog, error) {
	var paths []string
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".json") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	slices.Sort(paths)
	if len(paths) == 0 {
		return nil, fmt.Errorf("no challenge files found")
	}

	catalog := &Catalog{
		challenges: make([]Challenge, 0),
		byID:       make(map[string]Challenge),
		files:      len(paths),
	}
	idFile := make(map[string]string)

	for _, path := range paths {
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}

		var file challengeFile
		if err := json.Unmarshal(data, &file); err != nil {
			return nil, &ValidationError{
				File: path,
				Err:  fmt.Errorf("%s: invalid JSON: %w", path, err),
			}
		}
		if file.SchemaVersion != currentSchemaVersion {
			return nil, &ValidationError{
				File: path,
				Err:  fmt.Errorf("%s: unsupported schema_version %d", path, file.SchemaVersion),
			}
		}

		for _, ch := range file.Challenges {
			if err := validateChallenge(path, ch); err != nil {
				return nil, err
			}
			if firstFile, ok := idFile[ch.ID]; ok {
				return nil, &ValidationError{
					File:        path,
					ChallengeID: ch.ID,
					Err: fmt.Errorf("%s: challenge %s: duplicate id (also in %s)",
						path, ch.ID, firstFile),
				}
			}
			idFile[ch.ID] = path
			catalog.byID[ch.ID] = ch
			catalog.challenges = append(catalog.challenges, ch)
		}
	}

	return catalog, nil
}

// All returns a copy of every challenge in the catalog.
func (c *Catalog) All() []Challenge {
	return slices.Clone(c.challenges)
}

// Get looks up a challenge by ID.
func (c *Catalog) Get(id string) (Challenge, bool) {
	ch, ok := c.byID[id]
	return ch, ok
}

// Filter returns challenges matching f, preserving catalog order.
func (c *Catalog) Filter(f Filter) []Challenge {
	result := make([]Challenge, 0, len(c.challenges))
	for _, ch := range c.challenges {
		if f.Language != "" && ch.Language != f.Language {
			continue
		}
		if f.Difficulty != "" && ch.Difficulty != f.Difficulty {
			continue
		}
		if f.Category != "" && ch.Category != f.Category {
			continue
		}
		result = append(result, ch)
	}
	return result
}

// FileCount returns the number of JSON files loaded.
func (c *Catalog) FileCount() int {
	return c.files
}
