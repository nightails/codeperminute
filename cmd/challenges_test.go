package cmd

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/nightails/codeperminute/internal/challenge"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func resetChallengeListFlags(t *testing.T) {
	t.Helper()

	reset := func() {
		challengesListFlags.lang = ""
		challengesListFlags.difficulty = ""
		challengesListFlags.category = ""
		challengesListFlags.asJSON = false
		challengesListCmd.Flags().VisitAll(func(f *pflag.Flag) {
			_ = f.Value.Set(f.DefValue)
			f.Changed = false
		})
	}

	reset()
	t.Cleanup(reset)
}

func runChallengesCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	resetChallengeListFlags(t)
	return runCLI(t, args...)
}

func outputLines(out string) []string {
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil
	}
	return lines
}

func TestChallengesListShowsAll(t *testing.T) {
	out, err := runChallengesCLI(t, "challenges", "list")

	require.NoError(t, err)
	lines := outputLines(out)
	require.GreaterOrEqual(t, len(lines), 16, "expected header plus at least 15 challenges")
	assert.Contains(t, lines[0], "ID")
	assert.Contains(t, lines[0], "LANGUAGE")
	assert.Contains(t, lines[0], "CATEGORY")
	assert.Contains(t, lines[0], "DIFFICULTY")
	assert.Contains(t, lines[0], "TITLE")
	assert.Contains(t, out, "go-fib-recursive")
	assert.Contains(t, out, "go-worker-pool")
}

func TestChallengesListFilters(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		contains    []string
		notContains []string
	}{
		{
			name:        "language",
			args:        []string{"challenges", "list", "--lang", "go"},
			contains:    []string{"go-fib-recursive", "go-worker-pool"},
			notContains: []string{},
		},
		{
			name:        "difficulty",
			args:        []string{"challenges", "list", "--difficulty", "easy"},
			contains:    []string{"go-factorial-recursive", "go-read-file"},
			notContains: []string{"go-worker-pool", "go-fib-recursive"},
		},
		{
			name:        "category",
			args:        []string{"challenges", "list", "--category", "recursion"},
			contains:    []string{"go-factorial-recursive", "go-fib-recursive", "go-tree-walk"},
			notContains: []string{"go-binary-search"},
		},
		{
			name:        "combined filters",
			args:        []string{"challenges", "list", "--lang", "go", "--difficulty", "medium", "--category", "recursion"},
			contains:    []string{"go-fib-recursive", "go-tree-walk"},
			notContains: []string{"go-factorial-recursive", "go-binary-search", "go-worker-pool"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := runChallengesCLI(t, tt.args...)
			require.NoError(t, err)
			for _, want := range tt.contains {
				assert.Contains(t, out, want)
			}
			for _, unwanted := range tt.notContains {
				assert.NotContains(t, out, unwanted)
			}
		})
	}
}

func TestChallengesListJSON(t *testing.T) {
	out, err := runChallengesCLI(t, "challenges", "list", "--json")

	require.NoError(t, err)
	require.True(t, strings.HasSuffix(out, "\n"))

	var list []challenge.Challenge
	require.NoError(t, json.Unmarshal([]byte(out), &list))
	require.GreaterOrEqual(t, len(list), 15)

	var fib *challenge.Challenge
	for i := range list {
		if list[i].ID == "go-fib-recursive" {
			fib = &list[i]
			break
		}
	}
	require.NotNil(t, fib)
	assert.Equal(t, "go", fib.Language)
	assert.Equal(t, challenge.CategoryRecursion, fib.Category)
	assert.Equal(t, challenge.Medium, fib.Difficulty)
	assert.Equal(t, "Recursive fibonacci", fib.Title)
	assert.NotEmpty(t, fib.Text)
}

func TestChallengesListNoMatches(t *testing.T) {
	out, err := runChallengesCLI(t, "challenges", "list", "--lang", "rust")
	require.NoError(t, err)
	lines := outputLines(out)
	require.Len(t, lines, 1)
	assert.Contains(t, lines[0], "ID")

	jsonOut, err := runChallengesCLI(t, "challenges", "list", "--lang", "rust", "--json")
	require.NoError(t, err)
	assert.Equal(t, "[]\n", jsonOut)
}

func TestChallengesListUsageErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "unknown difficulty",
			args:    []string{"challenges", "list", "--difficulty", "hardest"},
			wantErr: `challenges list: unknown difficulty "hardest"`,
		},
		{
			name:    "unknown category",
			args:    []string{"challenges", "list", "--category", "networking"},
			wantErr: `challenges list: unknown category "networking"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := runChallengesCLI(t, tt.args...)
			require.Error(t, err)

			var ue *usageError
			assert.True(t, errors.As(err, &ue), "error should be a *usageError")
			assert.EqualError(t, err, tt.wantErr)
		})
	}
}

func TestChallengesShow(t *testing.T) {
	out, err := runChallengesCLI(t, "challenges", "show", "go-fib-recursive")

	require.NoError(t, err)
	want := "Recursive fibonacci\n" +
		"ID: go-fib-recursive\n" +
		"Language: go\n" +
		"Category: recursion\n" +
		"Difficulty: medium\n" +
		"\n" +
		"func fib(n int) int {\n" +
		"\tmemo := map[int]int{0: 0, 1: 1}\n" +
		"\tvar f func(int) int\n" +
		"\tf = func(x int) int {\n" +
		"\t\tif v, ok := memo[x]; ok {\n" +
		"\t\t\treturn v\n" +
		"\t\t}\n" +
		"\t\tmemo[x] = f(x-1) + f(x-2)\n" +
		"\t\treturn memo[x]\n" +
		"\t}\n" +
		"\treturn f(n)\n" +
		"}\n"
	assert.Equal(t, want, out)
}

func TestChallengesShowUnknownID(t *testing.T) {
	_, err := runChallengesCLI(t, "challenges", "show", "does-not-exist")

	require.Error(t, err)
	var ue *usageError
	assert.False(t, errors.As(err, &ue), "unknown challenge is a runtime error, not a usage error")
	assert.EqualError(t, err, `challenges show: challenge "does-not-exist" not found`)
}

func TestChallengesShowArgumentErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "missing id", args: []string{"challenges", "show"}},
		{name: "too many args", args: []string{"challenges", "show", "a", "b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := runChallengesCLI(t, tt.args...)
			require.Error(t, err)

			var ue *usageError
			assert.True(t, errors.As(err, &ue), "error should be a *usageError")
		})
	}
}

func TestChallengesHelpListsSubcommands(t *testing.T) {
	out, err := runChallengesCLI(t, "challenges", "--help")

	require.NoError(t, err)
	assert.Contains(t, out, "list")
	assert.Contains(t, out, "show")
	assert.Contains(t, out, "Browse available challenges")
}
