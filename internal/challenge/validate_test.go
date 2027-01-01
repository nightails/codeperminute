package challenge

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validChallenge() Challenge {
	return Challenge{
		ID:         "go-test",
		Language:   "go",
		Category:   CategorySyntax,
		Difficulty: Easy,
		Title:      "A test challenge",
		Text:       "func f() {}",
	}
}

func challengeFileData(t *testing.T, version int, challenges ...Challenge) []byte {
	t.Helper()
	data, err := json.Marshal(challengeFile{
		SchemaVersion: version,
		Challenges:    challenges,
	})
	require.NoError(t, err)
	return data
}

func TestValidationErrors(t *testing.T) {
	valid := validChallenge()
	longTitle := strings.Repeat("a", maxTitleLength+1)
	longText := strings.Repeat("a", maxTextLength+1)

	tests := []struct {
		name    string
		fsys    func(t *testing.T) fstest.MapFS
		wantErr string
	}{
		{
			name: "invalid JSON",
			fsys: func(t *testing.T) fstest.MapFS {
				return fstest.MapFS{
					"go/bad.json": {Data: []byte("{not json")},
				}
			},
			wantErr: "go/bad.json: invalid JSON:",
		},
		{
			name: "missing schema_version",
			fsys: func(t *testing.T) fstest.MapFS {
				return fstest.MapFS{
					"go/test.json": {Data: challengeFileData(t, 0, valid)},
				}
			},
			wantErr: "go/test.json: unsupported schema_version 0",
		},
		{
			name: "unsupported schema_version",
			fsys: func(t *testing.T) fstest.MapFS {
				return fstest.MapFS{
					"go/test.json": {Data: challengeFileData(t, 2, valid)},
				}
			},
			wantErr: "go/test.json: unsupported schema_version 2",
		},
		{
			name: "missing id",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.ID = ""
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: "go/test.json: challenge : id is required",
		},
		{
			name: "missing language",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.Language = ""
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: "go/test.json: challenge go-test: language is required",
		},
		{
			name: "missing category",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.Category = ""
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: "go/test.json: challenge go-test: category is required",
		},
		{
			name: "missing difficulty",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.Difficulty = ""
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: "go/test.json: challenge go-test: difficulty is required",
		},
		{
			name: "missing title",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.Title = ""
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: "go/test.json: challenge go-test: title is required",
		},
		{
			name: "missing text",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.Text = ""
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: "go/test.json: challenge go-test: text is required",
		},
		{
			name: "whitespace-only text",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.Text = " \n\t"
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: "go/test.json: challenge go-test: text is required",
		},
		{
			name: "unknown difficulty",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.Difficulty = "impossible"
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: `go/test.json: challenge go-test: unknown difficulty "impossible"`,
		},
		{
			name: "unknown category",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.Category = "networking"
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: `go/test.json: challenge go-test: unknown category "networking"`,
		},
		{
			name: "invalid id",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.ID = "Go_Test"
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: "go/test.json: challenge Go_Test: invalid id",
		},
		{
			name: "title too long",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.Title = longTitle
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: "go/test.json: challenge go-test: title exceeds 80 characters",
		},
		{
			name: "text too long",
			fsys: func(t *testing.T) fstest.MapFS {
				ch := valid
				ch.Text = longText
				return fstest.MapFS{"go/test.json": {Data: challengeFileData(t, 1, ch)}}
			},
			wantErr: "go/test.json: challenge go-test: text exceeds 2000 characters",
		},
		{
			name: "duplicate id across files",
			fsys: func(t *testing.T) fstest.MapFS {
				first := valid
				second := valid
				second.Title = "Second copy"
				return fstest.MapFS{
					"go/a.json": {Data: challengeFileData(t, 1, first)},
					"go/b.json": {Data: challengeFileData(t, 1, second)},
				}
			},
			wantErr: "go/b.json: challenge go-test: duplicate id (also in go/a.json)",
		},
		{
			name: "duplicate id in same file",
			fsys: func(t *testing.T) fstest.MapFS {
				second := valid
				second.Title = "Second copy"
				return fstest.MapFS{
					"go/a.json": {Data: challengeFileData(t, 1, valid, second)},
				}
			},
			wantErr: "go/a.json: challenge go-test: duplicate id (also in go/a.json)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(tt.fsys(t))
			require.Error(t, err)
			if tt.name == "invalid JSON" {
				assert.True(t, strings.HasPrefix(err.Error(), tt.wantErr),
					"error %q should start with %q", err.Error(), tt.wantErr)
			} else {
				assert.EqualError(t, err, tt.wantErr)
			}

			var ve *ValidationError
			require.True(t, errors.As(err, &ve), "error should be a *ValidationError")
			assert.NotEmpty(t, ve.File)
		})
	}
}

func TestValidationErrorFields(t *testing.T) {
	ch := validChallenge()
	ch.Difficulty = "impossible"

	_, err := Load(fstest.MapFS{
		"go/test.json": {Data: challengeFileData(t, 1, ch)},
	})
	require.Error(t, err)

	var ve *ValidationError
	require.True(t, errors.As(err, &ve))
	assert.Equal(t, "go/test.json", ve.File)
	assert.Equal(t, "go-test", ve.ChallengeID)
	assert.NotNil(t, ve.Unwrap())
}

func TestValidationAcceptsBoundaryLengths(t *testing.T) {
	tests := []struct {
		name  string
		title string
		text  string
	}{
		{
			name:  "80 character title",
			title: strings.Repeat("a", maxTitleLength),
			text:  validChallenge().Text,
		},
		{
			name:  "2000 character text",
			title: validChallenge().Title,
			text:  strings.Repeat("a", maxTextLength),
		},
		{
			name:  "2000 multi-byte runes",
			title: validChallenge().Title,
			text:  strings.Repeat("é", maxTextLength),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := validChallenge()
			ch.Title = tt.title
			ch.Text = tt.text
			_, err := Load(fstest.MapFS{
				"go/test.json": {Data: challengeFileData(t, 1, ch)},
			})
			require.NoError(t, err)
		})
	}
}

func TestValidationCountsRunesNotBytes(t *testing.T) {
	ch := validChallenge()
	ch.Text = strings.Repeat("é", maxTextLength+1)

	_, err := Load(fstest.MapFS{
		"go/test.json": {Data: challengeFileData(t, 1, ch)},
	})
	require.Error(t, err)
	assert.EqualError(t, err, "go/test.json: challenge go-test: text exceeds 2000 characters")
}
