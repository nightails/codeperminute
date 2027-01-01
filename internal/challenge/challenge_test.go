package challenge

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDifficulty(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Difficulty
		wantErr string
	}{
		{name: "easy", input: "easy", want: Easy},
		{name: "medium", input: "medium", want: Medium},
		{name: "hard", input: "hard", want: Hard},
		{name: "empty", input: "", wantErr: `unknown difficulty ""`},
		{name: "case sensitive", input: "Easy", wantErr: `unknown difficulty "Easy"`},
		{name: "unknown", input: "hardest", wantErr: `unknown difficulty "hardest"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDifficulty(tt.input)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.EqualError(t, err, tt.wantErr)
				assert.Equal(t, Difficulty(""), got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIsValidID(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{id: "go-fib-recursive", want: true},
		{id: "a1", want: true},
		{id: "a--b", want: true},
		{id: "", want: false},
		{id: "Go-Fib", want: false},
		{id: "go_fib", want: false},
		{id: "go fib", want: false},
		{id: "go-fib-2", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			assert.Equal(t, tt.want, IsValidID(tt.id))
		})
	}
}

func TestIsValidCategory(t *testing.T) {
	for _, category := range Categories {
		assert.True(t, IsValidCategory(category), category)
	}
	assert.False(t, IsValidCategory(""))
	assert.False(t, IsValidCategory("Syntax"))
	assert.False(t, IsValidCategory("networking"))
}

func TestIsValidDifficulty(t *testing.T) {
	assert.True(t, IsValidDifficulty(Easy))
	assert.True(t, IsValidDifficulty(Medium))
	assert.True(t, IsValidDifficulty(Hard))
	assert.False(t, IsValidDifficulty(""))
	assert.False(t, IsValidDifficulty("Easy"))
}
