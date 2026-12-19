# Comandos do Evolution Go

Execute na raiz do repositório. Para a primeira instalação, prepare o
[ambiente do Compose](docs/wiki/fundamentos/installation.md) ou o
[ambiente Go](docs/wiki/desenvolvimento/development-guide.md).
O [Makefile](Makefile) pressupõe um shell Unix.

## Docker Compose

| Objetivo | Comando |
|---|---|
| Validar o arquivo sem imprimir segredos | `docker compose config --quiet` |
| Conferir as imagens selecionadas | `docker compose config --images` |
| Iniciar ou aplicar a configuração | `docker compose up -d` |
| Consultar estado e portas | `docker compose ps` |
| Consultar os últimos logs | `docker compose logs --tail=100 evolution-go postgres` |
| Parar com tempo para encerrar sessões | `docker compose stop -t 35` |
| Retomar containers existentes | `docker compose start` |

Com `SERVER_PORT=8080`, use `curl -fsS http://localhost:8080/server/ok`.
Para testar código local, [compile e selecione a imagem](docs/wiki/deploy-producao/docker-deployment.md#escolher-a-imagem).
O comando `up` da raiz usa a imagem selecionada em `EVOLUTION_IMAGE` ou a tag
definida no Compose.

## Desenvolvimento

| Comando | Resultado |
|---|---|
| `make help` | Lista os alvos do Makefile |
| `make dev` | Executa com `-dev` e lê `.env` |
| `make build` | Gera `build/evolution-go` com a versão do arquivo [VERSION](VERSION) |
| `make watch` | Desenvolvimento com recarga se Air estiver instalado |
| `make test-coverage` | Executa os testes e gera cobertura |
| `make swagger` | Regenera a documentação a partir das anotações quando o contrato HTTP muda. Requer `swag` |

Consulte o [Swagger local](http://localhost:8080/swagger/index.html) com a API
em execução. Preserve os arquivos gerados em mudanças exclusivamente editoriais.

## Validação

Siga [AGENTS.md](AGENTS.md) para escolher pacotes e consumidores. Exemplo para
alterações concorrentes no módulo de eventos, com CGO e compilador C disponíveis.

```sh
go test ./pkg/events/...
go vet ./pkg/events/...
go test -race ./pkg/events/...
```

A [CI](.github/workflows/quality.yml) inclui a sequência abaixo.

```sh
go build ./...
go vet ./...
go test -timeout 5m ./...
go test -race -timeout 5m ./...
```

Use `gofmt -w` apenas nos arquivos Go alterados. Tanto `make fmt` quanto
`make check` formatam o projeto inteiro. Para documentação isolada, valide
links e exemplos e revise `git diff --check` e `git diff`.

Para publicar ou reverter uma versão do fork, siga o [guia de manutenção](docs/fork/MAINTENANCE.md).
