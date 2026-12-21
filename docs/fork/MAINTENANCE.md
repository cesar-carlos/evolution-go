# Manutenção do fork cesar-carlos

## Objetivo e decisões aprovadas

Este fork de [Evolution Go](https://github.com/evolution-foundation/evolution-go)
mantém funcionalidades utilizáveis enquanto correções aguardam integração oficial.
A distribuição é independente e não implica endosso da Evolution Foundation.
Preserve `LICENSE`, `NOTICE`, `TRADEMARKS.md`, atribuições e os componentes visuais
existentes. A política foi aprovada pelo responsável pelo fork em 2026-10-09.

- `origin`: `https://github.com/cesar-carlos/evolution-go.git`, destino das alterações.
- `upstream`: `https://github.com/evolution-foundation/evolution-go.git`, fonte oficial.
- `main`: código integrado e validado do fork; histórico publicado não é reescrito.
- Base oficial: [`.github/upstream-base.json`](../../.github/upstream-base.json).
- Diferenças e evidências: [PATCHES.md](PATCHES.md); instruções gerais: [AGENTS.md](../../AGENTS.md).
- Participação pública, respostas e propostas locais: [UPSTREAM-CONTRIBUTIONS.md](UPSTREAM-CONTRIBUTIONS.md).
- Releases estáveis oficiais são a base normal. Não acompanhar `develop` automaticamente.
- Cada correção local só é retirada quando a implementação oficial resolver seu
  comportamento completo, comprovado pelos testes relevantes. Merge sem conflito
  e PR fechado/mesclado não comprovam equivalência funcional.
- Novas correções de listas/botões, alterações do Manager e refatorações independentes
  exigem tarefas próprias. A primeira release contém as correções já integradas.
- Publicação de imagem não atualiza servidores. Homologação e implantação são etapas distintas.

## Antes de alterar código

Leia este guia e o inventário antes de corrigir bugs, trocar dependências, sincronizar
o upstream ou publicar. Consulte as rules por escopo conforme `AGENTS.md`.
Verifique árvore de trabalho, remotes e HEAD; preserve mudanças existentes.
Não assuma que branch de PR, fork de terceiros ou tag oficial contém uma correção:
compare código e testes. Use commits específicos para dependências e registre o motivo.

Atualize o item do inventário afetado no mesmo conjunto de mudanças. Para um problema
novo, atribua o próximo ID `F-NNN`, sem reutilizar IDs. Registre problema, comportamento
esperado, commits/tag, PR/issue, testes/evidências, limitações, data e base comparada,
e condição objetiva de retirada. Estados permitidos:

| Estado | Significado |
|---|---|
| `local` | Correção necessária na base oficial adotada |
| `parcialmente coberto pelo upstream` | Parte oficial validada; complemento local identificado |
| `substituído pelo upstream` | Código local redundante retirado; versão substituta e testes registrados |
| `exclusivo do fork` | Processo/configuração particular, avaliado separadamente em cada atualização |

Mantenha entradas substituídas como histórico. Preserve os testes que protegem o
comportamento, adaptando-os à implementação oficial. Evidência inexistente é pendência,
não aprovação. A data de revisão do inventário não significa teste real com WhatsApp.

## Atualizar a base oficial

1. Confirme `git status --short`, registre HEAD, release e digest atualmente usados.
   Faça backup de bancos e sessões antes de qualquer implantação com migrações.
2. Confira os remotes. Se necessário, configure `git remote add upstream
   https://github.com/evolution-foundation/evolution-go.git`; preserve `origin`.
3. Busque a release escolhida explicitamente: `git fetch --no-tags upstream
   refs/tags/<tag>:refs/tags/upstream-<tag>`. Confira release, tag e SHA completo
   com `git rev-parse upstream-<tag>^{commit}`. Os marcadores `<...>` devem ser substituídos.
4. Crie `codex/sync-upstream-<versao>` a partir da `main` validada e consulte
   `git merge-base HEAD upstream-<tag>`. Havendo ancestral comum, execute
   `git merge --no-ff upstream-<tag>` na branch de integração.
5. Revise todos os itens ativos do inventário. Adote soluções oficiais completas;
   mantenha complementos de soluções parciais; adapte patches ainda necessários.
   Resolva conflitos por comportamento, sem preferência global `ours`/`theirs`.
6. Atualize o inventário e os três campos da base oficial, usando o SHA do commit
   apontado pela tag (não o SHA de um objeto tag anotado). Atualize `VERSION` para
   `<versao-oficial>-cesar.1` e os exemplos de imagem afetados.
7. Execute a validação de `AGENTS.md`, confira o diff contra a base oficial e
   submeta a integração a revisão. Mescle na `main` somente com os checks aprovados.

### Histórico sem ancestral comum

Na comparação de 2026-10-09, `main` e `develop` oficiais não compartilham ancestral.
Revalide isso a cada atualização. Se a release escolhida vier de histórico independente,
não use `--allow-unrelated-histories` nem force-push para fingir um merge normal.

Crie uma branch de migração a partir da nova tag. Transporte por problema apenas
as mudanças ainda necessárias, usando o inventário para adaptar patches e testes.
Compare as árvores antiga/nova, contratos e configuração, e mantenha a `main`
anterior acessível por tag/branch de arquivo. Registre o novo plano de migração e
obtenha decisão explícita sobre a transição da branch principal antes de trocar
seu histórico. Atualize a base registrada para a nova origem real.

## Publicar uma versão do fork

`VERSION` é a fonte para Makefile, Docker e versão compilada. A primeira versão é
`0.7.2-cesar.1`, tag `v0.7.2-cesar.1`. Incremente `N` em `X.Y.Z-cesar.N` para cada
publicação na mesma base. Esse sufixo é um identificador SemVer de pré-release;
não representa uma release oficial. Tags publicadas não são movidas/reutilizadas.

1. Prepare versão, inventário, base e documentação em uma branch `codex/...`.
2. Execute testes, confira a CI do commit final e integre a alteração na `main`.
3. Crie uma tag anotada no commit validado: `git tag -a v<versao> -m "Fork <versao>"`.
4. Publique somente essa tag: `git push origin v<versao>`.
5. Acompanhe o workflow **Publish fork release**. Ele verifica tag/VERSION,
   pertencimento à `main`, tag oficial/SHA/base, qualidade e identidade da imagem.
6. Confira a GitHub Release e o pacote público
   [GHCR](https://github.com/cesar-carlos/evolution-go/pkgs/container/evolution-go).
   Na primeira publicação, defina a visibilidade do pacote como pública em
   **Package settings → Change visibility → Public**. Essa configuração do GHCR
   é independente da visibilidade do repositório; pode exigir a interface GitHub.
7. Verifique pull anônimo pelo digest, manifesto e arquiteturas. Use um diretório
   temporário novo com apenas `config.json` contendo `{}` e execute
   `docker --config <diretorio> pull <imagem>@<digest>`, preservando sua configuração
   Docker habitual. Registre a evidência em `docs/fork/releases/<tag>.json` e anexe
   esse arquivo à GitHub Release, sem sobrescrever assets existentes. A primeira
   publicação só está concluída após essa verificação.

A CI roda em PRs e pushes na `main`; imagens são publicadas apenas por tags
`v*-cesar.*` válidas. A formatação em releases compara os arquivos alterados com a
base oficial registrada; em PRs compara com a base do PR. Base ausente/inválida falha.
Não executar formatadores sobre todo o projeto para ocultar dívida anterior.
Novos commits cancelam a execução anterior do mesmo PR. Pushes para `main`,
execuções manuais e tags mantêm verificações independentes. O checkout parcial
preserva a ancestralidade e exclui o binário legado na raiz.

PRs que alteram Dockerfile, `.dockerignore`, os workflows de imagem ou
`scripts/release/` também compilam e testam as duas arquiteturas em runners
nativos, sem login ou publicação. O job `check-notes` usa o mesmo checkout
da publicação e um digest fictício para conferir a geração das notas antes
de enviar as imagens ao registro. O job de navegador usa o Chromium headless
shell. Ao adotar outro canal, ajuste também a instalação do Playwright.

A imagem é `ghcr.io/cesar-carlos/evolution-go:<versao>`, com alias
`sha-<SHA-completo>`, para `linux/amd64` e `linux/arm64`. Não há alias `latest`.
O workflow usa `GITHUB_TOKEN`, permissões por job e metadados de origem, revisão,
versão e base. A GitHub Release é criada após build, verificação e smoke checks.

### Falha parcial e reexecução

Após a aprovação da qualidade, os runners AMD64 e ARM64 compilam em paralelo
e enviam cada imagem ao GHCR por digest. Cada runner executa os smoke checks
no próprio digest. Só então o workflow monta o índice com as duas arquiteturas,
confere o digest e os metadados do candidato `sha-<SHA-completo>` e promove a versão.
As tags de release são únicas. O workflow dispensa a exportação de cache de
camadas por tag, que outras tags não poderiam recuperar.
Ao reexecutar o mesmo run/tag, o workflow verifica os aliases existentes. Só reutiliza
imagem com a mesma revisão, versão, base e arquiteturas. Aliases divergentes,
autenticação inválida e falhas de consulta interrompem o processo. Uma versão
existente de outro conteúdo jamais autoriza sobrescrita. Release existente deve
ter notas idênticas, normalizando apenas CRLF/LF e quebras de linha finais do
cliente/API; alterações editoriais posteriores exigem revisão consciente.

A tag inicial `v0.7.2-cesar.1` preserva o comparador original `gh --jq`/`cmp`.
Suas notas foram normalizadas sem LF final para permitir a reexecução desse
workflow imutável. O comparador da `main` lê JSON; a regressão e a verificação
estão registradas no inventário e no [registro da primeira release](releases/v0.7.2-cesar.1.json).

Se a imagem foi publicada mas a release falhou, corrija a causa e reexecute o job/run
original sem mover a tag. Se o código da própria release precisar mudar, incremente
a versão e publique uma tag nova; documente a tentativa anterior.

## Instalação, homologação e reversão

Para uma instalação reproduzível, copie da release o digest verificado:

```sh
docker pull ghcr.io/cesar-carlos/evolution-go@sha256:<digest-da-release>
```

No Compose raiz, `EVOLUTION_IMAGE` permite usar esse mesmo valor completo. O default
identifica a versão em `VERSION`; use digest em produção. As demais configurações seguem
[.env.example](../../.env.example). Prepare a configuração antes de executar o Compose;
este guia não autoriza iniciar serviços de produção durante testes da manutenção.

Os checks automatizados não usam licença, WhatsApp, banco de produção nem credenciais
reais. Smoke checks conferem os recursos da imagem e executam apenas `server -h`.
Homologação funcional deve registrar versão/digest, ambiente e resultados para sessões,
consultas, menções, eventos, configurações e isolamento. A [homologação móvel de F-028](INTERACTIVE-COMPATIBILITY.md#homologação-móvel-de-f-028--2026-11-18)
cobre somente o cenário registrado de lista e carrossel; outras combinações de
botões, mídia e clientes exigem validação própria.

Antes de implantar, registre o digest anterior e revise migrações de aplicação,
whatsmeow e formato de sessões. Voltar a imagem não desfaz migrações. Se o banco não
for compatível, planeje restauração consistente de banco/sessões antes da reversão.
A primeira release deste fork não possui release anterior própria: registre o digest
da instalação que ela substituir. Após implantação autorizada, confira saúde,
reconexões e entrega de eventos; registre resultados e eventuais regressões.

Referências: [Git merge](https://git-scm.com/docs/git-merge),
[sincronizar forks](https://docs.github.com/en/pull-requests/how-tos/work-with-forks/syncing-a-fork),
[GHCR](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry).

## Sessões e parada de instâncias

O serviço Whatsmeow é dono do registro sincronizado e dos workers de cada execução.
Consumidores usam GetClient/WaitClient; não leem nem escrevem os mapas legados dos
construtores. Uma parada manual conserva a sessão persistida e não reconecta.
Logout/exclusão tentam desautenticar o cliente conectado antes de desligar o
transporte. Exclusão bloqueia um início atrasado com o mesmo token; recriação com
novo token é permitida. Nenhuma dessas operações fecha o authDB compartilhado.

Falha transitória com sessão válida permite cinco tentativas automáticas, com
backoff de 1, 2, 4, 8 e 16 segundos e jitter de até 20%. Sucesso exige Connected,
não apenas abrir o WebSocket. Esgotamento ou expiração do QR deixam a instância
desconectada; use connect/reconnect explicitamente para tentar novamente. Consultar
QR não reinicia um pareamento expirado. Pair aguarda QR/passkey disponível sem uma
espera fixa. Uma cerimônia passkey em andamento continua protegida durante sua
janela atual de cinco minutos; pareamento real continua pendente de homologação.

No shutdown, novos inícios são bloqueados, HTTP é drenado (até 10 segundos), as
execuções e reconexões são canceladas/aguardadas e o store SQLite é fechado antes
dos bancos do entrypoint. O orçamento total é 30 segundos; encerramento incompleto
é registrado. O PostgreSQL mantém o pool configurado no entrypoint; SQLite de
sessões usa dbdata/main.db, WAL e uma conexão, separado de users.db.

### Diagnóstico de reconexões

Consulte o arquivo da instância em `LOG_DIRECTORY/<id>/instance.log` ou
`GET /instance/logs/{instanceId}` com autenticação administrativa. Filtre
por `reconnect` e pelo ID da instância. Compare eventos na mesma janela UTC.
O serviço grava o início, as novas tentativas e o resultado da operação.

- `trigger=disconnected` indica que o transporte caiu. O evento
  `Disconnected` não traz a causa. O prefixo `Client/<id>` na saída do
  whatsmeow permite correlacionar avisos de stream e erros de leitura do
  socket. Só registre 503 quando houver um código explícito para aquela
  conexão. EOF sozinho não determina a causa nem identifica um consumidor.
- `trigger=requested` corresponde ao pedido explícito. O gatilho legado
  `undecryptable` usa a mesma fila por instância. Nenhum deles incrementa
  o contador de quedas. Uma queda durante o pedido explícito pode iniciar
  a recuperação automática da sessão pareada.
- `attempt` começa em zero. `duration_ms` mede o tempo desde o início do
  controle de reconexão, incluindo a espera e as tentativas. O resultado
  `connected` exige o evento de autenticação para sessões existentes.
  `pairing` indica que o transporte ficou disponível para pareamento.
- `consecutive_drops` conta ciclos automáticos por instância em memória.
  A segunda queda e as seguintes geram WARN quando o intervalo desde
  a anterior é menor que dez minutos. Dez minutos sem nova queda,
  exclusão ou reinício do processo zeram a série. Tentativas do mesmo
  ciclo não contam como novas quedas.
- WARN também sinaliza `retry`, `permanent` e `session_changed`.
  Verifique revogação, substituição da conexão e a identidade da sessão
  antes de intervir. ERROR sinaliza `load_failed`, `start_failed`, `failed`
  ou `exhausted`. Confira o banco, o estado da instância e o transporte.
  `cancelled` pode acompanhar parada manual ou shutdown. Compare com
  `GET /instance/status` antes de tentar nova conexão.

### Tratamento dos logs antigos e das credenciais

A versão corrigida filtra mensagens antigas conhecidas na consulta
administrativa. Os arquivos existentes, rotações, cópias externas e
backups conservam os dados originais. Trate os tokens que apareceram em
logs como expostos. Planeje a intervenção em janela aprovada.

1. Restrinja o acesso aos arquivos, históricos de container, proxies,
   coletores, exportações e backups. Identifique instâncias e períodos
   afetados sem reproduzir tokens, QR, URLs de pareamento ou mensagens.
   Preserve a evidência necessária conforme a política de retenção.
2. Após instalar a correção, verifique com dados fictícios a gravação e
   a consulta de logs. Revise a configuração dos proxies para ocultar
   também os caminhos de cerimônia e parâmetros de autenticação.
3. Inventarie consumidores de cada token, incluindo webhooks, integrações
   e clientes WebSocket. Combine a substituição por instância, em canal
   seguro, com invalidação de cache e atualização coordenada dos clientes.
   Valide que o token antigo é recusado, o novo funciona e as sessões e
   assinaturas permanecem corretas. Nunca exclua a sessão para rotacionar
   uma credencial. Este guia não executa a rotação.
4. Após autorização, sanitize ou descarte os registros afetados conforme
   as obrigações de auditoria. Inclua arquivos compactados e réplicas.
   Proteja o último backup validado e evite reativar tokens antigos numa
   restauração. Registre apenas datas, escopo e resultados.
