package schemabr

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCNPJHelpers(t *testing.T) {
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
		if got := IsValidCNPJ(value); got != want {
			t.Errorf("IsValidCNPJ(%q) = %v", value, got)
		}
	}
	if got := CleanCNPJ("12.abc.345/01de-35"); got != "12ABC34501DE35" {
		t.Errorf("CleanCNPJ = %q", got)
	}
	for value, want := range map[string]string{
		"33000167000101": "33.000.167/0001-01", "33": "33", "330": "33.0", "": "",
	} {
		if got := MaskCNPJ(value); got != want {
			t.Errorf("MaskCNPJ(%q) = %q", value, got)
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
	return New(Options{CNPJKey: "sk_cnpj_x", CEPKey: "sk_ceps_x", CNPJURL: s.URL, CEPURL: s.URL}), seen
}

func TestCNPJ(t *testing.T) {
	c, seen := serve(t, 200, `{"cnpj":"33000167000101","razao_social":"Petrobras","nome_fantasia":null,
		"ativa":true,"simples":null,"mei":false,"cnae":null,"endereco":{"municipio":{"codigo_ibge":"3304557"}}}`)
	got, err := c.CNPJ(context.Background(), "33.000.167/0001-01")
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
	if seen.URL.Path != "/v1/cnpj/33000167000101" || seen.Header.Get("Authorization") != "Bearer sk_cnpj_x" {
		t.Errorf("asked %s with %q", seen.URL.Path, seen.Header.Get("Authorization"))
	}
}

func TestCNPJNome(t *testing.T) {
	c, seen := serve(t, 200, `{"razao_social":"X"}`)
	if got, err := c.CNPJNome(context.Background(), "12.abc.345/01de-35"); err != nil || got.RazaoSocial != "X" {
		t.Fatal(got, err)
	}
	if seen.URL.Path != "/v1/cnpj/12ABC34501DE35/nome" {
		t.Errorf("asked %s", seen.URL.Path)
	}
}

func TestCEP(t *testing.T) {
	c, seen := serve(t, 200, `{"cep":"01001000","localizacao":{"latitude":-23.5,"longitude":-46.6},"enderecos":3}`)
	got, err := c.CEP(context.Background(), "01001-000")
	if err != nil || got.Localizacao == nil || got.Localizacao.Latitude != -23.5 || *got.Enderecos != 3 {
		t.Fatal(got, err)
	}
	if seen.URL.Path != "/v1/cep/01001000" || seen.Header.Get("Authorization") != "Bearer sk_ceps_x" {
		t.Errorf("asked %s", seen.URL.Path)
	}
}

func TestErrors(t *testing.T) {
	ctx := context.Background()
	c, _ := serve(t, 404, `{"error":"cep not found"}`)
	if got, err := c.CEP(ctx, "00000000"); got != nil || !errors.Is(err, ErrNotFound) {
		t.Errorf("404: %v, %v", got, err)
	}
	var e *Error
	c, _ = serve(t, 401, `{"error":"invalid or revoked key"}`)
	if _, err := c.CNPJ(ctx, "33000167000101"); !errors.As(err, &e) || e.Status != 401 || e.Message != "invalid or revoked key" {
		t.Errorf("401: %v", err)
	}
	c, _ = serve(t, 502, `<html>`)
	if _, err := c.CNPJ(ctx, "33000167000101"); !errors.As(err, &e) || e.Status != 502 || e.Message != "Bad Gateway" {
		t.Errorf("502: %v", err)
	}
	if _, err := New(Options{}).CEP(ctx, "01001000"); !errors.As(err, &e) || e.Status != 401 {
		t.Errorf("no key: %v", err)
	}
	c, _ = serve(t, 200, `{`)
	if _, err := c.CEP(ctx, "01001000"); err == nil {
		t.Error("a broken answer gave no error")
	}
}
