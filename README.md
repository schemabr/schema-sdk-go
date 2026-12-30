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

	schemabr "github.com/schemabr/schema-sdk-go"
)

func main() {
	ctx := context.Background()
	schema := schemabr.New(schemabr.Options{
		CNPJKey: os.Getenv("CNPJ_API_KEY"),
		CEPKey:  os.Getenv("CEPS_API_KEY"),
	})

	schemabr.IsValidCNPJ("12.ABC.345/01DE-35") // true: só os dígitos verificadores, sem rede

	empresa, err := schema.CNPJ(ctx, "33.000.167/0001-01")
	if errors.Is(err, schemabr.ErrNotFound) {
		log.Fatal("o CNPJ não existe")
	} else if err != nil {
		log.Fatal(err)
	}
	fmt.Println(empresa.RazaoSocial, empresa.Ativa)

	cep, err := schema.CEP(ctx, "01001-000")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(cep.Municipio.CodigoIBGE, cep.Localizacao)
}
```

As chaves são secretas: use o SDK no servidor. Crie as suas grátis em [schema.com.br/entrar](https://schema.com.br/entrar).

- `CNPJ`, `CNPJNome`, `CEP`: o recurso, ou `ErrNotFound` quando não existe (404).
- Outros erros (chave inválida, formato errado) são `*schemabr.Error`, com `Status`.
- Um texto que a API responde como `null` vem como `""`; `Simples`, `MEI`, `CNAE` e `Localizacao` são ponteiros, `nil` quando não há valor.
- `IsValidCNPJ`, `CleanCNPJ`, `MaskCNPJ`: CNPJ numérico e alfanumérico, sem rede.

Documentação: [schema.com.br/docs](https://schema.com.br/docs/inicio).

## Publicar uma versão

Faça o commit e crie a tag `v<versão>` (`git tag v0.2.1 && git push origin v0.2.1`): o Go baixa direto do GitHub, sem outro passo.
