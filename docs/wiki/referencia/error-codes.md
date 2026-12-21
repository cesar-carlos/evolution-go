# Erros HTTP e diagnóstico

Comece pelo método, pela rota e pelo status HTTP. Leia `error` e, quando
presente, `code`. Os corpos variam conforme o handler. Os exemplos de envio
abaixo consideram a versão 0.7.3-cesar.11 do fork.

| HTTP | Situação | Como agir |
|---|---|---|
| 400 | Validação. Por exemplo, `name is required` ou `token is required` na criação | Confira o JSON, os campos e `Content-Type` |
| 400 | `number is not registered on WhatsApp` no envio com verificação ativa | Corrija o destino. `POST /user/check` permite consultar o cadastro |
| 401 | `not authorized` | Confira o header `apikey` e o [tipo de chave da rota](../conceitos-core/authentication.md) |
| 403 | UUID de outra instância em `advanced-settings` | Use o UUID associado ao token |
| 403 | `profile picture unavailable` em `/user/avatar` | A foto está indisponível para a conta. Não repita automaticamente |
| 404 | `profile picture not set` em `/user/avatar` | Mostre um avatar padrão |
| 404 | Nenhum voto encontrado em `/polls/:pollMessageId/results` | Confira o ID, a instância e a existência de votos |
| 409 | `no active WhatsApp session` em `/send/*` | [Refaça o pareamento](../recursos-avancados/qrcode-connection.md) antes de repetir. O envio não inicia QR |
| 429 | `rate-overlimit` nas consultas de usuário | Respeite o header `Retry-After` em segundos. Evite novas consultas em paralelo |
| 500 | Falha interna ou erro propagado pelo serviço | Confira a operação e os logs. Nome duplicado na criação também pode resultar em 500 |
| 504 | Tempo esgotado em consultas de usuário | Confira a sessão e o prazo da [consulta](../guias-api/api-user.md#informações-do-usuário) |
| 503 | `LICENSE_REQUIRED` | Confira `GET /license/status` e conclua a [ativação](../fundamentos/installation.md#4-ative-a-licença) |

## Quando repetir

Corrija a entrada ou o estado da sessão antes de repetir um envio rejeitado.
Se a conexão cair depois da requisição, confirme pelos eventos e pelo ID da
mensagem se já houve envio. Repetir às cegas pode duplicar a mensagem.

Em `/user/info`, a consulta pode responder 200 sem `PictureURL` mesmo durante
a pausa por limite de consultas. Veja [usuários e avatar](../guias-api/api-user.md).

Para outros casos, consulte [erros de envio](../guias-api/api-messages.md#erros-http-de-envio),
[diagnóstico do serviço](../desenvolvimento/debugging.md) e
[configuração de logs](../fundamentos/configuration.md#logs-e-debug).
