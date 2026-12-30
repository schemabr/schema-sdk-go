// Package cnpj is the client of Schema's CNPJ API (https://schema.com.br): Brazilian companies, from the Receita Federal.
//
//	client := cnpj.Client{Key: os.Getenv("SCHEMA_API_KEY")}
//	empresa, err := client.Get(ctx, "33.000.167/0001-01")
//
// The key is secret: use this on a server.
package cnpj

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/schemabr/schema-sdk-go/internal/api"
)

const defaultURL = "https://cnpj.schema.com.br"

// ErrNotFound is returned when the CNPJ is not in the data (a 404).
var ErrNotFound = api.ErrNotFound

// Error is an answer other than 200 or 404: 400 (bad input), 401 (the key), 403 (the key
// can't use this API), 429 (out of credits or too fast), 5xx.
type Error = api.Error

// Client calls the CNPJ API. Only Key is needed. It is safe for concurrent use.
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

// Get returns an establishment's record, or ErrNotFound when the CNPJ is not in the
// Receita's data. The CNPJ may come with or without its punctuation.
func (c *Client) Get(ctx context.Context, cnpj string) (*Empresa, error) {
	return api.Get[Empresa](ctx, c.HTTPClient, c.Key, c.base(), path(cnpj))
}

// Nome returns only the company's names: lighter, to check whose a CNPJ is.
func (c *Client) Nome(ctx context.Context, cnpj string) (*Nome, error) {
	return api.Get[Nome](ctx, c.HTTPClient, c.Key, c.base(), path(cnpj)+"/nome")
}

func path(cnpj string) string {
	bare := strings.NewReplacer(".", "", "/", "", "-", "", " ", "").Replace(cnpj)
	return "/v1/cnpj/" + url.PathEscape(strings.ToUpper(bare))
}
