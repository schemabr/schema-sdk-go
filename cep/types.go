package cep

// A text the API answers as null is an empty string here; where null means something else
// than the zero value, the field is a pointer.

// Municipio is a town and its IBGE code.
type Municipio struct {
	CodigoIBGE string `json:"codigo_ibge"`
	Nome       string `json:"nome"`
}

// Localizacao is a point.
type Localizacao struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Endereco is a CEP's address.
type Endereco struct {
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
