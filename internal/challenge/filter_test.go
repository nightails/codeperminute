package challenge

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func filterCatalog(t *testing.T) *Catalog {
	t.Helper()
	challenges := []Challenge{
		{
			ID:         "go-rec-easy",
			Language:   "go",
			Category:   CategoryRecursion,
			Difficulty: Easy,
			Title:      "Recursion easy",
			Text:       "func f() {}",
		},
		{
			ID:         "go-syn-medium",
			Language:   "go",
			Category:   CategorySyntax,
			Difficulty: Medium,
			Title:      "Syntax medium",
			Text:       "func g() {}",
		},
		{
			ID:         "rs-syn-easy",
			Language:   "rs",
			Category:   CategorySyntax,
			Difficulty: Easy,
			Title:      "Rust syntax easy",
			Text:       "fn f() {}",
		},
	}
	catalog, err := Load(fstest.MapFS{
		"go/test.json": {Data: challengeFileData(t, 1, challenges...)},
	})
	require.NoError(t, err)
	return catalog
}

func TestFilter(t *testing.T) {
	catalog := filterCatalog(t)

	tests := []struct {
		name   string
		filter Filter
		want   []string
	}{
		{
			name:   "empty filter returns all in order",
			filter: Filter{},
			want:   []string{"go-rec-easy", "go-syn-medium", "rs-syn-easy"},
		},
		{
			name:   "language",
			filter: Filter{Language: "go"},
			want:   []string{"go-rec-easy", "go-syn-medium"},
		},
		{
			name:   "difficulty",
			filter: Filter{Difficulty: Easy},
			want:   []string{"go-rec-easy", "rs-syn-easy"},
		},
		{
			name:   "category",
			filter: Filter{Category: CategorySyntax},
			want:   []string{"go-syn-medium", "rs-syn-easy"},
		},
		{
			name:   "multiple fields use AND",
			filter: Filter{Language: "go", Category: CategorySyntax},
			want:   []string{"go-syn-medium"},
		},
		{
			name:   "all fields",
			filter: Filter{Language: "go", Category: CategorySyntax, Difficulty: Medium},
			want:   []string{"go-syn-medium"},
		},
		{
			name:   "no match",
			filter: Filter{Language: "python"},
			want:   []string{},
		},
		{
			name:   "case sensitive language",
			filter: Filter{Language: "GO"},
			want:   []string{},
		},
		{
			name:   "case sensitive category",
			filter: Filter{Category: "Syntax"},
			want:   []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := catalog.Filter(tt.filter)
			ids := make([]string, 0, len(got))
			for _, ch := range got {
				ids = append(ids, ch.ID)
			}
			assert.Equal(t, tt.want, ids)
			assert.NotNil(t, got, "filter result should never be nil so JSON encodes []")
		})
	}
}
