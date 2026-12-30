# schemabr

SDK oficial das APIs da [Schema](https://schema.com.br) para Go: CNPJ (Receita Federal, inclusive o CNPJ alfanumérico) e CEP (com código IBGE e coordenadas). Só a biblioteca padrão; Go 1.23+.

```bash
go get github.com/schemabr/schema-sdk-go
```

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/schemabr/schema-sdk-go/cep"
	"github.com/schemabr/schema-sdk-go/cnpj"
)

func main() {
	ctx := context.Background()
	empresas := cnpj.Client{Key: os.Getenv("SCHEMA_API_KEY")}
	enderecos := cep.Client{Key: os.Getenv("SCHEMA_API_KEY")}

	empresa, err := empresas.Get(ctx, "33.000.167/0001-01")
	if errors.Is(err, cnpj.ErrNotFound) {
		log.Fatal("o CNPJ não existe")
	} else if err != nil {
		log.Fatal(err)
	}
	fmt.Println(empresa.RazaoSocial, empresa.Ativa)

	endereco, err := enderecos.Get(ctx, "01001-000")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(endereco.Municipio.CodigoIBGE, endereco.Localizacao)

	cnpj.IsValid("12.ABC.345/01DE-35") // true: só os dígitos verificadores, sem rede
}
```

Cada API é um pacote: importe só os que usar. A mesma chave pode valer para todas, ou cada uma ter a sua.

As chaves são secretas: use o SDK no servidor. Crie as suas grátis em [schema.com.br/entrar](https://schema.com.br/entrar).

- `cnpj.Client`: `Get` e `Nome`. `cep.Client`: `Get`. Devolvem o recurso, ou `ErrNotFound` quando não existe (404).
- Outros erros (chave inválida ou sem acesso à API, créditos esgotados, formato errado) são `*cnpj.Error` ou `*cep.Error`, com `Status`.
- Um texto que a API responde como `null` vem como `""`; `Simples`, `MEI`, `CNAE` e `Localizacao` são ponteiros, `nil` quando não há valor.
- `cnpj.IsValid`, `cnpj.Clean`, `cnpj.Mask`: CNPJ numérico e alfanumérico, sem rede.

Documentação: [schema.com.br/docs](https://schema.com.br/docs/inicio).

## Publicar uma versão

Faça o commit e crie a tag `v<versão>` (`git tag v0.2.1 && git push origin v0.2.1`): o Go baixa direto do GitHub, sem outro passo.
