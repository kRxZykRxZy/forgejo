// Copyright 2025 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package zoekt

import (
	"encoding/base64"
	"testing"

	"forgejo.org/modules/indexer/code/internal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertResult(t *testing.T) {
	t.Run("basic match", func(t *testing.T) {
		line := base64.StdEncoding.EncodeToString([]byte("matched line"))
		before := base64.StdEncoding.EncodeToString([]byte("before\n"))
		after := base64.StdEncoding.EncodeToString([]byte("\nafter"))

		files := []FileMatch{
			{
				FileName: "main.py",
				Version:  "commit123",
				Language: "Python",
				LineMatches: []LineMatch{
					{
						Line:       line,
						Before:     before,
						After:      after,
						LineNumber: 10,
					},
				},
			},
		}

		results := convertResult(files, "matched")
		require.Len(t, results, 1)
		res := results[0]

		assert.Equal(t, "main.py", res.Filename)
		assert.Equal(t, "commit123", res.CommitID)
		assert.Equal(t, "Python", res.Language)
		assert.Contains(t, res.Content, "matched line")
		assert.NotEmpty(t, res.Matches)
	})
}

func TestConvertResult_PlainTextFallback(t *testing.T) {
	t.Run("empty language", func(t *testing.T) {
		files := []FileMatch{
			{
				FileName:    "README.txt",
				Version:     "plainCommit",
				LineMatches: []LineMatch{},
			},
		}
		results := convertResult(files, "text")
		require.Empty(t, results)
	})
}

func TestExtractLanguageStats(t *testing.T) {
	t.Run("mixed languages", func(t *testing.T) {
		files := []FileMatch{
			{Language: "Go"},
			{Language: "Go"},
			{Language: "Rust"},
			{Language: ""},
		}
		indexer := &Indexer{}
		stats := indexer.extractLanguageStats(files)

		require.Len(t, stats, 3)
		assert.Equal(t, "Go", stats[0].Language)
		assert.Equal(t, 2, stats[0].Count)

		assert.Equal(t, "Plain Text", stats[1].Language)
		assert.Equal(t, 1, stats[1].Count)

		assert.Equal(t, "Rust", stats[2].Language)
		assert.Equal(t, 1, stats[2].Count)
	})
}

func TestExcludeVendored(t *testing.T) {
	t.Run("filters vendored files", func(t *testing.T) {
		results := []*internal.SearchResult{
			{Filename: "vendor/lib/a.go"},
			{Filename: "main.go"},
			{Filename: "node_modules/pkg.js"},
		}
		filtered := excludeVendored(results)

		assert.Len(t, filtered, 1)
		assert.Equal(t, "main.go", filtered[0].Filename)
	})
}

func TestFilterVendoredFileMatches(t *testing.T) {
	t.Run("filters vendored FileMatches", func(t *testing.T) {
		files := []FileMatch{
			{FileName: "vendor/utils.js"},
			{FileName: "app/main.js"},
			{FileName: "node_modules/pkg.js"},
		}
		filtered := filterVendoredFileMatches(files)
		require.Len(t, filtered, 1)
		assert.Equal(t, "app/main.js", filtered[0].FileName)
	})
}
