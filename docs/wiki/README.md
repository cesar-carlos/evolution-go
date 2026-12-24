# Guias do Evolution Go

Para começar, siga [instalação](fundamentos/installation.md) → [primeiro envio](fundamentos/quickstart.md)
→ [eventos](recursos-avancados/events-system.md). Para localizar uma rota,
abra a [referência da API](referencia/api-reference.md).

## Instalação e operação

| Quero… | Guia |
|---|---|
| Entender o projeto | [Introdução](fundamentos/introduction.md) e [arquitetura](conceitos-core/architecture.md) |
| Configurar o servidor | [Configuração](fundamentos/configuration.md) e [variáveis de ambiente](referencia/environment-variables.md) |
| Operar os bancos e volumes | [PostgreSQL e sessões](conceitos-core/database.md) e [Docker Compose](deploy-producao/docker-deployment.md) |
| Proteger uma instalação | [Segurança](deploy-producao/security.md) |
| Investigar uma falha | [Erros HTTP](referencia/error-codes.md), [diagnóstico](desenvolvimento/debugging.md) e [perguntas frequentes](referencia/faq.md) |

## Integração com o WhatsApp

| Objetivo | Guia |
|---|---|
| Fazer chamadas HTTP | [Visão geral da API](guias-api/api-overview.md) e [autenticação](conceitos-core/authentication.md) |
| Administrar contas | [Ciclo de vida](conceitos-core/instances.md), [API de instâncias](guias-api/api-instances.md) e [multi-device](recursos-avancados/multi-device.md) |
| Parear um aparelho | [QR ou código](recursos-avancados/qrcode-connection.md) e [passkey](guias-api/passkey-pairing.md) |
| Enviar e consultar mensagens | [Texto e mídia](guias-api/api-messages.md), [enquetes e votos](guias-api/api-messages.md#enviar-enquete) e [Status do WhatsApp](guias-api/api-messages.md#publicar-status) |
| Enviar botões, listas e carrossel | [Interativos](guias-api/api-interactive.md) e [compatibilidade testada](../fork/INTERACTIVE-COMPATIBILITY.md) |
| Gerenciar conversas | [Chats](guias-api/api-chats.md), [etiquetas](guias-api/api-labels.md) e [chamadas](guias-api/api-call.md) |
| Consultar contatos e perfis | [Usuários](guias-api/api-user.md) |
| Administrar grupos e canais | [Grupos](guias-api/api-groups.md), [comunidades](guias-api/api-community.md) e [newsletters](guias-api/api-newsletter.md) |
| Receber eventos e guardar arquivos | [Webhook, WebSocket, RabbitMQ e NATS](recursos-avancados/events-system.md) e [MinIO/S3](recursos-avancados/media-storage.md) |

## Desenvolvimento e manutenção

- [Instruções para agentes](../../AGENTS.md) · [Implementações, código e testes](../fork/PATCHES.md) · [Política do fork](../fork/MAINTENANCE.md)
- [Preparar o ambiente](desenvolvimento/development-guide.md) · [Comandos](../../COMMANDS.md) · [Como contribuir](desenvolvimento/contributing.md)
- [Índice do fork](../README.md) · [Versão do código](../../VERSION) · [Revisão e limites](../fork/DOCUMENTATION-REVIEW.md)

Documentação original de EvoAI Services, revisada neste fork.
