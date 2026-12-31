# Inventário de diferenças do fork

[Busque](../../COMMANDS.md#índice-de-implementações) por rota, termo, arquivo ou ID.
O primeiro link de cada item abre a ficha com o estado e as decisões.
Os seguintes levam ao código, teste ou guia pertinente. São pontos de partida.
Para rotas sem ficha, consulte [routes.go](../../pkg/routes/routes.go)
e o [guia do domínio](../wiki/README.md).

[Regras de manutenção](MAINTENANCE.md) · [Base oficial](../../.github/upstream-base.json) ·
[Versão do fork](../../VERSION) · [Evidências por release](releases/)

## Outros pontos de entrada

| Tema | Código | Guia |
|---|---|---|
| Autenticação HTTP, 401, apikey | [Auth e AuthAdmin](../../pkg/middleware/auth_middleware.go) | [Diagnóstico no ERP](LOGS.md#diagnóstico-de-401-no-erp) |
| QR e cerimônia passkey | [Handler e store](../../pkg/passkey/) | [Pareamento](../wiki/guias-api/passkey-pairing.md) |
| Blocklist, PN e LID | [Resposta](../../pkg/user/handler/blocklist_response.go) | [Migração](UPGRADE-0.7.3.md) |
| RabbitMQ e AMQP | [Producer](../../pkg/events/rabbitmq/) | [Eventos](../wiki/recursos-avancados/events-system.md) |
| Configuração, licença, inicialização | [Entrypoint](../../cmd/evolution-go/main.go) e [config](../../pkg/config/) | [Variáveis](../wiki/referencia/environment-variables.md) |

## F-001 — Avatar: JID canônico, prazos e contrato HTTP

[/user/avatar](patches/F-001.md) · [avatar_query.go](../../pkg/user/service/avatar_query.go) · [avatar_query_test.go](../../pkg/user/service/avatar_query_test.go) · [Guia](../wiki/guias-api/api-user.md)

[Avatar de comunidade](../../pkg/user/service/community_avatar_test.go) · [Contrato HTTP](patches/F-030.md) · [Cooldown](patches/F-031.md)

## F-002 — Informações de usuário com PictureURL e enriquecimento limitado

[/user/info](patches/F-002.md) · [user_queries.go](../../pkg/user/service/user_queries.go) · [user_queries_test.go](../../pkg/user/service/user_queries_test.go) · [Guia](../wiki/guias-api/api-user.md)

## F-003 — Descriptografia de edições e flags de ação nos eventos

[Edit / Revoke](patches/F-003.md) · [message_edits.go](../../pkg/whatsmeow/service/message_edits.go) · [message_edits_handler_test.go](../../pkg/whatsmeow/service/message_edits_handler_test.go) · [Guia](../wiki/recursos-avancados/events-system.md)

## F-004 — WebSocket: escritas serializadas e ciclo de vida

[WebSocket](patches/F-004.md) · [websocket_producer.go](../../pkg/events/websocket/websocket_producer.go) · [websocket_lifecycle_test.go](../../pkg/events/websocket/websocket_lifecycle_test.go) · [Guia](../wiki/recursos-avancados/events-system.md)

## F-005 — Configurações parciais e isolamento da instância

[/instance/connect e advanced-settings](patches/F-005.md) · [connect_settings.go](../../pkg/instance/service/connect_settings.go) · [advanced_settings_test.go](../../pkg/instance/handler/advanced_settings_test.go) · [Guia](../wiki/guias-api/api-instances.md)

## F-006 — Menções em mídia, botões, listas e mensagens encapsuladas

[Menções PN/LID](patches/F-006.md) · [mention.go](../../pkg/sendMessage/service/mention.go) · [send_service_mention_test.go](../../pkg/sendMessage/service/send_service_mention_test.go) · [Guia](../wiki/guias-api/api-messages.md)

## F-007 — Middleware de participantes de grupo aceita arrays

[/group/participant](patches/F-007.md) · [jid_validation_middleware.go](../../pkg/middleware/jid_validation_middleware.go) · [Guia](../wiki/guias-api/api-groups.md) · Teste HTTP pendente

## F-008 — Logs: configuração e redução da exposição de credenciais

[Logs, apikey e token](patches/F-008.md) · [sanitize.go](../../pkg/logger/sanitize.go) · [session_logs_test.go](../../pkg/whatsmeow/service/session_logs_test.go) · [Guia](LOGS.md)

## F-009 — Compose local e limites operacionais

[Docker Compose](patches/F-009.md) · [docker-compose.yml](../../docker-compose.yml) · [Guia](../wiki/deploy-producao/docker-deployment.md)

## F-010 — Roteiros opcionais de integração do fork

[E2E com envio real](patches/F-010.md) · [run.sh](../../scripts/internal-e2e/run.sh) · [Guia](../../scripts/internal-e2e/README.md)

## F-011 — Instruções de IA, qualidade e geração de documentação

[AGENTS, regras, docs, Swagger e CI](patches/F-011.md) · [AGENTS.md](../../AGENTS.md) · [quality.yml](../../.github/workflows/quality.yml) · [Guia](DOCUMENTATION-REVIEW.md)

## F-012 — Base rastreável, versionamento e publicação independente

[Release, GHCR e imagens](patches/F-012.md) · [release.py](../../scripts/release/release.py) · [test_release.py](../../scripts/release/test_release.py) · [Guia](PUBLISH.md)

## F-013 — Protocolo interativo e seleção sem ambiguidade

[/send/button e /send/list](patches/F-013.md) · [interactive_messages.go](../../pkg/sendMessage/service/interactive_messages.go) · [interactive_messages_test.go](../../pkg/sendMessage/service/interactive_messages_test.go) · [Guia](../wiki/guias-api/api-interactive.md)

## F-014 — Parsing de respostas interativas

[ButtonClick e native-flow](patches/F-014.md) · [button_click.go](../../pkg/whatsmeow/service/button_click.go) · [button_click_test.go](../../pkg/whatsmeow/service/button_click_test.go) · [Guia](../wiki/recursos-avancados/events-system.md)

## F-015 — Dimensões, EXIF e limites de miniaturas

[Imagem e thumbnail](patches/F-015.md) · [image_metadata.go](../../pkg/sendMessage/service/image_metadata.go) · [thumbnail_test.go](../../pkg/sendMessage/service/thumbnail_test.go) · [Guia](../wiki/guias-api/api-messages.md)

## F-016 — Preview de links com fallback, contexto e fetch limitado

[/send/link](patches/F-016.md) · [link_preview_http.go](../../pkg/sendMessage/service/link_preview_http.go) · [link_preview_regression_test.go](../../pkg/sendMessage/service/link_preview_regression_test.go) · [Guia](../wiki/guias-api/api-messages.md)

## F-017 — Menu acessível do Manager em dispositivos touch

[Manager mobile](patches/F-017.md) · [manager-mobile.js](../../manager/dist/assets/manager-mobile.js) · [manager.test.cjs](../../tests/ui/manager.test.cjs)

## F-018 — Sender com autenticação de instância e recursos limitados

[/sender](patches/F-018.md) · [sender_handler.go](../../pkg/sender/handler/sender_handler.go) · [sender.test.cjs](../../tests/ui/sender.test.cjs) · [Guia](SENDER.md)

## F-019 — Store de autenticação compartilhado e recuperável

[PostgreSQL, SQLite e sessões](patches/F-019.md) · [auth_store.go](../../pkg/whatsmeow/service/auth_store.go) · [auth_store_test.go](../../pkg/whatsmeow/service/auth_store_test.go) · [Guia](../wiki/conceitos-core/database.md)

[Recuperação na inicialização](../../pkg/whatsmeow/service/auth_startup.go) · [Testes](../../pkg/whatsmeow/service/auth_startup_test.go)

## F-020 — Ciclo de conexão por instância e encerramento dos workers

[Reconexão, reconnect, shutdown e passkey](patches/F-020.md) · [session_lifecycle.go](../../pkg/whatsmeow/service/session_lifecycle.go) · [session_lifecycle_test.go](../../pkg/whatsmeow/service/session_lifecycle_test.go) · [Guia](SESSIONS.md)

[Retomada de sessões](../../pkg/whatsmeow/service/session_shutdown.go) · [Regressões de encerramento](../../pkg/whatsmeow/service/session_shutdown_test.go) · [Teste PostgreSQL](../../pkg/instance/repository/session_shutdown_test.go)

## F-021 — QR após logout remoto e favicon do Manager

[/instance/qr e logout remoto 401](patches/F-021.md) · [whatsmeow.go](../../pkg/whatsmeow/service/whatsmeow.go) · [session_logout_test.go](../../pkg/whatsmeow/service/session_logout_test.go) · [Guia](../wiki/recursos-avancados/qrcode-connection.md)

## F-022 — Versão do handshake rejeitada com HTTP 405

[Versão Web e handshake 405](patches/F-022.md) · [whatsmeow.go](../../pkg/whatsmeow/service/whatsmeow.go) · [web_version_test.go](../../pkg/whatsmeow/service/web_version_test.go)

## F-023 — Evento Archive não pode entrar em panic

[Archive / archiveEventData](patches/F-023.md) · [whatsmeow.go](../../pkg/whatsmeow/service/whatsmeow.go) · [web_version_test.go](../../pkg/whatsmeow/service/web_version_test.go) · [Guia](../wiki/recursos-avancados/events-system.md)

## F-024 — Alerta por e-mail quando a API ou as sessões permanecem fora

[Monitor SMTP](patches/F-024.md) · [watch.py](../../scripts/monitor/watch.py) · [test_watch.py](../../scripts/monitor/test_watch.py) · [Guia](../../scripts/monitor/monitor.env.example)

## F-025 — Confirmação de nós status do WhatsApp

[Status e confirmação de recebimento](patches/F-025.md) · [Filtro de status](../../pkg/whatsmeow/service/event_diagnostics.go) · [Testes](../../pkg/whatsmeow/service/event_diagnostics_test.go) · [Histórico](HISTORY.md#release-073-cesar15)

## F-026 — Validação e falhas de mídia no carrossel

[/send/carousel](patches/F-026.md) · [carousel_validation.go](../../pkg/sendMessage/service/carousel_validation.go) · [carousel_test.go](../../pkg/sendMessage/service/carousel_test.go) · [Guia](CAROUSEL-NATS.md)

## F-027 — BUTTON_CLICK no NATS global

[NATS global e ButtonClick](patches/F-027.md) · [whatsmeow.go](../../pkg/whatsmeow/service/whatsmeow.go) · [global_button_click_test.go](../../pkg/whatsmeow/service/global_button_click_test.go) · [Guia](CAROUSEL-NATS.md)

## F-028 — Metadados de transporte de listas e carrosséis

[Listas e carrossel no transporte](patches/F-028.md) · [interactive_nodes.go](../../pkg/sendMessage/service/interactive_nodes.go) · [interactive_nodes_test.go](../../pkg/sendMessage/service/interactive_nodes_test.go) · [Guia](INTERACTIVE-COMPATIBILITY.md)

## F-029 — Falhas e recuperação do producer NATS

[Core NATS](patches/F-029.md) · [nats_producer.go](../../pkg/events/nats/nats_producer.go) · [nats_producer_test.go](../../pkg/events/nats/nats_producer_test.go) · [Guia](NATS-DELIVERY.md)

## F-030 — Avatar: 404 ausente e 403 oculta, sem 500

[/user/avatar 403 e 404](patches/F-030.md) · [user_handler.go](../../pkg/user/handler/user_handler.go) · [user_wa_error_test.go](../../pkg/user/handler/user_wa_error_test.go) · [Guia](../wiki/guias-api/api-user.md)

## F-031 — Cooldown por instância após rate-overlimit

[/user/info e /user/avatar 429](patches/F-031.md) · [query_budget.go](../../pkg/user/service/query_budget.go) · [query_budget_test.go](../../pkg/user/service/query_budget_test.go) · [Guia](../wiki/guias-api/api-user.md)

## F-032 — Cache curto e coalescência de `/user/info`

[/user/info cache](patches/F-032.md) · [user_info_cache.go](../../pkg/user/service/user_info_cache.go) · [user_info_cache_test.go](../../pkg/user/service/user_info_cache_test.go) · [Guia](../wiki/guias-api/api-user.md)

## F-033 — Timeout e cancelamento do producer webhook

[Webhook HTTP](patches/F-033.md) · [webhook_producer.go](../../pkg/events/webhook/webhook_producer.go) · [webhook_producer_test.go](../../pkg/events/webhook/webhook_producer_test.go) · [Guia](WEBHOOK-DELIVERY.md)

## F-034 — Envio recusa sessão não pareada e mapeia número inexistente

[/send/text e demais envios, 400 e 409](patches/F-034.md) · [send_errors.go](../../pkg/sendMessage/service/send_errors.go) · [send_session_test.go](../../pkg/sendMessage/service/send_session_test.go) · [Guia](../wiki/guias-api/api-messages.md#erros-http-de-envio)

## F-035 — Enquetes e inicialização com SQLite

[/send/poll e /polls em SQLite](patches/F-035.md) · [poll_service.go](../../pkg/poll/service/poll_service.go) · [poll_sqlite_test.go](../../pkg/whatsmeow/service/poll_sqlite_test.go) · [Guia](../wiki/conceitos-core/database.md#sessões-e-enquetes-em-sqlite)

## F-036 — Política do bucket e URLs assinadas do MinIO

[MinIO, S3 e mídia](patches/F-036.md) · [media_storage.go](../../pkg/storage/minio/media_storage.go) · [media_storage_test.go](../../pkg/storage/minio/media_storage_test.go) · [Guia](../wiki/recursos-avancados/media-storage.md)

## F-037 — Diagnóstico de eventos sem webhook e recado nulo

[WEBHOOK SKIPPED, AppState, MarkChatAsRead e UserAbout](patches/F-037.md) · [event_diagnostics.go](../../pkg/whatsmeow/service/event_diagnostics.go) · [event_diagnostics_test.go](../../pkg/whatsmeow/service/event_diagnostics_test.go) · [Guia](LOGS.md#eventos-sem-webhook)

## F-038 — Tamanho original e animação das figurinhas WebP

[Figurinhas e diagnóstico de mídia](patches/F-038.md) · [sticker_media.go](../../pkg/whatsmeow/service/sticker_media.go) · [sticker_media_test.go](../../pkg/whatsmeow/service/sticker_media_test.go)

## F-039 — Notificação pq_count vazia no WhatsMeow

[Contagem e diagnóstico](patches/F-039.md) · [Dependência](../../go.mod) · [Teste no fork](https://github.com/cesar-carlos/whatsmeow/blob/dfc59492cea696375c30bec40f20b286b8bca4f0/notification_count_test.go) · [Guia](LOGS.md#notificação-pq_count)

## F-040 — Mudança de identidade do remetente no WhatsMeow

[Resultado da nova tentativa](patches/F-040.md) · [Dependência](../../go.mod) · [Teste no fork](https://github.com/cesar-carlos/whatsmeow/blob/71c396cb426b87900637fa21d6026d9dfe61dc42/identity_retry_test.go) · [Guia](LOGS.md#identidade-do-remetente)

## F-041 — Chave ausente em mensagens de grupo

[Recuperação e limites](patches/F-041.md) · [Grupos ignorados e ignoreGroups](patches/F-041.md#grupos-ignorados) · [Pedido ao celular](../../pkg/whatsmeow/service/group_recovery.go) · [Reenvio nativo](../../pkg/whatsmeow/service/group_native.go) · [Recorrência e recibos](../../pkg/whatsmeow/service/group_diagnostics.go) · [Testes](../../pkg/whatsmeow/service/group_recovery_test.go) · [Observação](../../pkg/whatsmeow/service/group_native_test.go) · [Cópias tardias](../../pkg/whatsmeow/service/group_late_test.go) · [Guia](LOGS.md#chave-ausente-em-grupo)

## F-042 — Limpeza automática após atualização

[Retenção de backups, imagens e logs](patches/F-042.md) · [Rotina](../../scripts/maintenance/evolution-go-cleanup) · [Testes](../../scripts/maintenance/test_cleanup.py) · [Operação](RETENTION.md)

## F-043 — Imagem Alpine e biblioteca WebP

[Dependências de mídia](patches/F-043.md) · [Dockerfile](../../Dockerfile) · [go.mod](../../go.mod) · [Teste de versões](../../scripts/release/test_release.py)

## F-044 — Fila persistente opcional para webhooks

[WEBHOOK_DURABLE_QUEUE e PostgreSQL](patches/F-044.md) · [Persistência](../../pkg/events/webhook/durable_store.go) · [Entrega](../../pkg/events/webhook/durable_worker.go) · [Regressões](../../pkg/events/webhook/durable_test.go) · [Ativação e reversão](WEBHOOK-DELIVERY.md#fila-persistente-opcional)

## F-045 — Sessões de dispositivos hospedados no reenvio e recebimento

[Pré-chave de reenvio, @hosted e @hosted.lid](patches/F-045.md) · [Dependência](../../go.mod) · [Teste no fork](https://github.com/cesar-carlos/whatsmeow/blob/f4ef70afa0d8d37f257044f8ead97c4dd3f60294/hosted_session_test.go) · [Guia](LOGS.md#reenvio-para-dispositivo-hospedado)

## F-046 — Rejeição de chamada na categoria CALL

[CallReject](patches/F-046.md) · [Despacho](../../pkg/whatsmeow/service/whatsmeow.go) · [Filas RabbitMQ](../../pkg/events/rabbitmq/rabbitmq_producer.go) · [Regressões](../../pkg/whatsmeow/service/call_events_test.go) · [Guia](../wiki/recursos-avancados/events-system.md#rejeição-de-chamada)

## F-047 — Diagnóstico de descriptografia por instância

[Sessão anterior e falha de leitura](patches/F-047.md) · [WhatsMeow](https://github.com/cesar-carlos/whatsmeow/pull/2) · [Logs por cliente](../../pkg/whatsmeow/service/session_diagnostics.go) · [libsignal](../../cmd/evolution-go/signal_diagnostics.go) · [Guia](LOGS.md#descriptografia-por-instância)

## F-048 — Eventos de canal sem conteúdo utilizável

[Newsletter e revogação](patches/F-048.md) · [WhatsMeow](https://github.com/cesar-carlos/whatsmeow/blob/4008b49ff19004c279463d2cafcd77463d8a888f/newsletter_diagnostics.go) · [Diagnóstico](../../pkg/whatsmeow/service/receive_diagnostics.go) · [Guia](LOGS.md#canais-do-whatsapp)

## F-049 — Progresso de AppState por coleção

[AppState e LTHash](patches/F-049.md) · [WhatsMeow](https://github.com/cesar-carlos/whatsmeow/blob/4008b49ff19004c279463d2cafcd77463d8a888f/appstate/progress.go) · [Testes](../../pkg/whatsmeow/service/receive_diagnostics_test.go) · [Guia](LOGS.md#progresso-de-appstate)

## Histórico por etapa

### [Cobertura da auditoria dos 31 commits](HISTORY.md#cobertura-da-auditoria-dos-31-commits)

### [Validação da segunda release e pendências de homologação](HISTORY.md#validação-da-segunda-release-e-pendências-de-homologação)

### [Complementos da revisão de contribuições](HISTORY.md#complementos-da-revisão-de-contribuições)

### [Publicação dos complementos — 0.7.2-cesar.3](HISTORY.md#publicação-dos-complementos--072-cesar3)

### [Publicação de armazenamento e ciclo de vida — 0.7.2-cesar.4](HISTORY.md#publicação-de-armazenamento-e-ciclo-de-vida--072-cesar4)

### [Revisão da base oficial 0.7.3 — 2026-11-17](HISTORY.md#revisão-da-base-oficial-073--2026-11-17)

### [Release 0.7.3-cesar.2](HISTORY.md#release-073-cesar2)

### [Release 0.7.3-cesar.3](HISTORY.md#release-073-cesar3)

### [Release 0.7.3-cesar.4](HISTORY.md#release-073-cesar4)

### [Release 0.7.3-cesar.5](HISTORY.md#release-073-cesar5)

### [Release 0.7.3-cesar.6](HISTORY.md#release-073-cesar6)

### [Release 0.7.3-cesar.7](HISTORY.md#release-073-cesar7)

### [Release 0.7.3-cesar.8](HISTORY.md#release-073-cesar8)

### [Release 0.7.3-cesar.9](HISTORY.md#release-073-cesar9)

### [Release 0.7.3-cesar.10](HISTORY.md#release-073-cesar10)

### [Release 0.7.3-cesar.11](HISTORY.md#release-073-cesar11)

### [Release 0.7.3-cesar.12](HISTORY.md#release-073-cesar12)

### [Release 0.7.3-cesar.13](HISTORY.md#release-073-cesar13)

### [Release 0.7.3-cesar.14](HISTORY.md#release-073-cesar14)

### [Release 0.7.3-cesar.15](HISTORY.md#release-073-cesar15)

### [Release 0.7.3-cesar.16](HISTORY.md#release-073-cesar16)

### [Release 0.7.3-cesar.17](HISTORY.md#release-073-cesar17)

### [Release 0.7.3-cesar.18](HISTORY.md#release-073-cesar18)

### [Release 0.7.3-cesar.19](HISTORY.md#release-073-cesar19)

### [Release 0.7.3-cesar.20](HISTORY.md#release-073-cesar20)

### [Release 0.7.3-cesar.21](HISTORY.md#release-073-cesar21)

### [Release 0.7.3-cesar.22](HISTORY.md#release-073-cesar22)

### [Release 0.7.3-cesar.23](HISTORY.md#release-073-cesar23)

### [Release 0.7.3-cesar.24](HISTORY.md#release-073-cesar24)

### [Release 0.7.3-cesar.25](HISTORY.md#release-073-cesar25)

### [Release 0.7.3-cesar.26](HISTORY.md#release-073-cesar26)

### [Release 0.7.3-cesar.27](HISTORY.md#release-073-cesar27)
