# Configuração

Escolha o ambiente antes de montar o `.env`. A [referência de variáveis](../referencia/environment-variables.md)
distingue os valores do [modelo da raiz](../../../.env.example) dos padrões do código.

| Execução | Origem da configuração | Banco de aplicação e sessões |
|---|---|---|
| [Compose da raiz](installation.md) | `.env` e bloco `environment` do serviço | O Compose monta as duas URLs com `POSTGRES_USER` e `POSTGRES_PASSWORD` no host `postgres` |
| [Binário com `-dev`](../desenvolvimento/development-guide.md) | Ambiente do processo e `.env` no diretório de execução | Informe os endereços acessíveis ao binário |
| Binário sem `-dev` | Ambiente do processo | Exporte as variáveis antes de iniciar |

## Banco e persistência

PostgreSQL é necessário para os dados da aplicação. Defina `POSTGRES_USERS_DB`
ou o conjunto completo de variáveis de conexão da [referência](../referencia/environment-variables.md).
Defina explicitamente `DATABASE_SAVE_MESSAGES`, mesmo que seja `false`.

O Compose define `POSTGRES_AUTH_DB` mesmo que essa variável esteja vazia no
`.env`. No binário local, informe a URL do PostgreSQL de autenticação ou
deixe `POSTGRES_AUTH_DB` vazia para guardar [sessões e enquetes em SQLite](../conceitos-core/database.md#sessões-e-enquetes-em-sqlite).

## Licença e pareamento

- `GLOBAL_API_KEY` é obrigatória. Gere um valor próprio e mantenha-o fora do controle de versão.
- Na primeira ativação, siga o [fluxo do Manager](installation.md#4-ative-a-licença).
  `EVOLUTION_OPERATOR_EMAIL` tenta a ativação automática com um e-mail já registrado.
  Se o cadastro não existir, conclua o fluxo manual.
- Para contas que exigem WebAuthn, defina `PASSKEY_PUBLIC_URL` com a URL base da API
  alcançável pelo navegador da extensão. Veja [pareamento com passkey](../guias-api/passkey-pairing.md).

## Integrações opcionais

Comece com `WEBHOOK_URL`, `AMQP_URL` e `NATS_URL` vazios e `MINIO_ENABLED=false`.
O Compose raiz não cria brokers nem armazenamento de objetos. Dentro do container,
`localhost` aponta para o próprio container.

Configure o [canal de eventos](../recursos-avancados/events-system.md) e depois
as [assinaturas da instância](../guias-api/api-instances.md#conectar-instância).
Para guardar mídia, configure [MinIO/S3](../recursos-avancados/media-storage.md).
Revise os destinos antes de habilitar `CONNECT_ON_STARTUP`.

## Logs e debug

Use `WADEBUG=INFO` e `LOGTYPE=console` como no modelo. A rotação por instância
em `LOG_DIRECTORY` é independente da rotação do Docker. Confira os limites
na [referência](../referencia/environment-variables.md#logs) e remova credenciais,
QRs e dados de usuários de qualquer trecho compartilhado.

## Aplicar mudanças

No Compose, valide com `docker compose config --quiet` e aplique com
`docker compose up -d`. Reiniciar o container existente não recarrega variáveis.
No binário, reinicie o processo com o ambiente atualizado. Verifique
`GET /server/ok` e depois o estado de cada instância.
