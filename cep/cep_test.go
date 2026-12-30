package cep

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serve(t *testing.T, status int, body string) (*Client, *http.Request) {
	t.Helper()
	seen := new(http.Request)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = *r
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(s.Close)
	return &Client{Key: "sk_x", BaseURL: s.URL}, seen
}

func TestGet(t *testing.T) {
	c, seen := serve(t, 200, `{"cep":"01001000","localizacao":{"latitude":-23.5,"longitude":-46.6},"enderecos":3}`)
	got, err := c.Get(context.Background(), "01001-000")
	if err != nil || got.Localizacao == nil || got.Localizacao.Latitude != -23.5 || *got.Enderecos != 3 {
		t.Fatal(got, err)
	}
	if seen.URL.Path != "/v1/cep/01001000" || seen.Header.Get("Authorization") != "Bearer sk_x" {
		t.Errorf("asked %s", seen.URL.Path)
	}
}

func TestErrors(t *testing.T) {
	ctx := context.Background()
	c, _ := serve(t, 404, `{"error":"cep not found"}`)
	if got, err := c.Get(ctx, "00000000"); got != nil || !errors.Is(err, ErrNotFound) {
		t.Errorf("404: %v, %v", got, err)
	}
	var e *Error
	if _, err := (&Client{}).Get(ctx, "01001000"); !errors.As(err, &e) || e.Status != 401 {
		t.Errorf("no key: %v", err)
	}
	c, _ = serve(t, 200, `{`)
	if _, err := c.Get(ctx, "01001000"); err == nil {
		t.Error("a broken answer gave no error")
	}
}
