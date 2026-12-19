# Instalação com Docker Compose

O [Compose da raiz](../../../docker-compose.yml) sobe a API e o PostgreSQL 15.
Este roteiro usa um diretório novo, Docker com Compose e a porta 8080.
Para executar o binário fora do Docker, siga o [guia de desenvolvimento](../desenvolvimento/development-guide.md).

## 1. Obtenha o fork

```sh
git clone https://github.com/cesar-carlos/evolution-go.git
cd evolution-go
docker compose version
```

Se já tiver o código, use a raiz do repositório. Confira [VERSION](../../../VERSION)
e a [imagem escolhida](../deploy-producao/docker-deployment.md) antes de iniciar.
O Compose usa uma imagem pronta. Para testar alterações locais, faça o build
descrito no guia de Docker.

## 2. Prepare o ambiente

Crie um arquivo `.env` na raiz. Preserve um arquivo existente. Para uma instalação
nova, substitua **os dois marcadores** por valores aleatórios diferentes. Use, por
exemplo, a saída de `openssl rand -hex 32` executado uma vez para cada segredo.
O Compose insere a senha diretamente nas URLs do banco.

```dotenv
SERVER_PORT=8080
POSTGRES_USER=evogo
POSTGRES_PASSWORD=SUBSTITUA_PELA_SENHA
GLOBAL_API_KEY=SUBSTITUA_PELA_CHAVE
DATABASE_SAVE_MESSAGES=false
CLIENT_NAME=evolution
OS_NAME=Evolution GO
WADEBUG=INFO
LOGTYPE=console
CONNECT_ON_STARTUP=false
CHECK_USER_EXISTS=true
MINIO_ENABLED=false
WEBHOOK_URL=
AMQP_URL=
NATS_URL=
```

O [modelo completo](../../../.env.example) contém credenciais ilustrativas, um destino
de webhook e serviços externos. Use apenas os destinos que você controla.
`POSTGRES_PASSWORD` precisa ser definido para o Compose mesmo que não apareça
como variável isolada no modelo. O Compose fornece as duas URLs PostgreSQL à API.

## 3. Inicie e verifique

```sh
docker compose config --quiet
docker compose up -d
docker compose ps
curl -fsS http://localhost:8080/server/ok
```

Aguarde a inicialização do banco e da API. A resposta esperada é `{"status":"ok"}`.
Se a porta estiver ocupada, altere `SERVER_PORT` e use a mesma porta nos exemplos.
Sem essa variável, o Compose publica **8081**. O mapeamento da raiz publica a API
nas interfaces do host. Restrinja o acesso antes de usar em rede compartilhada.

## 4. Ative a licença

Abra o [Manager](http://localhost:8080/manager/login), informe a URL da API e a
chave global e conclua o cadastro. Se já registrou o e-mail, consulte a
[ativação automática](configuration.md#licença-e-pareamento).

```sh
curl -fsS http://localhost:8080/license/status
```

Verifique se `status` é `active`. Enquanto a licença estiver inativa, as rotas
de negócio podem retornar 503 com `LICENSE_REQUIRED`, mesmo com a saúde em 200.

Continue no [primeiro envio](quickstart.md). Em caso de falha, veja o
[diagnóstico](../desenvolvimento/debugging.md).
