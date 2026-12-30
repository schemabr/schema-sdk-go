// Package schemabr is the official Go SDK of the Schema APIs (https://schema.com.br):
// Brazilian companies (CNPJ) and addresses (CEP). Standard library only.
//
//	client := schemabr.New(schemabr.Options{CNPJKey: os.Getenv("CNPJ_API_KEY")})
//	empresa, err := client.CNPJ(ctx, "33.000.167/0001-01")
//
// The keys are secret: use this on a server.
package schemabr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	cnpjURL = "https://cnpj.schema.com.br"
	cepURL  = "https://ceps.schema.com.br"
)

// ErrNotFound is returned when the CNPJ or the CEP is not in the data (a 404).
var ErrNotFound = errors.New("schemabr: not found")

// Error is an answer other than 200 or 404: 400 (bad input), 401 (the key), 5xx.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("schemabr: %s (%d)", e.Message, e.Status) }

// Options configures a Client. Only the keys of the APIs in use are needed.
type Options struct {
	CNPJKey string // the CNPJ API's key (sk_cnpj_…)
	CEPKey  string // the CEP API's key (sk_ceps_…)

	// HTTPClient makes the calls; by default, one that gives up after 15 seconds.
	HTTPClient *http.Client

	CNPJURL string // another address for the CNPJ API (tests)
	CEPURL  string // another address for the CEP API (tests)
}

// Client calls the Schema APIs. It is safe for concurrent use.
type Client struct {
	opts Options
}

// New returns a Client.
func New(opts Options) *Client {
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{Timeout: 15 * time.Second}
	}
	if opts.CNPJURL == "" {
		opts.CNPJURL = cnpjURL
	}
	if opts.CEPURL == "" {
		opts.CEPURL = cepURL
	}
	return &Client{opts: opts}
}

// CNPJ returns an establishment's record, or ErrNotFound when the CNPJ is not in the
// Receita's data. The CNPJ may come with or without its punctuation.
func (c *Client) CNPJ(ctx context.Context, cnpj string) (*CNPJ, error) {
	return get[CNPJ](ctx, c, c.opts.CNPJURL, c.opts.CNPJKey, "CNPJKey", "/v1/cnpj/"+cnpjPath(cnpj))
}

// CNPJNome returns only the company's names: lighter, to check whose a CNPJ is.
func (c *Client) CNPJNome(ctx context.Context, cnpj string) (*CompanyName, error) {
	return get[CompanyName](ctx, c, c.opts.CNPJURL, c.opts.CNPJKey, "CNPJKey", "/v1/cnpj/"+cnpjPath(cnpj)+"/nome")
}

// CEP returns a CEP's address, with the town's IBGE code and a point, or ErrNotFound.
func (c *Client) CEP(ctx context.Context, cep string) (*CEP, error) {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, cep)
	return get[CEP](ctx, c, c.opts.CEPURL, c.opts.CEPKey, "CEPKey", "/v1/cep/"+digits)
}

func cnpjPath(cnpj string) string {
	bare := strings.NewReplacer(".", "", "/", "", "-", "", " ", "").Replace(cnpj)
	return url.PathEscape(strings.ToUpper(bare))
}

func get[T any](ctx context.Context, c *Client, base, key, option, path string) (*T, error) {
	if key == "" {
		return nil, &Error{Status: http.StatusUnauthorized, Message: "set Options." + option}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	res, err := c.opts.HTTPClient.Do(req)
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
