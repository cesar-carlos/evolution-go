# Referência da API

Referência conferida em 2026-12-19 com [routes.go](../../../pkg/routes/routes.go), na versão indicada em [VERSION](../../../VERSION). A existência de uma rota não comprova homologação no WhatsApp.

Os grupos abaixo cobrem as rotas de negócio desse arquivo. Interfaces, WebSocket, passkey e saúde são descritos separadamente ao final.

## Autenticação

As rotas de negócio abaixo requerem o header `apikey`. A chave global autentica somente as operações administrativas; as demais usam o token da instância. Saúde e interfaces possuem regras próprias.

```
apikey: CREDENCIAL_DA_ROTA
```

## Base URL

```
http://localhost:8080
```

---

## Endpoints por Categoria

### Instâncias (17 endpoints)

**Gerenciamento (requer GLOBAL_API_KEY):**
- `POST /instance/create` - Criar nova instância
- `GET /instance/all` - Listar todas as instâncias
- `GET /instance/info/:instanceId` - Detalhes da instância
- `DELETE /instance/delete/:instanceId` - Remover instância
- `POST /instance/proxy/:instanceId` - Configurar proxy
- `DELETE /instance/proxy/:instanceId` - Remover proxy
- `POST /instance/forcereconnect/:instanceId` - Forçar reconexão
- `GET /instance/logs/:instanceId` - Consultar logs

