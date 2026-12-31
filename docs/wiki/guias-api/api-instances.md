# API de instâncias

Use o [primeiro envio](../fundamentos/quickstart.md) para executar a sequência
completa e a [referência de rotas](../referencia/api-reference.md#instâncias-17-endpoints)
para consultar os métodos. Envie objetos JSON com `Content-Type: application/json`.

## Criar instância

`POST /instance/create` exige a chave global em `apikey`. Escolha um nome
disponível e um token exclusivo. Substitua o marcador antes de enviar.

```json
{
  "name": "atendimento",
  "token": "SUBSTITUA_POR_UM_SEGREDO",
  "advancedSettings": {"ignoreGroups": true}
}
```

`name` e `token` são obrigatórios. `instanceId` é opcional. Se omitido, o
[modelo](../../../pkg/instance/model/instance_model.go) gera um UUID. A resposta
200 inclui `message: "success"` e a instância em `data`, inclusive `data.id`
e `data.token`. A criação não faz o pareamento.

## Conectar instância

Use o **token da instância** a partir de `POST /instance/connect`.
Envie `{}` para iniciar preservando as opções atuais ou especifique as mudanças.

```json
{
  "subscribe": ["MESSAGE", "BUTTON_CLICK"],
  "webhookUrl": "https://integracao.example.com/eventos",
  "rabbitmqEnable": "disabled",
  "websocketEnable": "enabled",
  "natsEnable": "disabled"
}
```

Substitua o endereço pelo receptor autorizado. Veja as [regras de eventos](../recursos-avancados/events-system.md).

- `subscribe` ausente ou vazio preserva as assinaturas. A primeira configuração
  usa `MESSAGE` se ainda não houver eventos.
- A lista não vazia substitui a seleção. Entradas inválidas são descartadas.
  Sem nenhuma válida, o retorno é 400. `ALL` expande as categorias disponíveis.
- Strings vazias preservam o webhook e os canais. Use `"webhookUrl":"disabled"` para desativar o despacho de webhook da instância.
- A resposta 200 traz `data.jid`, `data.webhookUrl` e `data.eventString`.
  Confirme o login em `GET /instance/status`.

## Parear e consultar a sessão

| Requisição | Como interpretar o resultado |
|---|---|
| `GET /instance/qr` | `data.qrcode` contém a imagem PNG como URL de dados e `data.code` contém o código. Contas com passkey podem devolver `data.passkeyStage` e `data.passkeyOpenUrl` |
| `POST /instance/pair` | Envie `{"phone":"5511999999999"}`, com DDI e apenas dígitos. Use `data.PairingCode` no celular |
| `GET /instance/status` | Confira `data.Connected`, `data.LoggedIn` e `data.Name` |

O [guia de QR](../recursos-avancados/qrcode-connection.md) trata expiração e
pareamento alternativo. Para pausar, use `POST /instance/disconnect`.
Para retomar, use `POST /instance/reconnect`. `DELETE /instance/logout`
encerra o vínculo. Veja o [ciclo de vida](../conceitos-core/instances.md).

## Configurações avançadas

`GET /instance/:instanceId/advanced-settings` retorna o objeto diretamente.
`PUT` no mesmo caminho faz uma atualização parcial. Nos dois casos, passe o
UUID da instância autenticada com o **token dela**. Um UUID de outra instância
resulta em 403. Um UUID inválido resulta em 400.

```bash
curl -sS -X PUT "$BASE_URL/instance/$INSTANCE_ID/advanced-settings" \
  -H "apikey: $INSTANCE_TOKEN" -H 'Content-Type: application/json' \
  -d '{"rejectCall":false,"msgRejectCall":"","ignoreGroups":null}'
```

Os campos booleanos são `alwaysOnline`, `rejectCall`, `readMessages`,
`ignoreGroups` e `ignoreStatus`. Omitir um campo ou passar `null` preserva o
valor. `false` desliga a opção. Uma string vazia limpa `msgRejectCall`.
O exemplo desativa a rejeição e apaga o texto sem alterar o filtro de grupos.
O corpo inteiro deve ser um objeto. Enviar `null` em vez de um objeto resulta em 400.
O PUT devolve `message` e o objeto persistido completo em `settings`.

Com `ignoreGroups: true`, a instância também dispensa pedidos de reenvio por
falta de chave de grupo. A alteração vale para novas decisões após a atualização
em memória, sem reconectar. Com `EVENT_IGNORE_GROUP=true`, o filtro global
continua ativo mesmo se a opção local for desligada. A recuperação de mensagens
individuais permanece ativa. Consulte o [diagnóstico](../../fork/LOGS.md#chave-ausente-em-grupo).

## Administração por UUID

Volte a usar `GLOBAL_API_KEY`. Substitua `:instanceId` pelo UUID de `data.id`.

| Operação | Detalhes |
|---|---|
| `GET /instance/all` e `GET /instance/info/:instanceId` | Lista ou consulta uma instância. Proteja os resultados, que podem incluir segredos |
| `POST /instance/proxy/:instanceId` | Envie `host`, `port` como string, `username`, `password` e, opcionalmente, `protocol`. Na criação, use o objeto `proxy` |
| `DELETE /instance/proxy/:instanceId` | Remove o proxy da instância |
| `POST /instance/forcereconnect/:instanceId` | Solicita reconexão administrativa |
| `GET /instance/logs/:instanceId` | Filtros `start_date` e `end_date` em `AAAA-MM-DD`, `level` e `limit`. O padrão é 100 registros e início sete dias atrás |
| `DELETE /instance/delete/:instanceId` | Exclui o cadastro. Confira a conta e o impacto antes de executar |

Consulte os [handlers](../../../pkg/instance/handler/instance_handler.go)
e as [regras de conexão](../../../pkg/instance/service/connect_settings.go).
