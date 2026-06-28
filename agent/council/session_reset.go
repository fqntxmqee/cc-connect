package council

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ResetIMSession clears in-memory turn state and unbinds the llm-council backend session.
func (a *Agent) ResetIMSession(ctx context.Context, imSessionKey string) error {
	imSessionKey = strings.TrimSpace(imSessionKey)
	if imSessionKey == "" {
		return nil
	}

	a.clearTurn(imSessionKey)

	endpoint := fmt.Sprintf("%s/api/im/sessions/%s",
		a.baseURL,
		url.PathEscape(imSessionKey),
	)

	reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("council reset request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("council reset status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}

func (a *Agent) clearTurn(imSessionKey string) {
	a.turnsMu.Lock()
	delete(a.turns, imSessionKey)
	a.turnsMu.Unlock()
}