**Operações (requer token da instância):**
- `POST /instance/connect` - Iniciar conexão
- `GET /instance/status` - Status de conexão
- `GET /instance/qr` - Obter QR Code
- `POST /instance/pair` - Parear com código
- `POST /instance/disconnect` - Desconectar
- `POST /instance/reconnect` - Reconectar
- `DELETE /instance/logout` - Fazer logout
- `GET /instance/:instanceId/advanced-settings` - Consultar configurações
- `PUT /instance/:instanceId/advanced-settings` - [Atualizar configurações da própria instância](../guias-api/api-instances.md#configurações-avançadas)

**Guia** — [API de Instâncias](../guias-api/api-instances.md)

---

### Mensagens (20 endpoints)

**Envio:**
- `POST /send/text` - Mensagem de texto
- `POST /send/media` - Mídia (imagem/vídeo/áudio/documento)
- `POST /send/link` - Link com preview
- `POST /send/location` - Localização
- `POST /send/contact` - Contato
- `POST /send/poll` - Enquete
- `POST /send/sticker` - Sticker
- `POST /send/button` - Botões interativos
- `POST /send/list` - Lista de opções
- `POST /send/carousel` - Carrossel
- `POST /send/status/text` - [Status de texto](../guias-api/api-messages.md#publicar-status)
- `POST /send/status/media` - Status de mídia

**Operações:**
- `POST /message/react` - Reagir à mensagem
- `POST /message/markread` - Marcar como lida
- `POST /message/markplayed` - Marcar áudio como reproduzido
- `POST /message/edit` - Editar mensagem
- `POST /message/delete` - Deletar mensagem
- `POST /message/presence` - Status de presença (digitando/gravando)
- `POST /message/downloadmedia` - Download de mídia
- `POST /message/status` - Consultar o registro persistido da mensagem

**Guia** — [API de Mensagens](../guias-api/api-messages.md) (inclui [erros HTTP de envio](../guias-api/api-messages.md#erros-http-de-envio)) e [interativos](../guias-api/api-interactive.md)

---

### Usuários (12 endpoints)

- `POST /user/info` - Informações do usuário
- `POST /user/check` - Verificar número no WhatsApp
- `POST /user/avatar` - Obter avatar
- `GET /user/contacts` - Listar contatos
- `GET /user/privacy` - Configurações de privacidade
- `POST /user/privacy` - Atualizar privacidade
- `POST /user/block` - Bloquear contato
- `POST /user/unblock` - Desbloquear contato
- `GET /user/blocklist` - Lista de bloqueados
- `POST /user/profilePicture` - Atualizar foto de perfil
- `POST /user/profileName` - Atualizar nome
- `POST /user/profileStatus` - Atualizar status/recado

**Guia** — [API de Usuários](../guias-api/api-user.md)

---

### Grupos (12 endpoints)

- `GET /group/list` - Listar grupos
- `POST /group/create` - Criar grupo
- `POST /group/info` - Informações do grupo
- `POST /group/participant` - Gerenciar participantes
- `POST /group/photo` - Atualizar foto
- `POST /group/name` - Atualizar nome
- `POST /group/description` - Atualizar descrição
- `POST /group/invitelink` - Gerar link de convite
- `POST /group/join` - Entrar via link
- `POST /group/leave` - Sair do grupo
- `GET /group/myall` - Grupos do usuário
- `POST /group/settings` - [Atualizar configurações do grupo](../guias-api/api-groups.md#permissões-do-grupo)

**Guia** — [API de Grupos](../guias-api/api-groups.md)

---

### Chats (7 endpoints)

- `POST /chat/pin` - Fixar conversa
- `POST /chat/unpin` - Desfixar conversa
- `POST /chat/archive` - Arquivar
- `POST /chat/unarchive` - Desarquivar
- `POST /chat/mute` - Silenciar
- `POST /chat/unmute` - Reativar notificações
- `POST /chat/history-sync` - Sincronizar histórico

**Guia** — [API de Chats](../guias-api/api-chats.md)

---

### Labels (6 endpoints)

- `POST /label/chat` - Adicionar label ao chat
- `POST /label/message` - Adicionar label à mensagem
- `POST /label/edit` - Editar label
- `GET /label/list` - Listar labels
- `POST /unlabel/chat` - Remover label do chat
- `POST /unlabel/message` - Remover label da mensagem

**Guia** — [API de Labels](../guias-api/api-labels.md)

---

### Comunidades (3 endpoints)

- `POST /community/create` - Criar comunidade
- `POST /community/add` - Adicionar grupo
- `POST /community/remove` - Remover grupo

**Guia** — [API de Comunidades](../guias-api/api-community.md)

---

### Newsletters (6 endpoints)

- `POST /newsletter/create` - Criar newsletter/canal
- `GET /newsletter/list` - Listar newsletters
- `POST /newsletter/info` - Informações da newsletter
- `POST /newsletter/link` - Gerar link de convite
- `POST /newsletter/subscribe` - Inscrever-se
- `POST /newsletter/messages` - Listar mensagens

**Guia** — [API de Newsletters](../guias-api/api-newsletter.md)

---

### Chamadas (1 endpoint)

- `POST /call/reject` - Rejeitar chamada recebida

**Guia** — [API de Chamadas](../guias-api/api-call.md)

---

### Resultados de enquetes (1 endpoint)

- `GET /polls/:pollMessageId/results` - Consultar resultados com token da instância

Consulte o [envio e a apuração de enquetes](../guias-api/api-messages.md#enviar-enquete).

## Recursos Adicionais

- `GET /license/status`, `GET /license/register` e `GET /license/activate` fazem parte do [fluxo de licença](../fundamentos/installation.md#4-ative-a-licença).
- `GET /server/ok`: saúde sem `apikey`; não comprova conexão de todas as sessões.
- `/manager` e `/sender`: interfaces; [Sender e autenticação](../../fork/SENDER.md).
- `GET /sender/session` e `GET /sender/resolve-lids`: token da instância.
- `GET /sender/ws`: autenticação específica documentada no Sender.
- `GET /ws`: usa `GLOBAL_API_KEY` no parâmetro `token`, com `instanceId` opcional. Sem UUID, o modo é broadcast.
- `GET /passkey-ceremony/:token`, `POST /passkey-ceremony/:token/response` e `POST /passkey-ceremony/:token/confirm` usam o [token temporário da cerimônia](../guias-api/passkey-pairing.md).

A porta dos exemplos é a de `.env.example` (8080). O Compose raiz usa 8081 quando `SERVER_PORT` não está definido. Ajuste à configuração efetiva.

### Documentação Interativa

- **Swagger UI**: http://localhost:8080/swagger/index.html (quando servidor estiver rodando)
- Teste endpoints diretamente no navegador
- Visualize payloads de request/response
- Confira as respostas nos handlers quando o esquema for genérico

### Guias de API

- [Visão Geral da API](../guias-api/api-overview.md)
- [Autenticação](../conceitos-core/authentication.md)
- [Sistema de Eventos](../recursos-avancados/events-system.md)

---

As contagens por categoria excluem interfaces, assets, WebSocket, saúde e passkey. Consulte o [índice da documentação](../../README.md) e as [lacunas da revisão](../../fork/DOCUMENTATION-REVIEW.md).
