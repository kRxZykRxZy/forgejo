// Copyright 2025 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package zoekt

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"sort"
	"strings"

	repo_model "forgejo.org/models/repo"
	"forgejo.org/modules/analyze"
	"forgejo.org/modules/indexer/code/internal"
	indexer_internal "forgejo.org/modules/indexer/internal"
	inner_zoekt "forgejo.org/modules/indexer/internal/zoekt"
	"forgejo.org/modules/json"
	"forgejo.org/modules/setting"

	"github.com/go-enry/go-enry/v2"
)

var _ internal.Indexer = &Indexer{}

// Indexer implements Indexer interface
type Indexer struct {
	inner *inner_zoekt.Indexer
	indexer_internal.Indexer
}

type LineMatch struct {
	Line       string `json:"Line"`
	Before     string `json:"Before"`
	After      string `json:"After"`
	LineNumber int    `json:"LineNumber"`
}

type FileMatch struct {
	FileName    string      `json:"FileName"`
	Repository  string      `json:"Repository"`
	Version     string      `json:"Version"`
	Language    string      `json:"Language"`
	LineMatches []LineMatch `json:"LineMatches"`
}

type Result struct {
	Result struct {
		MatchCount int         `json:"MatchCount"`
		Files      []FileMatch `json:"Files"`
	} `json:"Result"`
}

// NewIndexer creates a new zoekt indexer
func NewIndexer(webURL, indexURL string) *Indexer {
	inner := inner_zoekt.NewIndexer(webURL, indexURL)
	return &Indexer{
		inner:   inner,
		Indexer: inner,
	}
}

// Index sends a request to the Zoekt indexer to index the given repository and commit SHA.
// It uses the repository clone URL and repository ID in the request payload.
func (z *Indexer) Index(ctx context.Context, repo *repo_model.Repository, sha string, changes *internal.RepoChanges) error {
	cloneURL := fmt.Sprintf("%s%s.git", setting.AppURL, repo.FullName())

	payload := struct {
		CloneURL string `json:"CloneURL"`
		RepoID   int64  `json:"RepoID"`
	}{
		CloneURL: cloneURL,
		RepoID:   repo.ID,
	}

	data, _ := json.Marshal(payload)
	resp, err := http.Post(z.inner.IndexURL+"/index", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("indexing failed: %s", resp.Status)
	}
	return nil
}

// Delete sends a request to the Zoekt indexer to delete all indexed entries related to the given repository ID.
func (z *Indexer) Delete(ctx context.Context, repoID int64) error {
	payload := struct {
		RepoID int64 `json:"RepoID"`
	}{
		RepoID: repoID,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal delete payload: %w", err)
	}

	resp, err := http.Post(z.inner.IndexURL+"/delete", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("failed to send delete request to zoekt: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("delete failed: status %s", resp.Status)
	}

	return nil
}

// convertResult converts raw Zoekt file matches into internal search results with decoded content,
// language detection fallback, and matches highlighting based on the keyword.
func convertResult(files []FileMatch, keyword string) []*internal.SearchResult {
	var results []*internal.SearchResult
	keywordLower := strings.ToLower(keyword)

	for _, f := range files {
		sort.Slice(f.LineMatches, func(i, j int) bool {
			return f.LineMatches[i].LineNumber < f.LineMatches[j].LineNumber
		})

		var contentLines []string
		var lineNumbers []int
		var matches []internal.Match
		offset := 0
		lineOffsets := make([]int, 0, 100)

		for _, match := range f.LineMatches {
			line, err1 := decode(match.Line)
			before, err2 := decode(match.Before)
			after, err3 := decode(match.After)
			if err1 != nil || err2 != nil || err3 != nil {
				continue
			}

			snippet := before + line + after
			lines := strings.Split(snippet, "\n")

			numBeforeLines := 0
			if before != "" {
				numBeforeLines = strings.Count(before, "\n")
			}
			startLineNum := match.LineNumber - numBeforeLines
			if startLineNum <= 0 {
				startLineNum = 1
			}

			matchLineOffset := -1
			var matchLineText string

			for i, l := range lines {
				contentLines = append(contentLines, l)
				lineNumbers = append(lineNumbers, startLineNum+i)
				lineOffsets = append(lineOffsets, offset)

				if startLineNum+i == match.LineNumber {
					matchLineOffset = offset
					matchLineText = l
				}

				offset += len(l)
				if i < len(lines)-1 {
					offset++
				}
			}

			if matchLineOffset >= 0 {
				lowerLine := strings.ToLower(matchLineText)
				searchFrom := 0
				for {
					idx := strings.Index(lowerLine[searchFrom:], keywordLower)
					if idx == -1 {
						break
					}
					absoluteIdx := searchFrom + idx
					start := matchLineOffset + absoluteIdx
					end := start + len(keyword)

					matches = append(matches, internal.Match{
						Start:      start,
						End:        end,
						LineNumber: match.LineNumber,
					})
					searchFrom = absoluteIdx + len(keyword)
				}
			}
		}

		lang := f.Language
		if lang == "" {
			lang = "Plain Text"
		}

		if len(contentLines) > 0 {
			results = append(results, &internal.SearchResult{
				Filename:    f.FileName,
				CommitID:    f.Version,
				Content:     strings.Join(contentLines, "\n"),
				Language:    lang,
				Color:       enry.GetColor(f.Language),
				Matches:     matches,
				LineNumbers: lineNumbers,
				LineOffsets: lineOffsets,
			})
		}
	}

	return results
}

func decode(b64 string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(b64)
	return string(data), err
}

// paginateResults returns a slice of results starting from `skip` index up to `take` number of items.
func paginateResults[T any](results []T, skip, take int) []T {
	if skip >= len(results) {
		return nil
	}
	end := min(skip+take, len(results))
	return results[skip:end]
}

func (z *Indexer) extractLanguageStats(files []FileMatch) []*internal.SearchResultLanguages {
	langStats := make(map[string]int)

	for _, f := range files {
		lang := f.Language
		if lang == "" {
			lang = "Plain Text"
		}
		langStats[lang]++
	}

	var stats []*internal.SearchResultLanguages
	for lang, count := range langStats {
		color := enry.GetColor(lang)
		stats = append(stats, &internal.SearchResultLanguages{
			Language: lang,
			Color:    color,
			Count:    count,
		})
	}

	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Count == stats[j].Count {
			return stats[i].Language < stats[j].Language
		}
		return stats[i].Count > stats[j].Count
	})
	return stats
}

