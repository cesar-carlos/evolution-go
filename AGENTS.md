# Evolution Go · instruções globais

API WhatsApp em Go/Gin. Trabalhe no escopo pedido e preserve alterações existentes.
Respeite contratos, estilo do módulo e o fluxo handler → service → repository.
Priorize correção, isolamento por instância, cancelamento e liberação de recursos.
Nunca exponha credenciais, QR ou mensagens.
Testes locais não usam produção, WhatsApp real nem `scripts/internal-e2e`.

## Como selecionar o contexto

1. Busque o assunto, rota ou arquivo no [índice de implementações](docs/fork/PATCHES.md).
   Na raiz, use `rg -i 'webhook' docs/fork/PATCHES.md` ou
   `git grep -i 'webhook' -- docs/fork/PATCHES.md`.
   Se já sabe o ID, abra diretamente `docs/fork/patches/F-NNN.md`.
2. Leia só a ficha afetada, a função e os testes correspondentes. Sem ficha,
   parta de `pkg/<domínio>` ou busque a rota em `pkg/routes/routes.go`.
   Siga chamadas e consumidores quando o ajuste atravessar limites do módulo.
   Pesquise seções por título. Evite carregar históricos, wiki, bundles ou
   Swagger completos. Use `VERSION`, `go.mod` e `.env.example` conforme a pergunta.
3. Antes de alterar o fork, aplique a [política](docs/fork/MAINTENANCE.md)
   e atualize as fichas afetadas. Em `docs/fork/`, use `UPSTREAM.md` para
   sincronizar a base e revisar **todos os itens ativos**, `PUBLISH.md` para publicar e
   `DEPLOY.md` para implantar ou reverter. São operações distintas.

## Regras por tarefa

Consulte apenas as regras aplicáveis em `.cursor/rules/<nome>.mdc`, mesmo
sem carregamento automático. Não releia o que já entrou no contexto.

| Alteração | Regra |
|---|---|
| Escopo e revisão do diff | `fork-community-scope` |
| Go e testes de comportamento | `go-standards` para Go, `testing-quality` para lógica, testes ou CI |
| Camadas, interfaces ou refatoração | `architecture-solid-clean`, `maintainability-modern-go` conforme o caso |
| HTTP, autenticação ou Swagger | `gin-api-swagger` |
| Sessão, envio, pareamento ou protocolo | `whatsmeow-integration` |
| Banco ou migrações | `persistence` |
| Publicação de eventos | `events` |
| Mídia no MinIO | `media-storage` |
| Logs ou telemetria | `logging` |
| Configuração ou Docker | `config-deploy` |
| Documentação ou contribuição | `documentation` ou `contributing` (commit e PR) |

## Valide o que mudou

- Use `gofmt -w` só nos arquivos Go alterados. Rode `go test` e `go vet` nos pacotes
  afetados e consumidores. Para concorrência, também `go test -race` com CGO.
  Cubra regressões. [Comandos e CI](COMMANDS.md#validação).
- Se o contrato HTTP mudar, atualize anotações e rode `make swagger`. Não edite gerados.
  Se a configuração mudar, ajuste `.env.example` da raiz. Documente incompatibilidades e migração.
- Para documentação isolada, confira links, exemplos e consistência. Dispensa testes Go.
- Revise o diff, novos arquivos e `git diff --check`. Informe verificações e limitações.
