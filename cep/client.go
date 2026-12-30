// Package cep is the client of Schema's CEP API (https://schema.com.br): Brazilian addresses, with the town's IBGE code and a point.
//
//	client := cep.Client{Key: os.Getenv("SCHEMA_API_KEY")}
//	endereco, err := client.Get(ctx, "01001-000")
//
// The key is secret: use this on a server.
package cep

import (
	"context"
	"net/http"
	"strings"

	"github.com/schemabr/schema-sdk-go/internal/api"
)

const defaultURL = "https://ceps.schema.com.br"

// ErrNotFound is returned when the CEP is not in the data (a 404).
var ErrNotFound = api.ErrNotFound

// Error is an answer other than 200 or 404: 400 (bad input), 401 (the key), 403 (the key
// can't use this API), 429 (out of credits or too fast), 5xx.
type Error = api.Error

// Client calls the CEP API. Only Key is needed. It is safe for concurrent use.
type Client struct {
	Key string // your secret key (sk_…): one may serve every API, or each have its own

	HTTPClient *http.Client // by default, one that gives up after 15 seconds
	BaseURL    string       // another address (tests)
}

func (c *Client) base() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	return defaultURL
}

// Get returns a CEP's address, or ErrNotFound. The CEP may come with or without its hyphen.
func (c *Client) Get(ctx context.Context, cep string) (*Endereco, error) {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, cep)
	return api.Get[Endereco](ctx, c.HTTPClient, c.Key, c.base(), "/v1/cep/"+digits)
}
