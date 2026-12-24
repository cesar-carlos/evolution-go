# Desenvolvimento local

Para executar sem instalar a ferramenta Go, use a
[instalação com Docker](../fundamentos/installation.md). Para trabalhar no
código, execute os comandos abaixo na raiz do fork.

## Ambiente

Use a versão declarada em [go.mod](../../../go.mod) (Go 1.26.0),
CGO e um compilador C compatível. No Ubuntu, a [CI](../../../.github/workflows/quality.yml)
instala `build-essential`, `libjpeg-dev`, `libwebp-dev`, `ffmpeg` e
`poppler-utils`. O [Dockerfile](../../../Dockerfile) mostra os pacotes para Alpine.

```sh
go version
go env CGO_ENABLED CC
go mod download
go mod verify
go build ./...
```

O `replace` de whatsmeow em `go.mod` faz parte da distribuição.
Preserve as versões fixadas ao preparar o ambiente.

## Executar a API

Prepare dois bancos PostgreSQL locais acessíveis pelo processo. O Compose da
raiz não publica a porta do banco no host. Se quiser usar esse conjunto sem
mudar a rede, execute também a API no Compose com uma [imagem local](../deploy-producao/docker-deployment.md#escolher-a-imagem).

Para o binário, use o [ambiente mínimo](../fundamentos/installation.md#2-prepare-o-ambiente)
e acrescente as URLs reais dos dois bancos no `.env`. Substitua os marcadores.
O exemplo pressupõe PostgreSQL local. Use os parâmetros TLS do seu servidor
ao acessar um banco remoto.

```dotenv
POSTGRES_USERS_DB=postgresql://USUARIO:SENHA@localhost:5432/evogo_users?sslmode=disable
POSTGRES_AUTH_DB=postgresql://USUARIO:SENHA@localhost:5432/evogo_auth?sslmode=disable
```

Em shell Unix, `make dev` injeta [VERSION](../../../VERSION) e carrega o `.env`.
No PowerShell, use o equivalente abaixo.

```powershell
$version = (Get-Content -Raw VERSION).Trim()
go run -ldflags "-X main.version=$version" ./cmd/evolution-go -dev
```

Execute a partir da raiz para servir `manager/dist` e `web/sender`. Sem `-dev`,
o binário lê as variáveis do processo. Confira [saúde e licença](../fundamentos/installation.md#3-inicie-e-verifique)
antes de chamar a API.

## Alterar e validar

1. Consulte [AGENTS.md](../../../AGENTS.md) e busque a implementação no
   [índice](../../fork/PATCHES.md). Se o ajuste for HTTP, siga a rota em
   [routes.go](../../../pkg/routes/routes.go) até o handler e o serviço.
2. Cubra o comportamento alterado nos testes do pacote e dos consumidores.
   Para um PR, confira o [guia de contribuição](contributing.md).
3. Confira os [comandos](../../../COMMANDS.md) de compilação, validação e Swagger.
   Para depurar com uma IDE, configure o diretório de trabalho na raiz, o
   pacote `./cmd/evolution-go` e o argumento `-dev`.
4. Revise o diff e descreva os testes executados e as limitações. Para falhas
   de configuração ou conexão, siga o [diagnóstico](debugging.md).
