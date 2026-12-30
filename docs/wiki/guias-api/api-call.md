# API de chamadas

A API expõe `POST /call/reject` para rejeitar uma chamada recebida.
Há também uma opção de rejeição automática nas [configurações da instância](api-instances.md#configurações-avançadas).

Para receber notificações de rejeição, consulte o evento
[`CallReject`](../recursos-avancados/events-system.md#rejeição-de-chamada).

## Rejeitar uma chamada específica

Assine a categoria `CALL` e configure um [canal de eventos](../recursos-avancados/events-system.md).
Ao receber `CallOffer`, use o JID do originador e o identificador daquela
chamada. Substitua os valores ilustrativos e autentique com o token da mesma conta.

```bash
curl -sS "$BASE_URL/call/reject" \
  -H "apikey: $INSTANCE_TOKEN" -H 'Content-Type: application/json' \
  -d '{"callCreator":"5511999999999@s.whatsapp.net","callId":"ABC123XYZ"}'
```

O [handler](../../../pkg/call/handler/call_handler.go) retorna 200 com
`{"message":"success"}` quando a operação é concluída. JSON inválido pode
resultar em 400. Falhas do serviço retornam 500.

## Rejeitar automaticamente

Para rejeitar as chamadas da instância, envie o objeto abaixo em
`PUT /instance/:instanceId/advanced-settings`.

```json
{"rejectCall":true,"msgRejectCall":"Atendemos por mensagem de texto."}
```

O [serviço WhatsApp](../../../pkg/whatsmeow/service/whatsmeow.go) tenta
rejeitar a chamada e, se houver texto, enviar a resposta. Nesse fluxo, o
processamento retorna antes do despacho normal de `CallOffer`. Para decidir
caso a caso no consumidor, desative a opção com `{"rejectCall":false}`.
Para limpar o texto salvo, envie também `"msgRejectCall":""`.
