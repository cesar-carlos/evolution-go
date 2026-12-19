# Operação com Docker Compose

Use a [instalação](../fundamentos/installation.md) para preparar o `.env`.
Este guia descreve o [Compose da raiz](../../../docker-compose.yml).
Os exemplos em `docker/examples/` têm configurações próprias.

## Escolher a imagem

| Objetivo | Como configurar `EVOLUTION_IMAGE` no `.env` |
|---|---|
| Usar a tag indicada no Compose | Omita a variável e confira `docker compose config --images` |
| Reproduzir uma release | Use o nome completo `ghcr.io/cesar-carlos/evolution-go@sha256:…` do [registro verificado](../../fork/releases/) |
| Testar a árvore local | Compile a imagem abaixo e defina `EVOLUTION_IMAGE=evolution-go:local` |

```sh
docker build -t evolution-go:local .
```

O [Dockerfile](../../../Dockerfile) lê [VERSION](../../../VERSION). Uma imagem de
uma release anterior executa o contrato daquela release. Por exemplo, o registro
[0.7.3-cesar.7](../../fork/releases/v0.7.3-cesar.7.json) precede a mudança de erros
de envio da 0.7.3-cesar.8. Se a tag desejada estiver indisponível, use o build
local para testar esse código. O fork não publica o alias `latest`.

## Rede e volumes

| Recurso | Uso |
|---|---|
| `evolution-go` | Publica a mesma porta no host e no container. O `.env` sugerido usa 8080 e a ausência de `SERVER_PORT` resulta em 8081 |
| `postgres` | PostgreSQL 15 em `postgres:5432` na rede interna, sem publicação no host |
| `postgres_data` | Dados de `evogo_auth` e `evogo_users` |
| `evolution_data` | Diretório `/app/dbdata` |
| `evolution_logs` | Logs em `/app/logs` com o diretório padrão |

O [script de inicialização](../../../docker/examples/init-db.sql) cria os dois
bancos na primeira inicialização do volume. Alterar a senha no `.env` não troca
a senha de um usuário já criado no PostgreSQL. Preserve os volumes e o nome
do projeto ao atualizar. Os nomes de container são fixos.

## Verificações operacionais

```sh
docker compose config --quiet
docker compose config --images
docker compose ps
docker compose logs --tail=100 postgres evolution-go
curl -fsS http://localhost:8080/server/ok
```

Revise logs localmente. O Compose limita os logs `json-file` de cada serviço a
cinco arquivos de 100 MB. O monitor de saúde da API consulta `/server/ok`.
Confirme licença, sessões e recebimento de eventos separadamente. Para acesso
externo, revise a [segurança da implantação](security.md).

## Atualizar ou reverter

1. Registre a imagem e o digest atuais. Revise a [migração](../../fork/UPGRADE-0.7.3.md)
   e prepare backups consistentes dos bancos e sessões com restauração testada.
2. Selecione a nova imagem por digest e valide a configuração. Para uma imagem
   remota, execute `docker compose pull evolution-go`.
3. Em janela de manutenção, execute `docker compose up -d evolution-go`.
   Verifique a saúde, a licença e as sessões antes de retomar o tráfego.
4. Para reverter, confira a compatibilidade do esquema. Voltar a imagem não desfaz
   migrações. Siga o [procedimento de reversão](../../fork/MAINTENANCE.md#instalação-homologação-e-reversão).

Para uma parada planejada, use `docker compose stop -t 35`. O processo reserva
até 30 segundos para o encerramento. `docker compose start` retoma os mesmos
containers. Evite `down -v` em instalações com dados persistentes.
