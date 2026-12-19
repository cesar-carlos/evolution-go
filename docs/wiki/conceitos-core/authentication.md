# Autenticação

O [middleware HTTP](../../../pkg/middleware/) lê o header `apikey`. A rota define
qual segredo usar. A [referência](../referencia/api-reference.md#instâncias-17-endpoints)
separa as operações administrativas das operações da sessão.

| Credencial | Uso | Origem |
|---|---|---|
| `GLOBAL_API_KEY` | Criar, listar, consultar por ID, excluir, gerenciar proxy, forçar reconexão e ler logs | Ambiente do servidor |
| Token da instância | Conectar, consultar QR e status, configurar a própria instância, enviar e operar os demais domínios | Campo `token` em `POST /instance/create` |

```bash
curl -sS "$BASE_URL/instance/status" -H "apikey: $INSTANCE_TOKEN"
```

O middleware procura a instância pelo token. Acrescentar `instanceName` à URL
não troca a conta. Para `advanced-settings`, o UUID no caminho também deve
corresponder ao token. Um segredo ausente ou inválido resulta em 401.
Um ID de outra instância nessa rota resulta em 403.

## Outros acessos

- `GET /server/ok` verifica o serviço sem chave. `GET /license/status` informa
  se a licença está ativa. A licença é uma etapa separada das credenciais REST.
- [WebSocket de eventos](../recursos-avancados/events-system.md#websocket)
  usa `/ws?token=…&instanceId=…` com **chave global** e UUID. Omitir o UUID
  seleciona o modo de broadcast. Evite expor a chave em páginas e logs de acesso.
- O [Sender](../../fork/SENDER.md) usa credenciais de instância e um canal próprio.
  A [cerimônia de passkey](../guias-api/passkey-pairing.md) usa um token temporário.

Mantenha a chave administrativa no servidor. Isole o token de cada cliente
e oculte respostas de criação, consultas administrativas e QR em logs.
O [primeiro envio](../fundamentos/quickstart.md) mostra quando trocar de chave.
