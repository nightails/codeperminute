package challenge

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testCatalogFS(t *testing.T) fstest.MapFS {
	t.Helper()
	a := Challenge{
		ID:         "a-first",
		Language:   "go",
		Category:   CategoryRecursion,
		Difficulty: Easy,
		Title:      "A first",
		Text:       "func a() {}",
	}
	b := Challenge{
		ID:         "b-second",
		Language:   "go",
		Category:   CategorySyntax,
		Difficulty: Medium,
		Title:      "B second",
		Text:       "func b() {}",
	}
	c := Challenge{
		ID:         "c-third",
		Language:   "go",
		Category:   CategoryAlgorithms,
		Difficulty: Hard,
		Title:      "C third",
		Text:       "func c() {}",
	}
	return fstest.MapFS{
		"go/z.json": {Data: challengeFileData(t, 1, c)},
		"go/a.json": {Data: challengeFileData(t, 1, a, b)},
	}
}

func TestLoadOrdersFilesThenArrayOrder(t *testing.T) {
	catalog, err := Load(testCatalogFS(t))
	require.NoError(t, err)

	got := catalog.All()
	require.Len(t, got, 3)
	assert.Equal(t, "a-first", got[0].ID)
	assert.Equal(t, "b-second", got[1].ID)
	assert.Equal(t, "c-third", got[2].ID)
	assert.Equal(t, 2, catalog.FileCount())
}

func TestGet(t *testing.T) {
	catalog, err := Load(testCatalogFS(t))
	require.NoError(t, err)

	ch, ok := catalog.Get("b-second")
	require.True(t, ok)
	assert.Equal(t, "B second", ch.Title)

	_, ok = catalog.Get("missing")
	assert.False(t, ok)
}

func TestAllReturnsCopy(t *testing.T) {
	catalog, err := Load(testCatalogFS(t))
	require.NoError(t, err)

	all := catalog.All()
	all[0].Title = "mutated"
	assert.Equal(t, "A first", catalog.All()[0].Title)
}

func TestLoadPreservesText(t *testing.T) {
	ch := validChallenge()
	ch.Text = "\tfunc f() {\n\t\treturn\n\t}"
	catalog, err := Load(fstest.MapFS{
		"go/test.json": {Data: challengeFileData(t, 1, ch)},
	})
	require.NoError(t, err)

	got, ok := catalog.Get(ch.ID)
	require.True(t, ok)
	assert.Equal(t, ch.Text, got.Text)
}

func TestLoadIsDeterministic(t *testing.T) {
	fsys := testCatalogFS(t)
	first, err := Load(fsys)
	require.NoError(t, err)
	second, err := Load(fsys)
	require.NoError(t, err)
	assert.Equal(t, first.All(), second.All())
}

func TestLoadNoFiles(t *testing.T) {
	_, err := Load(fstest.MapFS{})
	require.Error(t, err)
	assert.EqualError(t, err, "no challenge files found")
}

func TestLoadIgnoresNonJSONFiles(t *testing.T) {
	fsys := testCatalogFS(t)
	fsys["go/notes.txt"] = &fstest.MapFile{Data: []byte("not a challenge")}

	catalog, err := Load(fsys)
	require.NoError(t, err)
	assert.Len(t, catalog.All(), 3)
	assert.Equal(t, 2, catalog.FileCount())
}
