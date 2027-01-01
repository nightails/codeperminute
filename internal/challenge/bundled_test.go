package challenge

import (
	"strings"
	"testing"

	"github.com/nightails/codeperminute/challenges"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBundledDataLoadsAndMeetsMinimums(t *testing.T) {
	catalog, err := Load(challenges.FS)
	require.NoError(t, err)

	all := catalog.All()
	assert.GreaterOrEqual(t, len(all), 15, "Phase 1 requires at least 15 bundled challenges")

	seenCategories := make(map[string]bool)
	seenDifficulties := make(map[Difficulty]bool)
	for _, ch := range all {
		seenCategories[ch.Category] = true
		seenDifficulties[ch.Difficulty] = true

		assert.Equal(t, "go", ch.Language, "challenge %s should be a Go challenge", ch.ID)
		assert.NotContains(t, ch.Text, "\n\n\n", "challenge %s has excessive blank lines", ch.ID)

		for i, line := range strings.Split(ch.Text, "\n") {
			assert.Equal(t, strings.TrimRight(line, " \t"), line,
				"challenge %s line %d has trailing whitespace", ch.ID, i+1)
		}
		assert.False(t, strings.HasSuffix(ch.Text, "\n"),
			"challenge %s text should not end with a newline", ch.ID)
	}

	for _, category := range Categories {
		assert.True(t, seenCategories[category], "missing challenge for category %q", category)
	}
	for _, difficulty := range []Difficulty{Easy, Medium, Hard} {
		assert.True(t, seenDifficulties[difficulty], "missing challenge for difficulty %q", difficulty)
	}
}
