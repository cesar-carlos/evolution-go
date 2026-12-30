# Variáveis de ambiente

A [configuração](../fundamentos/configuration.md) explica onde definir os valores.
Compare o [modelo da raiz](../../../.env.example), o [carregador](../../../pkg/config/config.go)
e o [Compose](../../../docker-compose.yml). Um valor preenchido no modelo pode
diferir do comportamento quando a variável está ausente. Use `true` e `false`
em minúsculas para as opções booleanas.

## Servidor e bancos

| Variável | Comportamento |
|---|---|
| `SERVER_PORT` | Defina explicitamente no binário. O modelo usa 8080. O Compose usa 8081 se vazia ou ausente |
| `GIN_MODE` | Use `release` em produção. O Compose lê o valor do arquivo `.env`. Para o binário nativo, exporte a variável antes de iniciar o processo. |
| `GLOBAL_API_KEY` | Obrigatória. Chave administrativa, diferente do token de cada instância |
| `POSTGRES_USERS_DB` | URL ou DSN do PostgreSQL da aplicação. No Compose aponta para `evogo_users` |
| `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Na ausência de `POSTGRES_USERS_DB`, o binário exige os cinco valores |
| `POSTGRES_AUTH_DB` | PostgreSQL para sessões e enquetes. Vazia seleciona [SQLite](../conceitos-core/database.md#sessões-e-enquetes-em-sqlite). O Compose define `evogo_auth` |
| `DATABASE_SAVE_MESSAGES` | Obrigatória, inclusive quando `false`. Controla a persistência de mensagens |
| `EVOLUTION_IMAGE` | Seleção de imagem pelo Compose. Para reproduzir uma release, prefira o digest verificado |

O Compose usa `POSTGRES_USER` (padrão `evogo`) e `POSTGRES_PASSWORD` (forneça uma senha)
para inicializar o banco e montar ambas as URLs. O modelo da raiz mostra as URLs
para execução fora do container. Veja o [ambiente mínimo](../fundamentos/installation.md#2-prepare-o-ambiente).

## Conexão e identificação

| Variável | Comportamento |
|---|---|
| `CLIENT_NAME`, `OS_NAME` | Identificação do cliente. O modelo usa `evolution` e `Evolution GO` |
| `CONNECT_ON_STARTUP` | Reconexão na inicialização. Ausente vale `false`, o modelo usa `true` |
| `CHECK_USER_EXISTS` | A consulta de cadastro antes do envio fica ativa salvo `false` explícito |
| `QRCODE_MAX_COUNT` | Limite de QRs por sequência. Ausente vale 5 |
| `EVOLUTION_OPERATOR_EMAIL` | E-mail já cadastrado para a tentativa de ativação automática da licença |
| `PASSKEY_PUBLIC_URL` | Base pública da API acessível ao navegador para [WebAuthn](../guias-api/passkey-pairing.md) |
| `PROXY_HOST`, `PROXY_PORT`, `PROXY_USERNAME`, `PROXY_PASSWORD` | Parâmetros do proxy global |
| `PROXY_PROTOCOL` | `http`, `https` ou `socks5`. Consulte a inferência por porta no modelo |
| `WHATSAPP_VERSION_MAJOR`, `WHATSAPP_VERSION_MINOR`, `WHATSAPP_VERSION_PATCH` | Componentes de versão lidos pela configuração. Deixe ausentes no fluxo normal |

## Eventos

| Variável | Comportamento |
|---|---|
| `WEBHOOK_URL` | Destino global. Deixe vazio se não houver receptor autorizado |
| `WEBHOOK_DURABLE_QUEUE` | Apenas `true` ativa a [fila no PostgreSQL](../../fork/WEBHOOK-DELIVERY.md#fila-persistente-opcional). Padrão `false` |
| `WEBHOOK_QUEUE_KEY` | Chave independente de 32 bytes aleatórios em Base64 padrão. Obrigatória e estável no modo persistente |
| `WEBHOOK_FILES` | Controle de arquivos no webhook. Ausente vale `true` |
| `AMQP_URL` | Endereço `amqp://` ou `amqps://`. Vazio evita conexão inicial com RabbitMQ |
| `AMQP_GLOBAL_ENABLED` | Ativa o modo global quando `true` |
| `AMQP_GLOBAL_EVENTS`, `AMQP_SPECIFIC_EVENTS` | Categorias globais e eventos específicos separados por vírgula |
| `NATS_URL` | Vazio evita conexão com NATS |
| `NATS_GLOBAL_ENABLED`, `NATS_GLOBAL_EVENTS` | Modo global e categorias separadas por vírgula, por exemplo `BUTTON_CLICK` |
| `EVENT_IGNORE_GROUP`, `EVENT_IGNORE_STATUS` | Filtros globais para grupos e status |

Para os nomes aceitos em `subscribe` e os canais de cada instância, veja o
[sistema de eventos](../recursos-avancados/events-system.md). Os limites do
[webhook](../../fork/WEBHOOK-DELIVERY.md) são fixos no produtor.

## Mídia

| Variável | Comportamento |
|---|---|
| `MINIO_ENABLED` | Ativa o armazenamento com `true`. O modelo o ativa e o roteiro mínimo o desativa |
| `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET` | Obrigatórias quando ativado. O bucket do modelo é `evolution-media` |
| `MINIO_USE_SSL`, `MINIO_REGION` | TLS com `true` e região do armazenamento |
| `API_AUDIO_CONVERTER`, `API_AUDIO_CONVERTER_KEY` | Endereço e chave para conversão externa opcional de áudio |
| `LINK_PREVIEW_ALLOW_PRIVATE` | Permite acesso a destinos privados nas prévias se `true`. Mantenha `false` no uso normal |

## Logs

| Variável | Valor ou função |
|---|---|
| `WADEBUG` | Nível de log do WhatsApp. O modelo usa `INFO` |
| `LOGTYPE` | O modelo usa `console`. `LOG_TYPE` é o nome legado |
| `LOG_DIRECTORY` | `./logs` por padrão, com arquivos por instância |
| `LOG_MAX_SIZE` | 100 MB por arquivo |
| `LOG_MAX_BACKUPS` | 5 arquivos de backup |
| `LOG_MAX_AGE` | 30 dias |
| `LOG_COMPRESS` | `true` por padrão |

A rotação do Docker é configurada no Compose. As variáveis do
[monitor externo](../../../scripts/monitor/monitor.env.example) pertencem ao
processo de monitoramento.
