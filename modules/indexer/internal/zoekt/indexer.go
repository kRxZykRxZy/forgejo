// SPDX-License-Identifier: MIT
package zoekt

import (
	"context"
	"errors"
	"net/http"
)

type Indexer struct {
	WebURL   string
	IndexURL string
}

func NewIndexer(webURL, indexURL string) *Indexer {
	return &Indexer{
		WebURL:   webURL,
		IndexURL: indexURL,
	}
}

func (z *Indexer) checkHealth(ctx context.Context) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", z.WebURL+"/healthz", nil)
	if err != nil {
		return false, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, nil
	}
	return true, nil
}

// Init checks the availability of the search service
func (z *Indexer) Init(ctx context.Context) (bool, error) {
	_, err := z.checkHealth(ctx)
	if err != nil {
		return false, err
	}
	// false → index doesn't exist yet, will be created on first request
	return false, nil
}

// Ping checks, if zoekt is alive
func (z *Indexer) Ping(ctx context.Context) error {
	alive, err := z.checkHealth(ctx)
	if err != nil {
		return err
	}
	if !alive {
		return errors.New("zoekt: ping failed")
	}
	return nil
}

// Close does nothing - HTTP connection is stateless
func (z *Indexer) Close() {
	// nothing to do
}
