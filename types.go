package schemabr

// A text the API answers as null is an empty string here; where null means something else
// than the zero value, the field is a pointer.

// Code is a code and its description, as the Receita publishes them.
type Code struct {
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
}

// Municipio is a town and its IBGE code.
type Municipio struct {
	CodigoIBGE string `json:"codigo_ibge"`
	Nome       string `json:"nome"`
}

// Endereco is an establishment's address.
type Endereco struct {
	Logradouro  string    `json:"logradouro"`
	Numero      string    `json:"numero"`
	Complemento string    `json:"complemento"`
	Bairro      string    `json:"bairro"`
	CEP         string    `json:"cep"`
	Municipio   Municipio `json:"municipio"`
	UF          string    `json:"uf"`
}

// CNPJ is an establishment (head office or branch).
type CNPJ struct {
	CNPJ         string `json:"cnpj"`
	RazaoSocial  string `json:"razao_social"`
	NomeFantasia string `json:"nome_fantasia"`
	Matriz       bool   `json:"matriz"`
	Ativa        bool   `json:"ativa"`
	// Situacao: 01 Nula, 02 Ativa, 03 Suspensa, 04 Inapta, 08 Baixada.
	Situacao            Code     `json:"situacao"`
	DataSituacao        string   `json:"data_situacao"`         // YYYY-MM-DD
	DataInicioAtividade string   `json:"data_inicio_atividade"` // YYYY-MM-DD
	Simples             *bool    `json:"simples"`               // nil when the Receita doesn't say
	MEI                 *bool    `json:"mei"`                   // nil when the Receita doesn't say
	CNAE                *Code    `json:"cnae"`
	Endereco            Endereco `json:"endereco"`
	Telefone            string   `json:"telefone"`
	Email               string   `json:"email"`
}

// CompanyName holds only a company's names.
type CompanyName struct {
	CNPJ         string `json:"cnpj"`
	RazaoSocial  string `json:"razao_social"`
	NomeFantasia string `json:"nome_fantasia"`
}

// Localizacao is a point.
type Localizacao struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// CEP is a postal code's address.
type CEP struct {
	CEP              string       `json:"cep"`
	Logradouro       string       `json:"logradouro"`
	Bairro           string       `json:"bairro"`
	Municipio        Municipio    `json:"municipio"`
	UF               string       `json:"uf"`
	Localizacao      *Localizacao `json:"localizacao"` // nil when there is no point
	Enderecos        *int         `json:"enderecos"`
	Estabelecimentos *int         `json:"estabelecimentos"`
	Fonte            string       `json:"fonte"` // cnefe, receita or cnefe+receita
}