// excludeVendored filters out search results whose filenames indicate they are vendored dependencies.
func excludeVendored(results []*internal.SearchResult) []*internal.SearchResult {
	filtered := make([]*internal.SearchResult, 0, len(results))
	for _, res := range results {
		if !analyze.IsVendor(res.Filename) {
			filtered = append(filtered, res)
		}
	}
	return filtered
}

// filterVendoredFileMatches filters out FileMatch entries whose filenames indicate they are vendored dependencies.
func filterVendoredFileMatches(files []FileMatch) []FileMatch {
	filtered := make([]FileMatch, 0, len(files))
	for _, f := range files {
		if !analyze.IsVendor(f.FileName) {
			filtered = append(filtered, f)
		}
	}
	return filtered
}

// Search performs a search query against the Zoekt indexer using the provided search options.
// It returns the total number of hits, paginated search results, language statistics, and any error encountered.
func (z *Indexer) Search(ctx context.Context, opts *internal.SearchOptions) (int64, []*internal.SearchResult, []*internal.SearchResultLanguages, error) {
	queryStr := opts.Keyword
	if opts.Language != "" && opts.Language != "Plain Text" {
		queryStr = fmt.Sprintf("%s lang:%s", queryStr, opts.Language)
	}

	if opts.Filename != "" {
		queryStr = fmt.Sprintf("%s file:%s", queryStr, opts.Filename)
	}

	reqBody, err := json.Marshal(struct {
		Q       string  `json:"Q"`
		RepoIDs []int64 `json:"RepoIDs,omitempty"`
		Opts    struct {
			NumContextLines int `json:"NumContextLines"`
		} `json:"Opts"`
	}{
		Q:       queryStr,
		RepoIDs: opts.RepoIDs,
		Opts: struct {
			NumContextLines int `json:"NumContextLines"`
		}{
			NumContextLines: 1,
		},
	})
	if err != nil {
		return 0, nil, nil, err
	}

	resp, err := http.Post(z.inner.WebURL+"/api/search", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		return 0, nil, nil, err
	}
	defer resp.Body.Close()

	var result Result
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, nil, nil, err
	}

	if opts.Language == "Plain Text" {
		var plainTextFiles []FileMatch
		for _, f := range result.Result.Files {
			if f.Language == "" {
				f.Language = "Plain Text"
				plainTextFiles = append(plainTextFiles, f)
			}
		}
		result.Result.Files = plainTextFiles
	}

	hits := convertResult(result.Result.Files, opts.Keyword)

	if setting.Indexer.ExcludeVendored {
		hits = excludeVendored(hits)
		result.Result.Files = filterVendoredFileMatches(result.Result.Files)
	}
	langStats := z.extractLanguageStats(result.Result.Files)

	total := int64(len(hits))

	skip, take := opts.GetSkipTake()
	hits = paginateResults(hits, skip, take)

	return total, hits, langStats, nil
}
