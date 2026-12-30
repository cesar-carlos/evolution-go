> **Distribuição independente mantida por cesar-carlos.** Este fork preserva correções
> locais enquanto acompanha as releases oficiais de Evolution Go. Não implica
> endosso da Evolution Foundation. As informações e atribuições do projeto original
> são preservadas abaixo.
>
> [Índice da documentação](docs/README.md) ·
> [Manutenção e decisões](docs/fork/MAINTENANCE.md) ·
> [Implementações por assunto, código e teste](docs/fork/PATCHES.md) ·
> [Releases do fork](https://github.com/cesar-carlos/evolution-go/releases) ·
> [Imagem GHCR](https://github.com/cesar-carlos/evolution-go/pkgs/container/evolution-go)

## Comece pelo fork

[Instalação com Docker Compose](docs/wiki/fundamentos/installation.md) ·
[Primeiro envio](docs/wiki/fundamentos/quickstart.md) ·
[Referência da API](docs/wiki/referencia/api-reference.md) ·
[Comandos](COMMANDS.md)

| Referência | O que identifica |
|---|---|
| [Código 0.7.3-cesar.24](VERSION) | Identifica o [resultado da descriptografia por instância](docs/fork/LOGS.md#descriptografia-por-instância) e acompanha o [reenvio nativo em grupos](docs/fork/LOGS.md#chave-ausente-em-grupo). Consulte o [histórico](docs/fork/HISTORY.md#release-073-cesar24) e o [índice de implementações](docs/fork/PATCHES.md) |
| [Base oficial 0.7.3](.github/upstream-base.json) | Consulte as [mudanças de contrato e migração](docs/fork/UPGRADE-0.7.3.md) |
| [Registro de 0.7.3-cesar.23](docs/fork/releases/v0.7.3-cesar.23.json) | Imagem verificada para Linux AMD64 e ARM64. Inclui o digest, os testes de publicação e a referência para reversão |
| [Registro de 0.7.3-cesar.9](docs/fork/releases/v0.7.3-cesar.9.json) | Publicação e implantação verificadas em 2026-12-19. Inclui digest, restauração do backup e comparação das sessões |

O [Compose](docker-compose.yml) seleciona a imagem por `EVOLUTION_IMAGE`. Para
usar o código local ou reproduzir uma release por digest, veja
[como escolher a imagem](docs/wiki/deploy-producao/docker-deployment.md#escolher-a-imagem).
Os [registros históricos](docs/fork/releases/) incluem os digests de versões
anteriores. Confira a compatibilidade dos bancos antes de uma reversão.

### Recursos e limites

- [Sender](docs/fork/SENDER.md) em `/sender` com token de instância.
- [Compatibilidade de interativos](docs/fork/INTERACTIVE-COMPATIBILITY.md) e
  [carrossel e cliques](docs/fork/CAROUSEL-NATS.md). A homologação móvel de
  2026-11-18 cobre uma lista e um carrossel na 0.7.3-cesar.3.
- [Consultas de usuário e avatar](docs/wiki/guias-api/api-user.md), com cache e pausa por instância.
- [Entrega por webhook](docs/fork/WEBHOOK-DELIVERY.md) e
  [recuperação do NATS](docs/fork/NATS-DELIVERY.md).
- [Contribuições ao projeto original](docs/fork/UPSTREAM-CONTRIBUTIONS.md).

---

<p align="center">
  <a href="https://evolutionfoundation.com.br">
    <img src="./public/hover-evolution.png" alt="Evolution Foundation" />
  </a>
</p>

<h1 align="center">Evolution Go</h1>

<p align="center">
  High-performance WhatsApp API built in Go — part of the Evolution Foundation ecosystem.
</p>

<p align="center">
  <a href="https://github.com/evolution-foundation/evolution-go/releases/latest"><img src="https://img.shields.io/github/v/release/evolution-foundation/evolution-go?include_prereleases&label=version&color=00ffa7" alt="Latest version" /></a>
  <a href="https://opensource.org/licenses/Apache-2.0"><img src="https://img.shields.io/badge/License-Apache%202.0-blue.svg" alt="License: Apache 2.0" /></a>
  <a href="https://docs.evolutionfoundation.com.br"><img src="https://img.shields.io/badge/Docs-evolutionfoundation.com.br-00ffa7" alt="Documentation" /></a>
  <a href="https://evolutionfoundation.com.br/community"><img src="https://img.shields.io/badge/Community-Join%20us-white" alt="Community" /></a>
  <a href="https://hub.docker.com/r/evoapicloud/evolution-go"><img src="https://img.shields.io/badge/Docker-evoapicloud-blue" alt="Docker image" /></a>
</p>

<p align="center">
  <a href="https://evolutionfoundation.com.br">Website</a> &middot;
  <a href="https://docs.evolutionfoundation.com.br">Documentation</a> &middot;
  <a href="https://evolutionfoundation.com.br/community">Community</a> &middot;
  <a href="mailto:suporte@evofoundation.com.br">Support</a>
</p>


---

## About

**Evolution Go** is a high-performance WhatsApp API built in Go. Part of the Evolution Foundation ecosystem, it provides a robust, lightweight solution for WhatsApp integration using the [whatsmeow](https://github.com/tulir/whatsmeow) library.

## Part of the Evolution Foundation ecosystem

Evolution Go is one of the messaging engines maintained by Evolution Foundation. It is used as a WhatsApp provider by the [Evo CRM Community](https://github.com/evolution-foundation/evo-crm-community) and other projects in the ecosystem.

---

## Features

- **High performance** — built with Go for minimal resource usage
- **RESTful API** — clean, well-documented REST endpoints with Swagger
- **Real-time events** — WebSocket, Webhook, AMQP/RabbitMQ and NATS support
- **Media support** — images, videos, audio, documents with MinIO/S3 storage
- **Message storage** — optional PostgreSQL persistence
- **QR code pairing** — built-in QR code generation for device linking
- **License management** — built-in licensing with registration, activation, and heartbeat
- **Docker ready** — production-ready Docker configuration

---

## Quick Start

### Docker Compose

Follow the [installation guide](docs/wiki/fundamentos/installation.md) to clone
this fork and create a minimal `.env`. Set a unique `GLOBAL_API_KEY` and
`POSTGRES_PASSWORD`. Review [image selection](docs/wiki/deploy-producao/docker-deployment.md#escolher-a-imagem)
before starting.

```sh
docker compose config --quiet
docker compose up -d
docker compose ps
```

The examples use `SERVER_PORT=8080`. Compose falls back to 8081 when the
variable is empty or unset. Wait for the API to start before checking
[service health](http://localhost:8080/server/ok).

### Local development

Follow the [development guide](docs/wiki/desenvolvimento/development-guide.md)
for Go, native dependencies and PostgreSQL. See [COMMANDS.md](COMMANDS.md)
for build, test and Swagger commands.

## Configuration

The [root example](.env.example) lists optional integrations and sample credentials.
Replace sample secrets and review all outbound destinations before use.
The root Compose file sets both database URLs and starts PostgreSQL alongside
the API. For direct execution, configure the database URLs explicitly.
See the [environment reference](docs/wiki/referencia/environment-variables.md).

---

## License Activation

Evolution Go requires a license to operate. On first run:

1. Start the server. Protected business endpoints return `503` until activated
2. Open the **Manager** at `http://localhost:8080/manager/login`
3. Enter your API URL and `GLOBAL_API_KEY`
4. Complete the license registration flow
5. Check `GET /license/status` for `active`, then [pair an instance](docs/wiki/fundamentos/quickstart.md)

The license status persists in the database (`runtime_configs` table). Heartbeats are sent periodically to maintain activation.

---

## API Documentation

Swagger UI available at:

```
http://localhost:8080/swagger/index.html
```

### Key Endpoints

Use `GLOBAL_API_KEY` for instance creation/deletion and the instance token for
QR, status and sending. See the [route reference](docs/wiki/referencia/api-reference.md).

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/instance/create` | Create WhatsApp instance |
| `POST` | `/instance/connect` | Start connection using the instance token |
| `GET` | `/instance/qr` | Get QR code using the instance token |
| `POST` | `/send/text` | Send text message |
| `POST` | `/send/media` | Send media message |
| `GET` | `/instance/status` | Get instance status |
| `DELETE` | `/instance/delete/:instanceId` | Delete instance |

---

## Project Structure

```
evolution-go/
├── cmd/evolution-go/     # Application entry point
├── pkg/
│   ├── core/            # License management & middleware
│   ├── instance/        # Instance management
│   ├── message/         # Message handling
│   ├── sendMessage/     # Message sending
│   ├── routes/          # HTTP routes
│   ├── middleware/      # Auth & validation middleware
│   ├── config/          # Configuration
│   ├── events/          # Event producers (AMQP, NATS, Webhook, WS)
│   └── storage/         # Media storage (MinIO)
├── docs/                # Integration guides, fork records and generated Swagger
├── Dockerfile
├── Makefile
└── VERSION
```

---

## Tech Stack

| Component | Technology |
|---|---|
| Language | Go version declared in [go.mod](go.mod) (currently 1.26.0) |
| HTTP framework | Gin |
| WhatsApp | [whatsmeow](https://github.com/tulir/whatsmeow) |
| Database | PostgreSQL |
| ORM | GORM |
| Message queue | RabbitMQ, NATS |
| Object storage | MinIO/S3 |
| Documentation | Swagger/OpenAPI |
| Container | Docker |

---

## Documentation

| Resource | Link |
|---|---|
| Website | [evolutionfoundation.com.br](https://evolutionfoundation.com.br) |
| Documentation | [docs.evolutionfoundation.com.br](https://docs.evolutionfoundation.com.br) |
| Community | [evolutionfoundation.com.br/community](https://evolutionfoundation.com.br/community) |
| Docker Hub | [evoapicloud/evolution-go](https://hub.docker.com/r/evoapicloud/evolution-go) |
| Changelog | [CHANGELOG.md](./CHANGELOG.md) |
| Contributing | [Contribution guide](./docs/wiki/desenvolvimento/contributing.md) |
| Security | [Security hardening guide](./docs/wiki/deploy-producao/security.md) |

---

## Hosting

Deploy Evolution Go with optimized infrastructure through our HostGator partnership:

[**Evolution Go VPS — HostGator**](https://evolution-api.com/vps-evolution-go)

---

## Telemetry

Evolution Go collects anonymous telemetry data (routes used, API version) to help improve the service. **No sensitive or personal data is collected.**

---

## Contributing

Contributions are welcome! Please read [Contribution guide](./docs/wiki/desenvolvimento/contributing.md) for guidelines on how to submit issues, propose features, and open pull requests.

Join our [community](https://evolutionfoundation.com.br/community) to discuss ideas and collaborate.

---

## Security

For security issues, **do not open a public issue**. Email **suporte@evofoundation.com.br** or use GitHub's private vulnerability reporting. For deployment precautions, see the [security hardening guide](./docs/wiki/deploy-producao/security.md).

---

## Acknowledgments

- [whatsmeow](https://github.com/tulir/whatsmeow) by [Tulir Asokan](https://github.com/tulir) — WhatsApp protocol library
- [Evolution API](https://github.com/evolution-foundation/evolution-api) — Node.js sister project

---

## License

Evolution Go is licensed under the Apache License 2.0, with additional brand-protection conditions (LOGO/copyright preservation and Usage Notification requirement). See [LICENSE](./LICENSE) for full details.

For licensing inquiries, contact **suporte@evofoundation.com.br**.

## Trademarks

"Evolution Foundation", "Evolution" and "Evolution Go" are trademarks of Evolution Foundation. See [TRADEMARKS.md](./TRADEMARKS.md) for the brand assets policy.

Third-party attributions are documented in [NOTICE](./NOTICE).

---

<p align="center">
  Made by <a href="https://evolutionfoundation.com.br">Evolution Foundation</a> · © 2026
</p>
