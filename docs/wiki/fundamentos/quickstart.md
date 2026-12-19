# Da primeira instância ao envio de texto

Comece com a [API instalada e a licença ativa](installation.md). Os exemplos usam
Bash, curl e jq. Use uma conta e um destinatário autorizados para teste.
A última chamada envia uma mensagem real.

## 1. Prepare as credenciais

Use a chave global definida na instalação. Escolha um token novo e exclusivo
para a instância e guarde-o no seu gerenciador de segredos. Os comandos abaixo
leem ambos sem gravar os valores no histórico do shell.

```bash
BASE_URL=http://localhost:8080
read -rs -p 'Chave global: ' GLOBAL_API_KEY && echo
read -rs -p 'Novo token da instância: ' INSTANCE_TOKEN && echo
```

## 2. Crie a instância

```bash
jq -n --arg token "$INSTANCE_TOKEN" '{name:"atendimento",token:$token}' |
  curl -sS "$BASE_URL/instance/create" \
    -H "apikey: $GLOBAL_API_KEY" -H 'Content-Type: application/json' --data-binary @- |
  jq '{id: .data.id, name: .data.name, error}'
```

Guarde o UUID de `data.id`. A resposta completa contém o token, por isso o
exemplo imprime apenas os campos necessários. Se já criou a instância,
reutilize o token dela e siga para a conexão.

## 3. Conecte e leia o QR

```bash
curl -sS "$BASE_URL/instance/connect" \
  -H "apikey: $INSTANCE_TOKEN" -H 'Content-Type: application/json' -d '{}'
```

A resposta confirma o início da conexão. Abra o [Manager](http://localhost:8080/manager)
para visualizar o QR da instância ou salve a imagem temporariamente em Linux
com o comando abaixo. A resposta de `GET /instance/qr` traz uma URL de dados PNG.

```bash
(
  set -eo pipefail
  umask 077
  qr=$(mktemp ./qr-XXXXXXXX)
  curl -fsS "$BASE_URL/instance/qr" -H "apikey: $INSTANCE_TOKEN" |
    jq -er '.data.qrcode | select(startswith("data:image/png;base64,")) | split(",")[1]' |
    base64 --decode > "$qr"
  echo "Abra a imagem PNG em $qr e apague o arquivo após o uso."
)
```

No celular, abra **Aparelhos conectados → Conectar um aparelho** e escaneie
o QR. Se a conta exigir passkey, siga o [guia de WebAuthn](../guias-api/passkey-pairing.md).
Para QR expirado, veja [como reiniciar o pareamento](../recursos-avancados/qrcode-connection.md).

## 4. Confirme a sessão

```bash
curl -sS "$BASE_URL/instance/status" -H "apikey: $INSTANCE_TOKEN" |
  jq '{connected: .data.Connected, loggedIn: .data.LoggedIn, error}'
```

Avance quando os dois valores forem `true`. Observe as maiúsculas em
`Connected` e `LoggedIn` na resposta original.

## 5. Envie uma mensagem

```bash
read -r -p 'Destino com DDI e DDD, só dígitos: ' DESTINO
jq -n --arg number "$DESTINO" '{number:$number,text:"Olá! Mensagem de teste."}' |
  curl -sS "$BASE_URL/send/text" \
    -H "apikey: $INSTANCE_TOKEN" -H 'Content-Type: application/json' --data-binary @- |
  jq '{message, id: .data.Info.ID, error}'
unset GLOBAL_API_KEY INSTANCE_TOKEN
```

Guarde o ID para correlacionar eventos. Um envio aceito não confirma leitura.
Na 0.7.3-cesar.8, destino sem cadastro pode resultar em 400 e falta de sessão
pareada em 409. Consulte [erros HTTP](../referencia/error-codes.md) e
[operações de mensagens](../guias-api/api-messages.md).
