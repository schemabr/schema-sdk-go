// Package api makes the call every API's client shares.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// ErrNotFound is a 404.
var ErrNotFound = errors.New("schemabr: not found")

// Error is an answer other than 200 or 404.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("schemabr: %s (%d)", e.Message, e.Status) }

var defaultClient = &http.Client{Timeout: 15 * time.Second}

// Get asks for a resource with the key.
func Get[T any](ctx context.Context, client *http.Client, key, base, path string) (*T, error) {
	if key == "" {
		return nil, &Error{Status: http.StatusUnauthorized, Message: "set Client.Key"}
	}
	if client == nil {
		client = defaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if res.StatusCode != http.StatusOK {
		var body struct {
			Error string `json:"error"`
		}
		if json.NewDecoder(res.Body).Decode(&body) != nil || body.Error == "" {
			body.Error = http.StatusText(res.StatusCode)
		}
		return nil, &Error{Status: res.StatusCode, Message: body.Error}
	}
	out := new(T)
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return nil, fmt.Errorf("schemabr: reading the answer: %w", err)
	}
	return out, nil
}
