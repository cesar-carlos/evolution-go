# Bancos de dados e sessões

O [Compose](../../../docker-compose.yml) usa um servidor PostgreSQL com dois
bancos. Ambos ficam no volume `postgres_data`. O [script de inicialização](../../../docker/examples/init-db.sql)
cria os bancos quando o volume é novo.

| Banco | Variável | Responsabilidade |
|---|---|---|
| `evogo_users` | `POSTGRES_USERS_DB` | Instâncias, configurações, mensagens persistidas, etiquetas e estado da licença |
| `evogo_auth` | `POSTGRES_AUTH_DB` | Sessões do whatsmeow e tabela `poll_votes` do serviço de enquetes |

O [entrypoint](../../../cmd/evolution-go/main.go) inicializa o banco de aplicação
com GORM e abre o banco de autenticação separadamente. Cada pool PostgreSQL é
configurado com até 25 conexões abertas e 5 ociosas. A aplicação tenta criar
bancos ausentes se tiver permissão. Em ambientes restritos, provisione-os antes
da inicialização e confira as permissões de migração.

## Persistência de mensagens

`DATABASE_SAVE_MESSAGES` deve estar definida mesmo quando `false`. Para consultar
o [status de mensagens](../guias-api/api-messages.md#status-da-mensagem),
verifique se os registros necessários estão sendo persistidos. A configuração de
[armazenamento de mídia](../recursos-avancados/media-storage.md) é independente.

## Sessões e enquetes em SQLite

Ao executar o binário com `POSTGRES_AUTH_DB` vazia, mantenha o PostgreSQL
da aplicação em `POSTGRES_USERS_DB`. O [Compose da raiz](../../../docker-compose.yml)
define `POSTGRES_AUTH_DB` mesmo com a variável vazia no `.env`.

Garanta escrita e persistência no diretório `dbdata` ao lado do executável.
Os dois arquivos têm funções diferentes.

| Arquivo | Conteúdo |
|---|---|
| `main.db` | Sessões do [whatsmeow](../../../pkg/whatsmeow/service/auth_store.go) |
| `users.db` | Tabela `poll_votes` do [serviço de enquetes](../../../pkg/poll/service/poll_service.go) |

A troca de banco não transfere sessões ou votos automaticamente. A recuperação
de JID ausente por número na reconexão forçada exige sessões em PostgreSQL.

## Persistência de votos

Em SQLite, um novo voto do mesmo participante na mesma enquete substitui
o anterior apenas na própria instância. No PostgreSQL, a chave existente
combina enquete e participante. Se outra instância já tiver gravado essa
combinação, a gravação falha e preserva o voto original.

Se a criação da tabela falhar, o serviço de enquetes retorna erro ao gravar
ou consultar votos. Confira o log `poll-service`, corrija a conexão ou as
permissões e reinicie a API para repetir a migração.

## Backup e recuperação

Preserve os dois bancos de forma consistente, os volumes e a configuração da
instalação. Se houver arquivos SQLite em uso, inclua o diretório de dados no
plano de recuperação. Proteja as cópias como credenciais de sessão e teste a
restauração em ambiente isolado antes de trocar de versão.
Veja [atualização e reversão](../deploy-producao/docker-deployment.md#atualizar-ou-reverter).
