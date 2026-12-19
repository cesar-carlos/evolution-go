# Arquitetura

O [programa principal](../../../cmd/evolution-go/main.go) carrega a configuração,
abre os bancos, executa migrações e inicializa a licença. Em seguida, cria os
serviços de sessão e os canais de eventos e registra as rotas no Gin.

## Caminho de uma requisição

```text
Cliente HTTP → Gin → middleware → handler → serviço
                                             ├─ repositório → PostgreSQL
                                             └─ cliente whatsmeow → WhatsApp
```

O domínio define quais dependências são necessárias. Para acompanhar uma chamada
a `POST /send/text`, siga estes pontos do código.

| Etapa | Responsabilidade |
|---|---|
| [Rotas](../../../pkg/routes/routes.go) | Associa o método e o caminho ao grupo `/send` e aos middlewares |
| [Middleware](../../../pkg/middleware/) | Resolve a instância pelo header `apikey` e valida o destino |
| [Handler de envio](../../../pkg/sendMessage/handler/send_handler.go) | Lê o JSON, exige `number` e `text` e converte o resultado em resposta HTTP |
| [Serviço de envio](../../../pkg/sendMessage/service/send_service.go) | Confere o vínculo da sessão, obtém o cliente e prepara o envio |
| [Serviço WhatsApp](../../../pkg/whatsmeow/service/) | Gerencia os clientes e o ciclo de cada sessão |

Em caso de sucesso, a resposta contém `data.Info.ID`. Acompanhe os recibos
por eventos. Para erros de validação e sessão, consulte o
[contrato de envio](../guias-api/api-messages.md#erros-http-de-envio).

## Caminho de um evento

```text
WhatsApp → whatsmeow → tratamento do evento → filtros e destinos
                              │                       ├─ Webhook
                              │                       ├─ WebSocket
                              └─ mídia opcional       ├─ RabbitMQ
                                 em MinIO/S3          └─ NATS
```

O consumidor recebe um evento individual, como `Message`, de acordo com as
assinaturas e opções de cada canal. O [guia de eventos](../recursos-avancados/events-system.md)
explica os formatos, os limites e como confirmar a entrega.

## Onde encontrar cada componente

| Diretório | Conteúdo |
|---|---|
| [pkg/config](../../../pkg/config/) e [pkg/core](../../../pkg/core/) | Variáveis de ambiente, licença e estado de execução |
| [pkg/instance](../../../pkg/instance/) | Cadastro, configurações, conexão e consulta das instâncias |
| [pkg/message](../../../pkg/message/) e [pkg/poll](../../../pkg/poll/) | Operações sobre mensagens e apuração de enquetes |
| [pkg/events](../../../pkg/events/) e [pkg/storage](../../../pkg/storage/) | Produtores de eventos e armazenamento de mídia |
| [pkg/passkey](../../../pkg/passkey/) e [passkey-helper](../../../passkey-helper/) | Cerimônia de pareamento e extensão do navegador |
| [manager](../../../manager/) e [web/sender](../../../web/sender/) | Interfaces de administração e conversa |
| [docs](../../README.md) | Guias do fork e [Swagger gerado](../../swagger.yaml) |

Antes de alterar a persistência ou o ciclo de conexão, consulte
[bancos e sessões](database.md), [ciclo da instância](instances.md) e
[manutenção do fork](../../fork/MAINTENANCE.md).
