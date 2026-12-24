# Diagnóstico do serviço

Identifique a versão da imagem ou do binário, o método, a rota e o status
HTTP. O roteiro abaixo usa o [Compose da raiz](../../../docker-compose.yml)
com `SERVER_PORT=8080`. Ajuste a URL se necessário.

## Verificar a inicialização

```sh
docker compose config --quiet
docker compose ps
docker compose logs --tail=100 postgres evolution-go
curl -i http://localhost:8080/server/ok
curl -i http://localhost:8080/license/status
```

| Sintoma | Verificação |
|---|---|
| Tag indisponível | Confira `docker compose config --images` e as [opções de imagem](../deploy-producao/docker-deployment.md#escolher-a-imagem) |
| Porta ocupada ou conexão recusada | Veja o mapeamento em `docker compose ps`. Se mudar `SERVER_PORT`, recrie o serviço com `docker compose up -d` |
| Falha no PostgreSQL | Confira `POSTGRES_PASSWORD` e o volume existente. O Compose aponta para `postgres:5432` e o binário local precisa de um endereço acessível no host |
| Falha na migração de enquetes | Confira a conexão, as permissões de escrita e o [procedimento para repetir a migração](../conceitos-core/database.md#persistência-de-votos) |
| MinIO ou RabbitMQ inacessível | Revise os endpoints. Para execução mínima, desative MinIO e deixe `AMQP_URL` vazia |
| Saúde em 200 e operações em 503 | Abra o [Manager](http://localhost:8080/manager/login) e confira a licença |

## Isolar uma instância

Com as variáveis do [primeiro envio](../fundamentos/quickstart.md), consulte a
sessão sem disparar mensagem.

```bash
curl -i "$BASE_URL/instance/status" -H "apikey: $INSTANCE_TOKEN"
```

- Em 401, confirme o token e o encaminhamento do header `apikey` pelo proxy.
  Veja [como distinguir erros de credencial e logout](../../fork/LOGS.md#diagnóstico-de-401-no-erp).
- Com `Connected` ou `LoggedIn` falso, identifique se houve parada, logout ou
  [expiração do pareamento](../recursos-avancados/qrcode-connection.md).
  Para quedas repetidas, compare os [ciclos de reconexão](../../fork/SESSIONS.md#diagnóstico-de-reconexões).
- Em 429, respeite `Retry-After`. Para outros retornos, consulte [erros HTTP](../referencia/error-codes.md).
- Para eventos ausentes, confira `subscribe`, habilitação do canal e recebimento
  no consumidor. Veja [eventos](../recursos-avancados/events-system.md).

## Coletar evidências

Consulte `GET /instance/logs/:instanceId` com a chave administrativa ou
`LOG_DIRECTORY/<id>/instance.log`. Use [logs detalhados](../fundamentos/configuration.md#logs-e-debug)
somente pelo tempo necessário. Registre horário, versão e passos reproduzíveis.
Antes de compartilhar trechos, retire tokens, URLs com segredos, QR, números de
telefone e conteúdo das mensagens. Veja [como contribuir](contributing.md).
