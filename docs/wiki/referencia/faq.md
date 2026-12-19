# Perguntas frequentes

### Qual porta devo usar?

O roteiro de [instalação](../fundamentos/installation.md) define `SERVER_PORT=8080`.
O Compose usa 8081 se a variável estiver vazia ou ausente. Confira a coluna de
portas em `docker compose ps`.

### A saúde responde 200. Por que a API ainda não funciona?

`/server/ok` verifica a resposta do serviço. Consulte `/license/status` para
confirmar a ativação e `/instance/status` com o token da instância para confirmar
a sessão. Veja [diagnóstico](../desenvolvimento/debugging.md).

### Qual chave uso no Swagger ou no curl?

O header é `apikey`. Use a chave global nas operações administrativas e o token
da instância no envio e nas consultas de sessão. Veja a
[lista por credencial](api-reference.md#instâncias-17-endpoints).

### Posso usar somente SQLite?

A aplicação depende de PostgreSQL para instâncias e configurações. O binário
aceita [SQLite para sessões e enquetes](../conceitos-core/database.md#sessões-e-enquetes-em-sqlite)
quando `POSTGRES_AUTH_DB` está vazia.

### O envio recupera um QR expirado?

Não. Faça uma nova conexão e [conclua o pareamento](../recursos-avancados/qrcode-connection.md).
Confira os [erros de envio](../guias-api/api-messages.md#erros-http-de-envio)
da versão instalada. Uma sessão pareada pode ser restaurada em memória.

### A foto do contato sempre vem em `/user/info`?

A foto é opcional. `/user/avatar` distingue foto ausente (404), indisponível
(403) e limite de consultas (429). Consulte [usuários](../guias-api/api-user.md).

### Por que recebi a resposta no telefone, mas não no consumidor?

Verifique a categoria assinada, a habilitação do canal, o destino e os logs do
consumidor. Para cliques, veja [ButtonClick](../guias-api/api-interactive.md#evento-buttonclick).
Consulte também os limites do [webhook](../../fork/WEBHOOK-DELIVERY.md)
e do [NATS](../../fork/NATS-DELIVERY.md).

### Como confirmar qual versão está em execução?

[VERSION](../../../VERSION) identifica a árvore de código. Confira a imagem e
o digest no ambiente implantado e compare com os [registros do fork](../../fork/releases/).
O [guia do Docker](../deploy-producao/docker-deployment.md) explica a seleção da imagem.
