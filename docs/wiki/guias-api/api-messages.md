# API de Mensagens

Os exemplos usam o token da instância em `apikey`. As respostas mostram os campos relevantes de cada operação.

## 📋 Índice

### Envios
- [Enviar Texto](#enviar-texto)
- [Enviar Link com Preview](#enviar-link-com-preview)
- [Enviar Mídia](#enviar-mídia)
- [Enviar Enquete (Poll)](#enviar-enquete)
- [Publicar Status](#publicar-status)
- [Enviar Sticker](#enviar-sticker)
- [Enviar Localização](#enviar-localização)
- [Enviar Contato](#enviar-contato)
- [Enviar Botões](api-interactive.md#enviar-botões)
- [Enviar Lista](api-interactive.md#enviar-lista)
- [Enviar Carrossel](api-interactive.md#enviar-carrossel)
- [Erros HTTP de envio](#erros-http-de-envio)

### Operações sobre mensagens
- [Reagir a Mensagem](#reagir-a-mensagem)
- [Marcar como Lida](#marcar-como-lida)
- [Marcar áudio como reproduzido](#marcar-áudio-como-reproduzido)
- [Editar Mensagem](#editar-mensagem)
- [Deletar Mensagem](#deletar-mensagem)
- [Presença no Chat](#presença-no-chat)
- [Download de Mídia](#download-de-mídia)
- [Status da Mensagem](#status-da-mensagem)

---

## Enviar Mensagens

Todos os `POST /send/*` (texto, mídia, interativos, status) usam o token da
instância no header `apikey`. Destino inválido e sessão não pareada não são
falha de servidor.

### Erros HTTP de envio

| Status | `error` | Quando |
|--------|---------|--------|
| 400 | `phone number is required`, `message body is required`, … | Campo obrigatório ausente ou payload inválido |
| 400 | `number is not registered on WhatsApp` | `CHECK_USER_EXISTS=true` (padrão) e o WhatsApp não reconhece o destino. Não retente. |
| 409 | `no active WhatsApp session` | Instância sem JID/sessão pareada. O envio **não** inicia QR nem cria device. Pareie de novo (`/instance/connect`) ou use outra instância. |
| 500 | mensagem específica da falha | Erro interno ou sessão conectada que falhou no envio (ex.: `client disconnected`) |

Grupos (`@g.us`), broadcast, newsletter e `@lid` pulam a checagem de cadastro.
Com `CHECK_USER_EXISTS=false` o envio segue sem `IsOnWhatsApp`; número
inexistente pode falhar mais tarde no WhatsApp, ainda como erro de envio.

Códigos HTTP: [error-codes.md](../referencia/error-codes.md).

### Enviar Texto

Envia uma mensagem de texto simples.

**Endpoint**: `POST /send/text`

**Headers**:
```
Content-Type: application/json
apikey: TOKEN_DA_INSTANCIA
```

**Body**:
```json
{
  "number": "5511999999999",
  "text": "Olá! Como posso ajudar?",
  "id": "msg-custom-123",
  "delay": 1000,
  "mentionedJid": ["5511888888888@s.whatsapp.net"],
  "mentionAll": false,
  "formatJid": true,
  "quoted": {
    "messageId": "BAE5...",
    "participant": "5511999999999@s.whatsapp.net"
  }
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `number` | string | ✅ Sim | Número do destinatário (formato: DDI + DDD + número) |
| `text` | string | ✅ Sim | Texto da mensagem |
| `id` | string | ❌ Não | ID customizado (se vazio, será gerado automaticamente) |
| `delay` | int32 | ❌ Não | Delay em milissegundos antes de enviar |
| `mentionedJid` | array de strings | ❌ Não | JID do usuário a mencionar |
| `mentionAll` | bool | ❌ Não | Mencionar todos os participantes (apenas grupos) |
| `formatJid` | bool | ❌ Não | Formatar número automaticamente (padrão: true) |
| `quoted` | object | ❌ Não | Mensagem a ser citada |

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "ServerID": 12345,
      "Timestamp": "2025-11-11T10:30:00Z",
      "Type": "ExtendedTextMessage"
    }
  }
}
```

**Resposta de Erro (400)** — validação ou número inexistente:
```json
{
  "error": "number is not registered on WhatsApp"
}
```

**Resposta de Erro (409)** — instância sem sessão pareada:
```json
{
  "error": "no active WhatsApp session"
}
```

Os mesmos 400/409 valem para os demais `POST /send/*`. Ver [erros HTTP de envio](#erros-http-de-envio).

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "text": "Olá! Esta é uma mensagem de teste."
  }'
```

---

### Enviar Link com Preview

Envia uma mensagem com preview de link (título, descrição, imagem).

**Endpoint**: `POST /send/link`

**Body**:
```json
{
  "number": "5511999999999",
  "text": "Confira este artigo: https://example.com/artigo",
  "title": "Título do Link",
  "url": "https://example.com/artigo",
  "description": "Descrição do conteúdo",
  "imgUrl": "https://example.com/imagem.jpg"
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `number` | string | ✅ Sim | Número do destinatário |
| `text` | string | ✅ Sim | Texto com URL |
| `title` | string | ❌ Não | Título do preview (extraído automaticamente se vazio) |
| `url` | string | ❌ Não | URL do link |
| `description` | string | ❌ Não | Descrição (extraída automaticamente se vazia) |
| `imgUrl` | string | ❌ Não | URL da imagem de preview |

**Nota**: Se `title`, `description` ou `imgUrl` não forem fornecidos, o sistema tentará extrair automaticamente os metadados Open Graph da URL.

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ExtendedTextMessage"
    }
  }
}
```

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/send/link \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "text": "Veja esta notícia: https://g1.globo.com/tecnologia"
  }'
```

---

### Enviar Mídia

Envia imagem, vídeo, áudio ou documento. Suporta envio via **URL** ou **arquivo local** (multipart/form-data).

**Endpoint**: `POST /send/media`

#### Opção 1: Enviar por URL

**Body (JSON)**:
```json
{
  "number": "5511999999999",
  "url": "https://example.com/imagem.jpg",
  "type": "image",
  "caption": "Confira esta imagem!",
  "filename": "foto.jpg"
}
```

#### Opção 2: Enviar Arquivo (multipart/form-data)

**Body (form-data)**:
```
number: 5511999999999
type: image
caption: Confira esta imagem!
filename: foto.jpg
file: [arquivo binário]
delay: 0
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `number` | string | ✅ Sim | Número do destinatário |
| `type` | string | ✅ Sim | Tipo: `image`, `video`, `audio`, `document` |
| `url` | string | ✅ Sim (URL) | URL da mídia (se não enviar arquivo) |
| `file` | binary | ✅ Sim (arquivo) | Arquivo binário (se não enviar URL) |
| `caption` | string | ❌ Não | Legenda da mídia |
| `filename` | string | ❌ Não | Nome do arquivo |

No JSON de `/send/media`, `url` também pode conter base64 puro, sem o prefixo
de URL de dados. Em multipart, repita `mentionedJid` para cada menção ou separe
os JIDs por vírgulas. A conversão de áudio depende de FFmpeg ou do serviço de
conversão configurado.

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ImageMessage"
    }
  }
}
```

**Resposta de Erro (400)**:
```json
{
  "error": "Invalid file format: 'image/gif'. Only 'image/jpeg', 'image/png' and 'image/webp' are accepted"
}
```

**Exemplo cURL (URL)**:
```bash
curl -X POST http://localhost:8080/send/media \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "url": "https://exemplo.com/produto.jpg",
    "type": "image",
    "caption": "Novo produto disponível!"
  }'
```

**Exemplo cURL (Arquivo)**:
```bash
curl -X POST http://localhost:8080/send/media \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -F "number=5511999999999" \
  -F "type=image" \
  -F "caption=Foto enviada" \
  -F "file=@/caminho/para/imagem.jpg"
```

---

### Enviar Enquete

Cria uma enquete (poll) com múltiplas opções.

**Endpoint**: `POST /send/poll`

**Body**:
```json
{
  "number": "5511999999999",
  "question": "Qual seu horário preferido?",
  "maxAnswer": 1,
  "options": [
    "Manhã (8h-12h)",
    "Tarde (13h-18h)",
    "Noite (19h-22h)"
  ]
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `number` | string | ✅ Sim | Número do destinatário |
| `question` | string | ✅ Sim | Pergunta da enquete |
| `options` | array | ✅ Sim | Opções (mínimo 2) |
| `maxAnswer` | int | ❌ Não | Número máximo de respostas permitidas |

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "PollCreationMessage"
    }
  }
}
```

**Resposta de Erro (400)**:
```json
{
  "error": "minimum 2 options are required"
}
```

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/send/poll \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "question": "Qual plano você prefere?",
    "maxAnswer": 1,
    "options": ["Básico", "Intermediário", "Premium"]
  }'
```

---

#### Consultar votos

Substitua `POLL_ID` pelo `data.Info.ID` recebido no envio da enquete.

```bash
curl -sS "$BASE_URL/polls/$POLL_ID/results" -H "apikey: $INSTANCE_TOKEN"
```

`GET /polls/:pollMessageId/results` consulta os votos registrados para aquela
instância. O [handler](../../../pkg/poll/handler/poll_handler.go) devolve o
[resultado](../../../pkg/poll/model/poll_vote.go) na raiz, com `pollMessageId`,
`pollChatJid`, `totalVotes`, `votes`, `optionCounts` e `voters`. As chaves em
`optionCounts` são hashes de opções. Sem votos registrados, a resposta é 404.
Confira também se o ID está correto.

### Publicar Status

Um Status é publicado em `status@broadcast`. As rotas abaixo dispensam
`number`. Ambas aceitam `id` opcional e retornam a mensagem em `data`.

**`POST /send/status/text`** exige `text`.

```json
{"text":"Hoje atendemos até as 18h."}
```

**`POST /send/status/media`** aceita `image` ou `video` em `type`.
Para JSON, informe `url`. Para multipart, envie `file`. A legenda é opcional.

```json
{"type":"image","url":"https://example.com/horarios.jpg","caption":"Horários de hoje"}
```

```bash
curl -sS "$BASE_URL/send/status/media" -H "apikey: $INSTANCE_TOKEN" \
  -F 'type=image' -F 'file=@horarios.jpg' -F 'caption=Horários de hoje'
```

Texto vazio, tipo inválido ou mídia ausente resultam em 400. Para consultar
a entrega de uma mensagem já enviada, veja [status da mensagem](#status-da-mensagem).

### Enviar Sticker

Envia um sticker (figurinha) via URL.

**Endpoint**: `POST /send/sticker`

**Body**:
```json
{
  "number": "5511999999999",
  "sticker": "https://example.com/sticker.webp"
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `number` | string | ✅ Sim | Número do destinatário |
| `sticker` | string | ✅ Sim | URL da imagem (convertida para WebP automaticamente) |

**Nota**: O sistema converte automaticamente a imagem para o formato WebP (formato de sticker do WhatsApp).

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "StickerMessage"
    }
  }
}
```

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/send/sticker \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "sticker": "https://exemplo.com/figurinha.png"
  }'
```

---

### Enviar Localização

Envia uma localização geográfica.

**Endpoint**: `POST /send/location`

**Body**:
```json
{
  "number": "5511999999999",
  "name": "Escritório Central",
  "address": "Av. Paulista, 1000 - São Paulo, SP",
  "latitude": -23.5505199,
  "longitude": -46.6333094
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `number` | string | ✅ Sim | Número do destinatário |
| `latitude` | float64 | ✅ Sim | Latitude da localização |
| `longitude` | float64 | ✅ Sim | Longitude da localização |
| `name` | string | ✅ Sim | Nome do local |
| `address` | string | ✅ Sim | Endereço do local |

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "LocationMessage"
    }
  }
}
```

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/send/location \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "name": "Teatro Municipal",
    "address": "Praça Ramos de Azevedo, São Paulo",
    "latitude": -23.5454614,
    "longitude": -46.6369813
  }'
```

---

### Enviar Contato

Envia um cartão de contato (VCard).

**Endpoint**: `POST /send/contact`

**Body**:
```json
{
  "number": "5511999999999",
  "vcard": {
    "fullName": "João Silva",
    "phone": "5511888888888",
    "organization": "Empresa LTDA"
  }
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `number` | string | ✅ Sim | Número do destinatário |
| `vcard.fullName` | string | ✅ Sim | Nome completo do contato |
| `vcard.phone` | string | ✅ Sim | Telefone do contato |
| `vcard.organization` | string | ❌ Não | Empresa/organização |

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ContactMessage"
    }
  }
}
```

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/send/contact \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "vcard": {
      "fullName": "Maria Santos",
      "phone": "5511777777777",
      "organization": "Vendas LTDA"
    }
  }'
```

---

### Enviar botões, listas e carrossel

Os exemplos de `POST /send/button`, `POST /send/list` e `POST /send/carousel`
ficam no [guia interativo](api-interactive.md), junto das regras de combinação
de botões, mídia e interpretação do evento `ButtonClick`.

## Gerenciar Mensagens

### Reagir a Mensagem

Adiciona ou remove uma reação (emoji) em uma mensagem.

**Endpoint**: `POST /message/react`

**Body**:
```json
{
  "number": "5511999999999",
  "reaction": "👍",
  "id": "3EB0C5A277F7F9B6C599",
  "fromMe": false,
  "participant": "5511888888888@s.whatsapp.net"
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `number` | string | ✅ Sim | Número do chat (individual ou grupo) |
| `reaction` | string | ✅ Sim | Emoji da reação (ou "remove" para remover) |
| `id` | string | ✅ Sim | ID da mensagem a reagir |
| `fromMe` | bool | ✅ Sim | Se a mensagem foi enviada por você (true/false) |
| `participant` | string | ❌ Não | JID do autor (obrigatório em grupos quando fromMe=false) |

**Nota**: Para remover uma reação, use `"reaction": "remove"`.

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ReactionMessage"
    }
  }
}
```

**Exemplo cURL**:
```bash
# Adicionar reação
curl -X POST http://localhost:8080/message/react \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "reaction": "❤️",
    "id": "3EB0C5A277F7F9B6C599",
    "fromMe": false
  }'

# Remover reação
curl -X POST http://localhost:8080/message/react \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "reaction": "remove",
    "id": "3EB0C5A277F7F9B6C599",
    "fromMe": false
  }'
```

---

### Marcar como Lida

Marca mensagem(ns) como lida(s).

**Endpoint**: `POST /message/markread`

**Body**:
```json
{
  "number": "5511999999999",
  "id": [
    "3EB0C5A277F7F9B6C599",
    "3EB0C5A277F7F9B6C600"
  ]
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `number` | string | ✅ Sim | Número do chat |
| `id` | array | ✅ Sim | Array de IDs de mensagens para marcar como lidas |

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/message/markread \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "id": ["3EB0C5A277F7F9B6C599"]
  }'
```

---

### Marcar áudio como reproduzido

`POST /message/markplayed` registra a reprodução. Assim como em
`/message/markread`, `id` é um array de IDs e deve conter ao menos um elemento.

```json
{"number":"5511999999999","id":["3EB0C5A277F7F9B6C599"]}
```

O handler retorna `message: "success"` e `data.timestamp` em caso de sucesso.
A ausência de `number` ou uma lista vazia resulta em 400.

### Editar Mensagem

Edita o conteúdo de uma mensagem enviada.

**Endpoint**: `POST /message/edit`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net",
  "messageId": "3EB0C5A277F7F9B6C599",
  "message": "Texto editado da mensagem"
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `chat` | string | ✅ Sim | JID do chat |
| `messageId` | string | ✅ Sim | ID da mensagem a editar |
| `message` | string | ✅ Sim | Novo texto da mensagem |

**Nota**: Só é possível editar mensagens de texto enviadas por você (fromMe=true).

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/message/edit \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net",
    "messageId": "3EB0C5A277F7F9B6C599",
    "message": "Mensagem corrigida"
  }'
```

---

### Deletar Mensagem

Deleta uma mensagem para todos (revoke).

**Endpoint**: `POST /message/delete`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net",
  "messageId": "3EB0C5A277F7F9B6C599"
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `chat` | string | ✅ Sim | JID do chat |
| `messageId` | string | ✅ Sim | ID da mensagem a deletar |

**Nota**: Só é possível deletar mensagens enviadas por você. O WhatsApp tem limite de tempo para deletar mensagens (geralmente até 1 hora).

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/message/delete \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net",
    "messageId": "3EB0C5A277F7F9B6C599"
  }'
```

---

### Presença no Chat

Define o status de presença no chat (digitando ou gravando áudio).

**Endpoint**: `POST /message/presence`

**Body**:
```json
{
  "number": "5511999999999",
  "state": "composing",
  "isAudio": false
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `number` | string | ✅ Sim | Número do chat |
| `state` | string | ✅ Sim | Estado: `composing` ou `paused` |
| `isAudio` | bool | ❌ Não | Se true, mostra "gravando áudio" (apenas com state=composing) |

**Estados Disponíveis**:
- `composing` - Digitando...
- `paused` - Para de digitar
- Para gravar áudio, use `composing` com `isAudio: true`.

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**Exemplo cURL**:
```bash
# Mostrar "digitando..."
curl -X POST http://localhost:8080/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "state": "composing",
    "isAudio": false
  }'

# Mostrar "gravando áudio..."
curl -X POST http://localhost:8080/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "state": "composing",
    "isAudio": true
  }'

# Parar de digitar
curl -X POST http://localhost:8080/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "number": "5511999999999",
    "state": "paused"
  }'
```

---

### Download de Mídia

Faz download de mídia de uma mensagem recebida e retorna em base64.

**Endpoint**: `POST /message/downloadmedia`

**Body**:
```json
{
  "message": {
    "imageMessage": {
      "url": "...",
      "mimetype": "image/jpeg",
      "fileSha256": "...",
      "fileLength": "..."
    }
  }
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `message` | object | ✅ Sim | Objeto de mensagem completo (do webhook) |

**Tipos de Mídia Suportados**:
- `imageMessage` - Imagens
- `videoMessage` - Vídeos
- `audioMessage` - Áudios
- `documentMessage` - Documentos
- `stickerMessage` - Stickers (convertido para PNG)

**Nota**: O objeto `message` deve ser o mesmo recebido via webhook/event. Contém todas as informações necessárias para download (URL, chaves de criptografia, etc).

**Resposta de Sucesso (200)**:
```json
{
  "message": "success",
  "data": {
    "base64": "data:image/jpeg;base64,/9j/4AAQSkZJRg...",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/message/downloadmedia \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "message": {
      "imageMessage": {
        "url": "https://mmg.whatsapp.net/...",
        "mimetype": "image/jpeg",
        "fileSha256": "...",
        "fileLength": 123456
      }
    }
  }'
```

---

### Status da Mensagem

Consulta o status de entrega/leitura de uma mensagem no banco de dados.

**Endpoint**: `POST /message/status`

**Body**:
```json
{
  "id": "3EB0C5A277F7F9B6C599"
}
```

**Parâmetros**:

| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-------------|-----------|
| `id` | string | ✅ Sim | ID da mensagem |

Habilite `DATABASE_SAVE_MESSAGES=true` para persistir mensagens. A consulta
usa o ID do WhatsApp. Com a sessão disponível, o retorno 200 pode trazer
`data.result: null` quando o [repositório](../../../pkg/message/repository/message_repository.go)
não encontrar registro.

Quando há registro, `data.result.id` é o UUID local, `message_id` é o ID
do WhatsApp e `status`, `timestamp` e `source` pertencem ao registro.
O campo externo `data.timestamp` vem de um valor de tempo não inicializado
no [serviço](../../../pkg/message/service/message_service.go). Use os eventos de
recibo para acompanhar a entrega.

**Exemplo cURL**:
```bash
curl -X POST http://localhost:8080/message/status \
  -H "Content-Type: application/json" \
  -H "apikey: TOKEN_DA_INSTANCIA" \
  -d '{
    "id": "3EB0C5A277F7F9B6C599"
  }'
```

---

## Recursos Adicionais

### Citação de Mensagens (Quoted)

Para citar/responder uma mensagem, adicione o objeto `quoted` em operações compatíveis, como `/send/text`:

```json
{
  "number": "5511999999999",
  "text": "Respondendo sua mensagem",
  "quoted": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "participant": "5511999999999@s.whatsapp.net"
  }
}
```

### Menções em Grupos

Para mencionar usuários em grupos, use `mentionedJid` ou `mentionAll`:

As menções também são aplicadas a documentos com legenda, mensagens interativas,
botões e listas, preservando o contexto de resposta e os metadados já presentes.
Quando ambos os campos são informados, `mentionedJid` substitui a lista de
`mentionAll`. Se o formato da mensagem não permitir aplicar as menções, o envio
retorna erro em vez de ignorá-las.

`mentionAll` prefere o JID de telefone fornecido pelo WhatsApp. Quando um
participante expõe apenas um JID `@lid`, esse identificador é mantido; o servidor
não inventa um número de telefone. A aplicação dos metadados não garante que
todos os clientes WhatsApp exibirão uma notificação nesse caso.

```json
{
  "number": "120363XXXXXXXXXX@g.us",
  "text": "Olá @usuario, tudo bem?",
  "mentionedJid": ["5511888888888@s.whatsapp.net"]
}
```

Ou mencionar todos:

```json
{
  "number": "120363XXXXXXXXXX@g.us",
  "text": "@todos Reunião às 15h!",
  "mentionAll": true
}
```

### Delay e Presença

Simule digitação antes de enviar:

```json
{
  "number": "5511999999999",
  "text": "Mensagem com delay",
  "delay": 3000
}
```

Isso mostrará "digitando..." por 3 segundos antes de enviar a mensagem.

### Verificação de Número

Por padrão (`CHECK_USER_EXISTS=true`) o sistema consulta o WhatsApp antes de enviar.
Número inexistente retorna **400** (`number is not registered on WhatsApp`). Com
`false`, essa consulta não ocorre; o envio pode falhar depois no protocolo.

### Formatação de Números

O parâmetro `formatJid` (padrão: true) normaliza automaticamente o número:
- Remove caracteres especiais
- Adiciona sufixo @s.whatsapp.net
- Valida formato

Para enviar para JIDs já formatados (grupos, etc), use `formatJid: false`.

---

## Falhas e novas tentativas

Consulte os [erros de envio](#erros-http-de-envio) e o [diagnóstico HTTP](../referencia/error-codes.md).
Se a resposta não chegar, correlacione o ID com os eventos antes de tentar novamente.

## Próximos Passos

- [API de Usuários](./api-user.md) - Gerenciar perfil e contatos
- [API de Grupos](./api-groups.md) - Criar e administrar grupos
- [Sistema de Eventos](../recursos-avancados/events-system.md) - Receber webhooks
- [Referência de rotas](../referencia/api-reference.md)
