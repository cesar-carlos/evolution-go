# Sistema de eventos

Escolha os eventos em `subscribe` e habilite os canais necessários em
[`POST /instance/connect`](../guias-api/api-instances.md#conectar-instância).
No JSON, os campos de habilitação são **strings**. Use `"enabled"` ou `"true"`
para ativar e `"disabled"` para desativar. Valores vazios preservam a configuração.

```json
{
  "subscribe": ["MESSAGE", "READ_RECEIPT", "BUTTON_CLICK"],
  "webhookUrl": "https://integracao.example.com/eventos",
  "rabbitmqEnable": "disabled",
  "natsEnable": "disabled",
  "websocketEnable": "enabled"
}
```

Substitua o destino de exemplo. O retorno de conexão mostra `data.eventString`.
Os filtros `ignoreGroups` e `ignoreStatus` também podem afetar o recebimento.
O [dispatcher](../../../pkg/whatsmeow/service/whatsmeow.go) processa canais da
instância e modos globais. Confira cada consumidor separadamente.

## Formato de payload

As [categorias](../../../pkg/internal/event_types/event_types.go) são usadas na
assinatura. O campo `event` identifica o evento individual e diferencia maiúsculas
de minúsculas. Exemplo parcial de mensagem de texto, sem credenciais.

```json
{
  "event": "Message",
  "instanceId": "00000000-0000-4000-8000-000000000001",
  "instanceName": "atendimento",
  "data": {
    "Info": {"ID": "3EB0C5A277F7F9B6C599", "Chat": "5511999999999@s.whatsapp.net"},
    "Message": {"conversation": "Olá!"}
  }
}
```

**Proteja o corpo inteiro.** Eventos podem incluir `instanceToken`, dados de
contato, conteúdo e URLs assinadas. Não grave o payload bruto em logs. Para
mensagens de texto simples, leia `data.Message.conversation` quando presente.
Em `ButtonClick`, veja os [campos próprios do clique](../guias-api/api-interactive.md#evento-buttonclick).

## Webhook

O receptor recebe POST JSON. No despacho por instância, defina `webhookUrl`.
Um valor vazio preserva o destino anterior. O valor `"disabled"` impede a
chamada ao produtor nesse fluxo. Quando chamado, o produtor considera tanto
`WEBHOOK_URL` global quanto a URL da instância. Configurar apenas a variável
global não habilita esse caminho de despacho.

- Responda com 2xx após aceitar o evento. Prepare o consumidor para duplicatas.
- No modo padrão, o limite é de cinco tentativas, com 10 segundos por tentativa, intervalos
  de 30 segundos e orçamento de três minutos por destino.
- Erros de transporte elegíveis, 408, 429 e 5xx admitem nova tentativa.
  Ao atingir o limite de 64 entregas simultâneas, uma chamada pode ser rejeitada.
- Para retomar entregas após reinícios, configure a [fila opcional](../../fork/WEBHOOK-DELIVERY.md#fila-persistente-opcional)
  com chave independente. QR e passkey continuam em memória.

Consulte [prazos, cancelamento e confirmação](../../fork/WEBHOOK-DELIVERY.md).

## RabbitMQ

Configure `AMQP_URL` com o endereço do broker. Para receber por instância,
use `rabbitmqEnable: "enabled"` e assine as categorias desejadas. Uma mensagem recebida
usa a fila `<instanceId>.message`. Para filas globais, escolha um filtro.

```dotenv
AMQP_GLOBAL_ENABLED=true
AMQP_SPECIFIC_EVENTS=Message,Receipt,CallOffer
```

O filtro específico tem prioridade. O dispatcher compara o nome exato do
evento e converte o nome da fila para minúsculas, por exemplo `Message`
para `message`. Para filtrar por categorias, deixe `AMQP_SPECIFIC_EVENTS`
vazia e defina `AMQP_GLOBAL_EVENTS=MESSAGE,READ_RECEIPT,CALL`.

Uma falha de publicação RabbitMQ no fluxo da instância pode interromper o
despacho antes dos demais canais. Confira o [produtor](../../../pkg/events/rabbitmq/)
e os logs do consumidor.

## NATS

Com `NATS_URL` vazia não há conexão. Com um servidor configurado, escolha
o modo da instância ou o global.

### Tópicos

Eventos são publicados em tópicos no formato:

```
{instanceId}.{event_type}
```

**Exemplos**:
- `<instanceId>.message` - Mensagens da instância "vendas"
- `<instanceId>.calloffer` - Chamadas da instância "suporte"
- `*.message` - Mensagens de todas as instâncias (wildcard)

Para instâncias, use `natsEnable: "enabled"` ou `"true"` no
`POST /instance/connect`. Omita `subscribe` para preservar as assinaturas existentes. `MESSAGE` ou
`BUTTON_CLICK` permite o clique; seu subject é `<instanceId>.buttonclick`.
O identificador é o ID da instância, em vez do nome. No modo global, configure
`NATS_GLOBAL_ENABLED=true` e `NATS_GLOBAL_EVENTS=BUTTON_CLICK` (sem espaços);
o subject é `buttonclick`, reunindo as instâncias. `NATS_ENABLED` e
`natsEnabled` não são os nomes lidos pelo código.

O producer usa Core NATS, sem persistência/replay/ACK do consumidor. Flush
confirma somente uma troca com o servidor. Veja [entrega e recuperação NATS](../../fork/NATS-DELIVERY.md).

## WebSocket

Habilite `websocketEnable` na instância. O endpoint `/ws` usa a chave
administrativa no parâmetro `token`. Informe o UUID da instância para restringir
os eventos ou omita `instanceId` para receber em modo broadcast.

```text
ws://localhost:8080/ws?token=GLOBAL_API_KEY&instanceId=UUID_DA_INSTANCIA
```

Proteja a URL e a chave nos logs do proxy. O [Sender](../../fork/SENDER.md)
usa outro canal. No cliente, decodifique o quadro e depois o campo `payload`.

```javascript
function lerEvento(quadro) {
  const { queue, payload } = JSON.parse(quadro);
  const { event, instanceId, data } = JSON.parse(payload);
  return { queue, event, instanceId, data };
}
```

### Gerenciamento de Conexões

O Evolution GO gerencia automaticamente as conexões WebSocket:

- **Conexões específicas**: Uma conexão ativa por instância; uma nova conexão substitui e fecha a anterior
- **Conexões broadcast**: Recebem eventos de todas as instâncias
- **Limpeza automática**: Desconexões e falhas de escrita removem e fecham a conexão correspondente, sem remover uma reconexão mais recente
- **Escritas serializadas**: Eventos concorrentes compartilham um único writer por conexão
- **Prazo de escrita**: Cada escrita tem prazo de 10 segundos; uma falha ou timeout fecha o socket e exige uma nova conexão
- **Registro independente do envio**: Um cliente lento não mantém o registro global bloqueado durante operações de rede

A entrega é por tentativa, sem fila persistente, repetição automática ou replay
após reconectar. Uma falha não interrompe as tentativas para os demais destinatários
do mesmo evento. `Produce` retorna erro quando algum envio falha, mesmo que outros
clientes tenham recebido o evento; repetir toda a publicação pode duplicá-lo.
No despacho da instância, uma falha de WebSocket é registrada e o webhook
configurado continua sendo tentado, sem repetir a publicação WebSocket.
O formato permanece `{ "queue": "nome-em-minusculas", "payload": "JSON como string" }`.

## Tipos de eventos

| Categoria | Exemplos de `event` |
|---|---|
| `MESSAGE`, `SEND_MESSAGE`, `READ_RECEIPT` | `Message`, `SendMessage`, `Receipt` |
| `BUTTON_CLICK` ou `MESSAGE` | `ButtonClick` |
| `CONNECTION` | `Connected`, `PairSuccess`, `Disconnected`, `LoggedOut` |
| `QRCODE` | `QRCode`, `QRTimeout`, `QRSuccess` |
| `PRESENCE`, `CHAT_PRESENCE` | `Presence`, `ChatPresence`, `Archive` |
| `GROUP` | `GroupInfo`, `JoinedGroup` |
| `CALL` | `CallOffer`, `CallOfferNotice`, `CallAccept`, `CallReject`, `CallTerminate`, `CallRelayLatency` |
| `CONTACT`, `PICTURE`, `USER_ABOUT` | `Contact`, `PushName`, `Picture`, `UserAbout` |
| `LABEL` | `LabelEdit`, `LabelAssociationChat`, `LabelAssociationMessage` |
| `NEWSLETTER` | `NewsletterJoin`, `NewsletterLeave` |
| `HISTORY_SYNC` | `HistorySync` |

`ALL` expande a assinatura para todas as categorias disponíveis.
Nas seções de edição e exclusão de mensagens, os caminhos são relativos a `data`.

### Rejeição de chamada

O evento `CallReject` informa que o WhatsApp sinalizou a rejeição de uma
chamada. Use `instanceId` e `data.CallID` para correlacioná-lo com os demais
eventos da chamada. `data.CallCreator` identifica quem iniciou a chamada.
O recebimento de `CallReject` não dispara uma nova rejeição nem envia
mensagem de resposta. A [rejeição automática](../guias-api/api-call.md#rejeitar-automaticamente)
é acionada por `CallOffer`.

- Por instância, `CALL` ou `ALL` inclui `CallReject` nos canais habilitados.
  A fila RabbitMQ e o tópico NATS usam `<instanceId>.callreject`.
- No modo global, a categoria `CALL` em `AMQP_GLOBAL_EVENTS` ou
  `NATS_GLOBAL_EVENTS` publica em `callreject`, independentemente da
  assinatura da instância. Se usar `AMQP_SPECIFIC_EVENTS`, inclua o nome
  exato `CallReject` nessa lista. Esse filtro tem prioridade no RabbitMQ.

Consumidores que já recebem chamadas devem aceitar o novo valor de `event`.
Trate `CallTerminate` separadamente, pois também pode ocorrer após a rejeição.

### Edição de mensagem recebida

Quando um contato edita uma mensagem, o evento continua sendo `Message` (subscribe `MESSAGE`). Não existe categoria separada `MESSAGE_EDIT`.

Após descriptografia, o payload inclui:

- `IsEdit: true`
- `messageType: "edit"`
- `Message.protocolMessage.typeName: "MESSAGE_EDIT"` (o campo numérico `type` continua presente)
- Texto novo em `Message.protocolMessage.editedMessage` (ex.: `conversation` ou `extendedTextMessage`)
- ID da mensagem original em `Message.protocolMessage.key.ID` (ou, antes do decrypt, em `secretEncryptedMessage.targetMessageKey.ID`)

O decrypt usa o `messageSecret` da mensagem original armazenado na **mesma sessão
que recebeu o evento**, com prazo de cinco segundos para consultar o segredo.
Ele roda **antes** de qualquer normalização LID→PN de `Info.Sender`/`Chat`.
O evento original do whatsmeow é preservado; somente a cópia publicada tem JIDs
normalizados e conteúdo descriptografado.

Se a sessão/segredo estiver indisponível, houver falha de autenticação, IV inválido,
timeout ou conteúdo descriptografado inválido, o webhook continua chegando com
`IsEdit: true`, `messageType: "edit"` e `decryptFailed: true`. O envelope
`Message.secretEncryptedMessage` e sua `targetMessageKey` são mantidos quando
presentes. O processamento não busca outra sessão nem repete a operação após
uma falha retornada pelo whatsmeow.
Em grupos, esse fallback também dispensa a consulta de metadados opcionais ao
WhatsApp, para não impedir a publicação quando a sessão estiver indisponível.

Quando o conteúdo criptografado contém apenas o novo texto, o servidor mantém
o formato `protocolMessage.editedMessage`, usando a chave real do envelope como
`protocolMessage.key`. `Info.ID` continua sendo o ID do evento de edição, não
o ID da mensagem original.

Edições legadas já identificadas por `IsEdit` também recebem `messageType: "edit"`,
mesmo quando `Message` contém o texto diretamente e não tem `protocolMessage`.
Nesses casos, não é inventada uma chave para a mensagem original.

Edições de newsletter/canal são identificadas por `NewsletterMeta.EditTS` e também
recebem `IsEdit` / `messageType: "edit"`. Nesse formato específico, o whatsmeow
fornece o texto diretamente em `Message` e `Info.ID` já é o ID da mensagem original.
Uma mensagem normal de newsletter sem `EditTS` não é marcada como edição.

### Exclusão (revoke) de mensagem

Quando um contato apaga uma mensagem “para todos”, o evento também é `Message` (subscribe `MESSAGE`).

O payload inclui:

- `IsRevoke: true`
- `messageType: "revoke"`
- `Message.protocolMessage.typeName: "REVOKE"` (para o `type: 0` explicitamente presente)
- ID da mensagem apagada em `Message.protocolMessage.key.ID`

O campo numérico `type` é preservado. Um protocolo sem tipo explícito não é
classificado como exclusão apenas porque o valor padrão do enum é zero.
Mensagens comuns e outros tipos de envelopes criptografados mantêm seu contrato.

## Diagnóstico de entrega

1. Confirme a instância e o evento na origem. Verifique o filtro de assinatura,
   o campo do canal e o endereço alcançável a partir da API.
2. Inicie o consumidor antes de produzir o evento. Confira a fila, o subject
   ou a conexão WebSocket e diferencie o modo global do modo por instância.
3. Correlacione o UUID, o tipo e o ID do evento nos registros dos dois lados.
   Para tentativas repetidas, mantenha o processamento idempotente.
4. Registre a versão e o cenário testado. O recebimento no WhatsApp e a
   confirmação pelo consumidor são etapas distintas.
