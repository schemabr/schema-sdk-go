package cnpj

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDigits(t *testing.T) {
	for value, want := range map[string]bool{
		"33.000.167/0001-01": true,
		"33.000.167/0001-02": false,
		"12.ABC.345/01DE-35": true,
		"12.abc.345/01de-35": true,
		"12.ABC.345/01DE-34": false,
		"11.111.111/1111-11": false,
		"33000167":           false,
		"":                   false,
	} {
		if got := IsValid(value); got != want {
			t.Errorf("IsValid(%q) = %v", value, got)
		}
	}
	if got := Clean("12.abc.345/01de-35"); got != "12ABC34501DE35" {
		t.Errorf("Clean = %q", got)
	}
	for value, want := range map[string]string{
		"33000167000101": "33.000.167/0001-01", "33": "33", "330": "33.0", "": "",
	} {
		if got := Mask(value); got != want {
			t.Errorf("Mask(%q) = %q", value, got)
		}
	}
}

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
	c, seen := serve(t, 200, `{"cnpj":"33000167000101","razao_social":"Petrobras","nome_fantasia":null,
		"ativa":true,"simples":null,"mei":false,"cnae":null,"endereco":{"municipio":{"codigo_ibge":"3304557"}}}`)
	got, err := c.Get(context.Background(), "33.000.167/0001-01")
	if err != nil {
		t.Fatal(err)
	}
	if got.RazaoSocial != "Petrobras" || !got.Ativa || got.NomeFantasia != "" || got.CNAE != nil ||
		got.Endereco.Municipio.CodigoIBGE != "3304557" {
		t.Errorf("got %+v", got)
	}
	if got.Simples != nil || got.MEI == nil || *got.MEI {
		t.Errorf("simples %v, mei %v", got.Simples, got.MEI)
	}
	if seen.URL.Path != "/v1/cnpj/33000167000101" || seen.Header.Get("Authorization") != "Bearer sk_x" {
		t.Errorf("asked %s with %q", seen.URL.Path, seen.Header.Get("Authorization"))
	}
}

func TestNome(t *testing.T) {
	c, seen := serve(t, 200, `{"razao_social":"X"}`)
	if got, err := c.Nome(context.Background(), "12.abc.345/01de-35"); err != nil || got.RazaoSocial != "X" {
		t.Fatal(got, err)
	}
	if seen.URL.Path != "/v1/cnpj/12ABC34501DE35/nome" {
		t.Errorf("asked %s", seen.URL.Path)
	}
}

func TestErrors(t *testing.T) {
	ctx := context.Background()
	var e *Error
	c, _ := serve(t, 403, `{"error":"this key can't use this API"}`)
	if _, err := c.Get(ctx, "33000167000101"); !errors.As(err, &e) || e.Status != 403 || e.Message != "this key can't use this API" {
		t.Errorf("403: %v", err)
	}
	c, _ = serve(t, 502, `<html>`)
	if _, err := c.Get(ctx, "33000167000101"); !errors.As(err, &e) || e.Status != 502 || e.Message != "Bad Gateway" {
		t.Errorf("502: %v", err)
	}
}
