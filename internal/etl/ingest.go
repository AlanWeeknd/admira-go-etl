package etl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

type Fetcher struct {
	Client  *http.Client
	Logger  zerolog.Logger
	Retries int
}

func NewFetcher(l zerolog.Logger) *Fetcher {
	return &Fetcher{
		Client: &http.Client{ Timeout: 10 * time.Second },
		Logger: l,
		Retries: 3,
	}
}

func (f *Fetcher) FetchJSON(ctx context.Context, url string, target any) error {
	var lastErr error
	backoff := 500 * time.Millisecond
	for attempt := 0; attempt < f.Retries; attempt++ {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		resp, err := f.Client.Do(req)
		if err != nil {
			lastErr = err
			f.Logger.Warn().Err(err).Str("url", url).Int("attempt", attempt+1).Msg("fetch error")
			time.Sleep(backoff)
			backoff *= 2
			continue
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 500 {
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
			lastErr = fmt.Errorf("server error %d: %s", resp.StatusCode, string(b))
			f.Logger.Warn().Err(lastErr).Str("url", url).Int("attempt", attempt+1).Msg("fetch 5xx")
			time.Sleep(backoff)
			backoff *= 2
			continue
		}
		if resp.StatusCode >= 400 {
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
			return fmt.Errorf("client error %d: %s", resp.StatusCode, string(b))
		}
		dec := json.NewDecoder(resp.Body)
		if err := dec.Decode(target); err != nil {
			return err
		}
		return nil
	}
	if lastErr == nil { lastErr = errors.New("unknown fetch error") }
	return lastErr
}
