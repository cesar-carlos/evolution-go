# Pareamento por QR ou código

Para criar a conta na API e obter o token, siga o [primeiro envio](../fundamentos/quickstart.md).
As operações desta página usam o token da instância no header `apikey`.

## QR Code

1. Envie `POST /instance/connect` com `{}`. Aguarde a geração do QR.
2. Consulte `GET /instance/qr`. Mostre `data.qrcode` em um visualizador local
   que aceite `data:image/png;base64,…` ou use o Manager. `data.code` é o
   conteúdo do QR. Proteja os dois valores.
3. No WhatsApp do celular, selecione **Aparelhos conectados → Conectar um aparelho**
   e escaneie a imagem. Se aparecer `passkeyStage`, siga o
   [guia de passkey](../guias-api/passkey-pairing.md).
4. Consulte `GET /instance/status` e confirme `data.Connected` e `data.LoggedIn`.

## Código de pareamento

Como alternativa ao QR, solicite o código para o telefone que será vinculado.

```bash
curl -sS "$BASE_URL/instance/pair" \
  -H "apikey: $INSTANCE_TOKEN" -H 'Content-Type: application/json' \
  -d '{"phone":"5511999999999"}'
```

Substitua o telefone pelo seu. Informe `data.PairingCode` na opção de vincular
com número de telefone no celular e verifique o status da sessão.

## Diagnóstico

| Sintoma | Próximo passo |
|---|---|
| `session already logged in` | Consulte o status. Uma sessão autenticada dispensa novo QR |
| `pairing expired; connect the instance to try again` | Reinicie com `POST /instance/connect` ou `POST /instance/reconnect`. Consultar o QR repetidamente não reinicia um pareamento expirado |
| O QR mudou | Use a imagem mais recente. `QRCODE_MAX_COUNT` limita a sequência de códigos e vale 5 quando ausente |
| Envio retorna 409 sem sessão | Conclua o pareamento antes de enviar novamente |

Para interrupções após o login, consulte o [ciclo de vida](../conceitos-core/instances.md).
