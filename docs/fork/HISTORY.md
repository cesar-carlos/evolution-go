# Histórico de auditorias e releases do fork

Para o estado e o critério de retirada de cada implementação, abra a ficha
correspondente no [índice](PATCHES.md). Consulte a [base adotada](../../.github/upstream-base.json)
e a [versão do código](../../VERSION) separadamente dos registros históricos.

## Comparação inicial

Base comparada em **2026-10-09**: oficial `0.7.2`, commit
`9337afc47e10b86cc896a6f432240e40fee95dd1`. Revisão inicial: 31 commits adicionais
até `83d8c96`; merges não são contados como problemas independentes.
Política de estados, atualização e retirada: [MAINTENANCE.md](MAINTENANCE.md).
Os itens da auditoria inicial têm essa data/base de comparação, salvo revisão posterior explícita.
Nenhum item foi considerado substituído pelo upstream nesta base.

Evidência geral: os seis PRs foram revisados e os checks Go completos foram executados
localmente em Docker antes de sua integração. A [CI de 83d8c96](https://github.com/cesar-carlos/evolution-go/actions/runs/37832975972)
aprovou build, vet, testes e race detector; falhou somente na publicação Docker por
ausência de credenciais. Isso não comprova integrações reais nem todos os caminhos concorrentes.

## Cobertura da auditoria dos 31 commits

| Commits | Itens |
|---|---|
| `16a799f` | F-009, F-011 |
| `59248af`, `f00f930`, `346a07f`, `7f91622` | F-001 (geração Swagger também F-011) |
| `e2f1627`, `e6a204b`, `67e9625`, `e323425`, `97b699e` | F-002 |
| `2905409` | Documentação F-001/F-002 |
| `2885ceb`, `00e91ca`, `ffe3945`, `ed05110`, `e21f776` | F-003 |
| `2e540ac`, `6ad714b` | F-004 |
| `1931961`, `bbf76f6`, `aa7f31b` | F-005 |
| `68d673a`, `f007e58` | F-006 |
| `7013bf0` | F-007 |
| `0fb2be0` | F-008/F-009 |
| `e85610e` | F-010 |
| `83d8c96` | F-011 |
| `15df3f7`, `882fd48`, `7ba8f68`, `1f46cfa` | Merges de F-003/F-001/F-002; conferir diff dos pais ao migrar |

## Validação da segunda release e pendências de homologação

F-013–F-018 compõem `0.7.2-cesar.2`, mantendo a base oficial em `0.7.2`.
Build, vet, testes e race detector completos passaram em Docker (Go 1.25.0 Linux),
assim como testes da dependência Whatsmeow, stores SQLite/PostgreSQL reais em ambiente
isolado, actionlint 1.7.7 e 12 guards de release. Cinco testes Playwright/Edge passaram;
a CI também os executa no Chromium Linux e detectou overflow do input de arquivo,
corrigido em `6dd14bf`. Consulte os checks dos PRs e o run da tag para o resultado final.

Renderização e cliques em Android/iOS/Web permanecem pendentes. Não houve envio real,
pagamento PIX ou implantação em produção. A publicação, os smoke tests de ambas as arquiteturas, os labels e o download
anônimo por digest foram aprovados no [registro da segunda release](releases/v0.7.2-cesar.2.json).
A primeira tentativa foi cancelada após downloads lentos no mirror Ubuntu; a segunda
passou, preservando a tag e o digest da versão anterior.

## Complementos da revisão de contribuições

F-013/F-016/F-018 receberam complementos de código ou regressões após a comparação
dos heads de 2026-10-09. O mapa dos PRs, diferenças novas e verificações de origem
está em [UPSTREAM-CONTRIBUTIONS.md](UPSTREAM-CONTRIBUTIONS.md). Os demais ajustes
de EXIF, Manager e Sender já estavam integrados e foram preservados.
O fork da biblioteca passou build, vet, testes e race detector em Docker Go 1.25.0.
A integração `cdc7388`, preparada para `0.7.2-cesar.3`, também passou build, vet,
testes e race detector completos do projeto, regressões da biblioteca fixada,
12 guards de publicação e cinco testes Playwright/Edge. A CI revalida PostgreSQL
isolado e Chromium Linux. A base oficial continua em `0.7.2`.
A homologação Android/iOS/Web continua pendente; não houve envio real nesta revisão.

## Publicação dos complementos — 0.7.2-cesar.3

Os complementos foram integrados na `main` pelo [PR do fork #10](https://github.com/cesar-carlos/evolution-go/pull/10),
commit `c73f3a9cfdaa87128c537449f49812e37966ac62`, sem alterar a base oficial.
A CI da `main` e o workflow da tag passaram. A segunda tentativa do workflow
concluiu a publicação; a primeira foi cancelada durante downloads lentos no mirror
Ubuntu, antes de executar o job de publicação.

O [registro da terceira release](releases/v0.7.2-cesar.3.json) preserva o digest,
manifesto/aliases, download anônimo e smoke tests de `linux/amd64` e `linux/arm64`.
Versão compilada, commit da biblioteca, labels e recursos Manager/Sender foram
conferidos nas duas imagens. O digest de `0.7.2-cesar.2` permanece preservado.
O mesmo registro é anexado à GitHub Release, sem substituir assets anteriores.

Não houve implantação em produção nem homologação real de WhatsApp. As limitações
interativas e o protocolo experimental continuam descritos em F-013 e no guia de
compatibilidade; publicação aprovada não representa comprovação de renderização/cliques.

## Publicação de armazenamento e ciclo de vida — 0.7.2-cesar.4

F-019/F-020 foram integrados pelos PRs #12/#13/#15; a versão foi preparada no #14.
Commit da tag: `bf85d753c3803158f0a1ee280180cd4914ad9db9`, validado na main e pelo
workflow da publicação. Base oficial 0.7.2 e patches anteriores preservados.

O [registro da quarta release](releases/v0.7.2-cesar.4.json) contém digest, aliases,
manifesto, download anônimo e smoke checks das duas arquiteturas. Versão compilada,
labels, biblioteca e recursos Manager/Sender foram conferidos. O mesmo registro
está anexado à GitHub Release; a imagem é pública e não publica alias latest.

O digest anterior (v3) permanece disponível para reversão. A comparação v3/v4 de
go.mod/go.sum, configuração e modelos não mostrou mudanças; não há novas migrações
de aplicação. Antes de reverter produção, conferir banco/sessões e backup conforme
o [guia](MAINTENANCE.md). Não houve acesso ao banco nem implantação em produção.
Pareamento, reconexão, passkey e renderização/cliques reais continuam pendentes.

## Revisão da base oficial 0.7.3 — 2026-11-17

Comparação: `9337afc47e10b86cc896a6f432240e40fee95dd1` →
`80d7c72c0727e091425d10f5654b7ccf07e01abe`. Candidato `0.7.3-cesar.1`.
O [guia de atualização](UPGRADE-0.7.3.md) registra dependência, contrato blocklist,
schema v16 e condições de implantação/reversão. Na integração inicial, nada foi
implantado ou publicado como release; a branch da biblioteca foi publicada para
resolver seu SHA. Posteriormente, em 2026-11-17, a release `0.7.3-cesar.1` foi
publicada com [CI, imagem e downloads anônimos verificados](releases/v0.7.3-cesar.1.json).
Depois da publicação, a versão foi [implantada em produção](deployments/2026-11-17-0.7.3-cesar.1.md)
com backup restaurado em teste, configurações preservadas e recuperação das 21
sessões anteriormente ativas. O registro da release conserva o retrato da
publicação; o registro de implantação documenta esta etapa posterior.

Todos os testes existentes do fork foram preservados. A comparação dos caminhos
alterados pela release e a suíte completa sustentam a seguinte decisão por item:

| Item | Estado nesta base | Decisão/evidência |
|---|---|---|
| F-001 | `local` | Avatar, prazos, erros e testes preservados; oficial só adapta outras APIs de usuário. |
| F-002 | `local` | PictureURL e enriquecimento limitado preservados; testes de queries passam. |
| F-003 | `local` | Preparação de edições e flags preservadas; fixtures da nova biblioteca passam. |
| F-004 | `local` | Escritas WS e limpeza por identidade preservadas; suíte e race passam. |
| F-005 | `local` | Settings parciais e isolamento preservados; testes HTTP/SQL passam. |
| F-006 | `local` | Menções em wrappers/mídia preservadas; testes de envio passam. |
| F-007 | `local` | Middleware de arrays permanece; sem retirada por ausência de nova solução oficial. |
| F-008 | `local` | Sanitização e configuração de logs mantidas; regressões passam. |
| F-009 | `exclusivo do fork` | Compose preservado; referência padrão avança ao candidato, sem iniciar stack. |
| F-010 | `exclusivo do fork` | E2E opcional preservado, não executado (envia mensagens reais). |
| F-011 | `exclusivo do fork` | Rules/CI preservadas; Swagger regenerado pelo make, sem edição manual. |
| F-012 | `exclusivo do fork` | Nova base/VERSION rastreáveis; guards de publicação preservados. |
| F-013 | `local` | Nós interativos, precedência e wrappers continuam no fork Whatsmeow; testes/race passam. |
| F-014 | `local` | Parsing de respostas e preservação de eventos mantidos; regressões passam. |
| F-015 | `local` | EXIF/dimensões/limites mantidos; regressões de mídia passam. |
| F-016 | `local` | Preview limitado, cancelamento, rede e metadados preservados; testes passam. |
| F-017 | `local` | Overlay touch preservado; Chromium cobre fixture e bundle real. |
| F-018 | `local` | Sender e liberação de assets na licença preservados; HTTP, stores e navegador passam. |
| F-019 | `parcialmente coberto pelo upstream` | Pool/retry oficiais sobrepostos; mantemos store por serviço, WAL, cancelamento e fechamento. SQLite/PostgreSQL e race passam. |
| F-020 | `local` | Lifecycle e workers preservados integralmente; regressões concorrentes passam. |
| F-021 | `local` | Descarte após logout remoto e favicon preservados; testes passam. |
| F-022 | `parcialmente coberto pelo upstream` | Revisão padrão atualizada; preservamos configuração/fetch e sincronização do handshake. |
| F-023 | `local` | Serialização do evento Archive preservada; regressão passa. |
| F-024 | `exclusivo do fork` | Monitor mantido; 11 testes passam sem SMTP/API reais. |
| F-025 | `substituído pelo upstream` | ACK equivalente na nova biblioteca; regressão preservada e mutação sem ACK detectada. |

A atualização HTTP da blocklist é intencional e documentada: `Items` substitui
`JIDs`; `AddressingMode` é adicionado. O teste HTTP verifica os três endpoints,
identidades PN/LID, Active e o envelope existente. Anotações e Swagger acompanham
o contrato. Não altera os patches F-001/F-002.

Validação local em Docker Linux, Go 1.26.10, CGO habilitado e dependências nativas:
build/vet/testes/race completos da aplicação e biblioteca; `go mod verify`;
SQLite temporário e PostgreSQL 16 descartável; 12 guards de release; 11 testes
do monitor; cinco regressões Playwright 1.62.1/Chromium; `make swagger` com swag
v1.16.3; actionlint 1.7.9; formatação dos Go alterados e `git diff --check`.
Os resultados locais não substituem os checks do commit final no GitHub.
A implantação e a reconexão das sessões foram verificadas posteriormente no
registro acima. Homologação de envio interativo, novo pareamento e passkey
continua pendente; saúde e reconexão não comprovam esses fluxos.

Auditoria adicional em 2026-11-17: as sete branches de contribuição foram
comparadas com a main `98bcc1f` e o PR #17 `2cf0b13`. Nenhum complemento de
F-001–F-006 ou F-019/F-020 ficou ausente; implementações, pontos de integração
e regressões estão registrados em [BRANCH-AUDIT-0.7.3.md](BRANCH-AUDIT-0.7.3.md).
Build/vet completos e testes/race com `-count=1` passaram novamente em Linux,
incluindo PostgreSQL 16 descartável e SQLite temporário. Nenhuma mudança de
código ou merge adicional foi necessário.


## Release 0.7.3-cesar.2

Preserva a base oficial 0.7.3, a dependência Whatsmeow e todos os patches
anteriores; adiciona F-026/F-027. Não há novas dependências, variáveis ou migrações
de banco em relação a 0.7.3-cesar.1. A validação do carrossel é mais estrita;
consulte [contrato e migração](CAROUSEL-NATS.md). Publicação e implantação devem
ser verificadas e registradas separadamente pelo digest.

Publicação 0.7.3-cesar.2 verificada em 2026-11-17: [evidência da imagem](releases/v0.7.3-cesar.2.json). Workflow aprovado e pulls anônimos amd64/arm64 confirmados pelo digest.

## Release 0.7.3-cesar.3

Release com F-028 e todos os patches anteriores, sobre a base oficial 0.7.3.
Sem mudanças de dependências, banco, configuração ou contrato HTTP em relação
a 0.7.3-cesar.2. Metadados de transporte corrigidos; lista com uma opção e
carrossel com dois cards homologados no celular em 2026-11-18, com as três
respostas recebidas pela API. Escopo e limitações no [registro de F-028](patches/F-028.md).
Publicação, digest e implantação são verificados separadamente.

Publicação 0.7.3-cesar.3 verificada em 2026-11-18: [evidência da imagem](releases/v0.7.3-cesar.3.json). Workflow aprovado e pulls anônimos amd64/arm64 confirmados pelo digest.

## Release 0.7.3-cesar.4

Inclui F-029 e todos os patches anteriores sobre a base oficial 0.7.3.
Sem mudanças de dependências ou esquema de banco/sessões. As configurações NATS
existentes permanecem válidas; URL vazia é inerte e NATS não é habilitado pela
atualização. Entrega real ao broker e consumidores continua pendente de homologação.
CI da implementação integrada aprovada em [44315003787](https://github.com/cesar-carlos/evolution-go/actions/runs/44315003787).
Publicação, digest e implantação são verificados separadamente.

Publicação e implantação verificadas em 2026-11-18: [evidência da release](releases/v0.7.3-cesar.4.json).
Workflow aprovado; digest e pulls anônimos amd64/arm64 confirmados. Backup de bancos
e sessões com checksums e restauração de teste aprovados antes da implantação.
API saudável, HTTP público 200, 37 instâncias e as mesmas 21 conectadas; configurações
e volumes preservados. NATS continua desabilitado globalmente e por instância,
com URL vazia. Entrega real ao broker permanece não homologada.

## Release 0.7.3-cesar.5

Inclui F-030, F-031, F-032 e todos os patches anteriores sobre a base oficial 0.7.3.
A tag `v0.7.3-cesar.5` foi criada na `main`, mas o GitHub Actions do fork estava
desativado pela política de escala de forks; o workflow **Publish fork release**
não executou e não há imagem GHCR nem GitHub Release dessa tag. A tag permanece
imutável. Publicação efetiva em `0.7.3-cesar.6`.

## Release 0.7.3-cesar.6

Republica F-030, F-031, F-032 e todos os patches anteriores sobre a base oficial
0.7.3, após reativar o GitHub Actions. Sem mudanças de dependências ou esquema
de banco/sessões em relação a `0.7.3-cesar.5`. Avatar ausente/oculto passa a
404/403; após `rate-overlimit`, cooldown de 45s por instância com `Retry-After`;
`/user/info` agrupa consultas simultâneas e cacheia usync curto.

Publicação e implantação verificadas em 2026-11-24: [evidência da release](releases/v0.7.3-cesar.6.json).
Workflow aprovado; digest e pulls anônimos amd64/arm64 confirmados. Backup de bancos
e sessões com checksums e restauração de teste aprovados antes da implantação.
API saudável, HTTP 200, 38 instâncias e as mesmas 20 conectadas; configurações
e volumes preservados. NATS continua desabilitado globalmente e por instância,
com URL vazia. Entrega real ao broker permanece não homologada.

## Release 0.7.3-cesar.7

Inclui F-033 e todos os patches anteriores sobre a base oficial 0.7.3.
Timeout e cancelamento de webhook, limites de recursos e ordem de shutdown
corrigidos. Payloads, filtros e configurações existentes preservados; sem
mudanças de dependências, banco ou formato de sessões. NATS não é habilitado.
Consulte [comportamento e limites de entrega](WEBHOOK-DELIVERY.md).
Publicação e implantação verificadas em 2026-11-29: [evidência da release](releases/v0.7.3-cesar.7.json).
Workflow aprovado, aliases de versão/SHA coincidentes e pulls anônimos amd64/arm64
confirmados. Backup de bancos e sessões com 12 checksums; restauração isolada
validou 38 instâncias, 25 dispositivos e 10003 registros de sessão antes da troca.
API saudável, HTTP 200 e as mesmas 22 sessões conectadas/logadas entre 38 instâncias.
Configurações e volumes preservados; somente `EVOLUTION_IMAGE` mudou no ambiente.
NATS permanece desabilitado, sem URL. Nenhuma nova mensagem real foi enviada;
entrega de webhook a consumidores externos não foi homologada.

## Release 0.7.3-cesar.8

Inclui F-034 e todos os patches anteriores sobre a base oficial 0.7.3.
Envio recusa sessão sem JID (HTTP 409) e mapeia número inexistente para 400,
sem gerar QR no caminho de send. Instância já pareada continua podendo restaurar
a sessão em memória. Sem mudanças de dependências, banco, formato de sessões
ou habilitação de NATS. O contrato HTTP 400/409 é intencional em relação ao 500
anterior. A [release 0.7.3-cesar.8](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.8)
foi publicada em 2026-12-02. A implantação registrada abaixo passou da
0.7.3-cesar.7 diretamente para a 0.7.3-cesar.9.

## Release 0.7.3-cesar.9

Inclui F-035, F-036 e os patches anteriores sobre a base oficial 0.7.3.
A [CI do PR #37](https://github.com/cesar-carlos/evolution-go/actions/runs/50509337574)
e a [CI da integração](https://github.com/cesar-carlos/evolution-go/actions/runs/50509833556)
passaram. A revisão F-011 reorganizou os guias e exemplos de operação.

Não há alteração de dependências, formato de sessão ou esquema PostgreSQL.
Em SQLite, os votos ficam em `dbdata/users.db`. Em instalações com MinIO,
revise as políticas existentes e proteja os logs antigos. A atualização
preserva as permissões do bucket e não revoga URLs já emitidas.
Quem atualiza da 0.7.3-cesar.7 também recebe as respostas HTTP 400 e 409
de F-034 no envio de mensagens.

Publicação e implantação verificadas em 2026-12-19. A [evidência da release](releases/v0.7.3-cesar.9.json)
registra a imagem por digest, as duas arquiteturas e os downloads anônimos.
O backup final foi restaurado em PostgreSQL 15 isolado antes da troca de imagem.
A restauração confirmou 37 instâncias, 28 dispositivos e 16.456 registros internos
de sessão, com a versão 16 do esquema de autenticação.

A API voltou a responder localmente em cerca de 32 segundos. As mesmas 25
instâncias reconectaram e autenticaram. As outras 12 já estavam desconectadas
e mantiveram esse estado. Apenas `EVOLUTION_IMAGE` mudou no ambiente. PostgreSQL,
volumes, identificadores e configurações das instâncias foram preservados.
Houve respostas HTTP 2xx nos webhooks de 19 instâncias. A verificação não
confirma processamento pelos consumidores. Não foram enviadas mensagens de teste.

## Release 0.7.3-cesar.10

O [PR #40](https://github.com/cesar-carlos/evolution-go/pull/40) atualiza F-011
e F-012 sobre a base oficial 0.7.3. A [CI da integração](https://github.com/cesar-carlos/evolution-go/actions/runs/50515502930)
e os [testes nativos das imagens](https://github.com/cesar-carlos/evolution-go/actions/runs/50515247825)
passaram. A publicação compila AMD64 e ARM64 em paralelo, verifica cada
imagem por digest e só então monta e promove o índice das duas arquiteturas.
O Dockerfile aceita `VERSION` com terminações de linha LF e CRLF.

Em relação à 0.7.3-cesar.9, não há mudanças na API, nas dependências Go,
no formato das sessões ou nos esquemas dos bancos. Não há migração de dados.

A [publicação da 0.7.3-cesar.10](https://github.com/cesar-carlos/evolution-go/actions/runs/50516288929)
levou 5min11s, ante 18min56s na
[0.7.3-cesar.9](https://github.com/cesar-carlos/evolution-go/actions/runs/50510963332).
A redução foi de 13min45s (72,6%).
O cálculo vai da criação do workflow até a publicação da GitHub Release,
incluindo as filas e a recuperação após a falha nas notas.
Do início do primeiro build ao fim do job `publish`, o tempo passou de
16min54s para 2min36s. Os tempos paralelos não são somados.

O workflow terminou com falha após 4min19s. As imagens e os aliases já
estavam verificados, mas o checkout das notas omitiu `docs/fork/PATCHES.md`.
A publicação foi concluída pela API do GitHub 52 s depois, usando o gerador
da tag original, sem mover a tag ou reconstruir a imagem. A correção de
F-012 compartilha o checkout das notas com um teste que roda antes dos builds
de release e nos PRs que alteram o processo de publicação.

A [evidência](releases/v0.7.3-cesar.10.json) registra digest, aliases,
downloads anônimos e tempos. A publicação não incluiu implantação em produção.

## Release 0.7.3-cesar.11

O [PR #43](https://github.com/cesar-carlos/evolution-go/pull/43) atualiza
F-008 e F-020 na base oficial 0.7.3. A [CI do PR](https://github.com/cesar-carlos/evolution-go/actions/runs/50919542793)
e a [CI da integração](https://github.com/cesar-carlos/evolution-go/actions/runs/50920997630)
passaram. O teste de prazo de F-001 passou a usar o relógio virtual do Go.

A atualização protege as credenciais de sessão e pareamento nos logs e
filtra mensagens históricas conhecidas na consulta administrativa. A
reconexão por instância trata quedas durante uma tentativa, respeita
revogações e registra duração, recorrência e resultado. O serviço agenda
a entrega de `Disconnected` antes de encerrar os workers.

Em relação à 0.7.3-cesar.10, os contratos públicos, o formato de sessões,
as dependências e o esquema dos bancos permanecem iguais. O pareamento
por QR e passkey continua disponível pelo Manager e pela API autenticada.
O console deixa de imprimir o QR. A atualização não remove arquivos
históricos nem troca os tokens existentes. Consulte o [guia de operação](LOGS.md).

A [CI da versão](https://github.com/cesar-carlos/evolution-go/actions/runs/50922776627)
e o [workflow de publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/50923136791)
passaram. O [registro da release](releases/v0.7.3-cesar.11.json) inclui o digest
e a verificação anônima das duas arquiteturas pela API do GHCR. Os testes
nativos conferiram as imagens sem iniciar o serviço. A homologação com
sessões reais depende da janela de produção.

## Release 0.7.3-cesar.12

O [PR #47](https://github.com/cesar-carlos/evolution-go/pull/47) identifica
eventos sem webhook e trata o aviso de recado nulo, conforme [F-037](patches/F-037.md).
O [PR #46](https://github.com/cesar-carlos/evolution-go/pull/46) organiza as fichas
e a consulta por implementação. Permanecem iguais os contratos públicos,
as dependências, os bancos e o formato de sessão da versão anterior.
Para reversão, consulte o [digest anterior](releases/v0.7.3-cesar.11.json)
e o [procedimento de implantação](DEPLOY.md).

A [CI da versão](https://github.com/cesar-carlos/evolution-go/actions/runs/51631690235)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/51632039200)
passaram. O [registro da release](releases/v0.7.3-cesar.12.json) documenta o
download anônimo por digest nas duas arquiteturas, a identidade da imagem e
as notas verificadas. Os testes de publicação não iniciaram sessões reais.

## Release 0.7.3-cesar.13

O commit [9d64aa0](https://github.com/cesar-carlos/evolution-go/commit/9d64aa095431a30e71eaa5de6a4ae608f0287cf5)
preserva a animação das figurinhas WebP e compara o tamanho declarado com o
download antes de converter as imagens estáticas para PNG ([F-038](patches/F-038.md)).
Atualizações internas de nome comercial passam a aparecer em DEBUG.
Falhas de conversão continuam gerando avisos ([F-037](patches/F-037.md)).

O Compose verifica o banco configurado no PostgreSQL desde `4565c10`.
O modelo de ambiente adota `GIN_MODE=release` ([F-009](patches/F-009.md)).
Os contratos públicos, as dependências, o esquema de banco e o formato das
sessões permanecem iguais aos da [versão anterior](releases/v0.7.3-cesar.12.json).
Para atualizar ou reverter uma instalação, siga o [guia de implantação](DEPLOY.md).

A [CI do commit](https://github.com/cesar-carlos/evolution-go/actions/runs/52119998517)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52120467919)
passaram. O [registro da versão](releases/v0.7.3-cesar.13.json) acompanha a
[release no GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.13).
O download anônimo por digest foi verificado em Linux AMD64 e ARM64. Os testes
de publicação rodaram sem conectar sessões de WhatsApp.

## Release 0.7.3-cesar.14

A [correção do WhatsMeow](https://github.com/cesar-carlos/whatsmeow/commit/dfc59492cea696375c30bec40f20b286b8bca4f0)
reconhece notificações do servidor com um único marcador `pq_count` vazio.
O diagnóstico passa a DEBUG e preserva os avisos de contagem inválida.
Veja [F-039](patches/F-039.md) para os limites e as regressões.

A revisão do WhatsMeow é a única mudança de dependência. Os contratos da API,
o esquema dos bancos e o formato das sessões permanecem iguais aos da
[versão anterior](releases/v0.7.3-cesar.13.json). Consulte o
[procedimento de implantação e reversão](DEPLOY.md).

A [CI do commit](https://github.com/cesar-carlos/evolution-go/actions/runs/52123490163)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52124043800)
passaram. Conferimos o download anônimo por digest para Linux AMD64 e ARM64.
Os testes de publicação rodaram sem conectar sessões de WhatsApp.
Na [release do GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.14),
use o [registro v0.7.3-cesar.14.json](releases/v0.7.3-cesar.14.json).
Ele corrige o texto de migração do anexo marcado como `superseded`.
O digest da imagem permanece o mesmo.

## Release 0.7.3-cesar.15

O [fork do WhatsMeow](https://github.com/cesar-carlos/whatsmeow/commit/b6bcf3bf10213318faa171e362407d5185ed44a0)
incorpora os 50 commits da base de novembro até [64f7de6](https://github.com/tulir/whatsmeow/commit/64f7de68a738bd9960b30bad8072fb460454f478).
Mantém o tratamento de listas e botões ([F-013](patches/F-013.md)) e do
marcador vazio `pq_count` ([F-039](patches/F-039.md)).

O WhatsMeow agora processa status com conteúdo no handler de mensagens.
O filtro da Evolution Go preserva as newsletters e descarta status pessoais
antes da entrega aos bots ([F-025](patches/F-025.md)). O log DEBUG registra
o motivo `personal_status` sem incluir a mensagem ([F-037](patches/F-037.md)).
Eventos de mensagem podem incluir novos campos do WhatsMeow, como `StanzaTag`.
Não há migração SQL nesta atualização. Para reverter, consulte o
[registro anterior](releases/v0.7.3-cesar.14.json) e o [guia](DEPLOY.md).

A [CI do WhatsMeow](https://github.com/cesar-carlos/whatsmeow/actions/runs/52126396884),
a [CI da Evolution Go](https://github.com/cesar-carlos/evolution-go/actions/runs/52126965437)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52127591257)
passaram. O [registro da release](releases/v0.7.3-cesar.15.json) acompanha a
[versão no GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.15).
Conferimos o download anônimo por digest para Linux AMD64 e ARM64 e a revisão
do WhatsMeow no binário AMD64. Os testes de publicação rodaram sem WhatsApp real.

## Release 0.7.3-cesar.16

A prévia de sincronização após reconexão passa a DEBUG sem gerar webhook.
A conclusão continua publicando `OfflineSyncCompleted`. O adaptador da
Evolution Go identifica os dois erros de chave do remetente ausente em
status pessoais antes do filtro de eventos. O diagnóstico DEBUG registra
somente o motivo e um contador. Falhas em conversas e grupos mantêm WARN.
Consulte [F-037](patches/F-037.md) e o [guia de logs](LOGS.md#eventos-sem-webhook).

O WhatsMeow permanece em `b6bcf3bf1021`. A versão da libsignal é a mesma
da [release anterior](releases/v0.7.3-cesar.15.json). A aplicação agora importa
seus tipos de erro diretamente. Não há migração, alteração de sessão ou
mudança na política de tentativas. Consulte o [guia de reversão](DEPLOY.md).

A [CI da Evolution Go](https://github.com/cesar-carlos/evolution-go/actions/runs/52129706773)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52129945815)
passaram. O [registro da release](releases/v0.7.3-cesar.16.json) acompanha a
[versão no GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.16).
Verificamos o download anônimo por digest para Linux AMD64 e ARM64 e o módulo
WhatsMeow do binário AMD64. A publicação foi testada sem sessões reais.

## Release 0.7.3-cesar.17

Uma queda de transporte durante o encerramento podia retirar uma sessão
da lista de inicialização. A [correção F-020](patches/F-020.md) preserva a
retomada de sessões pareadas e protege a atualização no banco contra mudanças
de identidade, logout e parada manual. A [seleção de sessões](SESSIONS.md)
continua respeitando `CONNECT_ON_STARTUP` e o cliente configurado.

O processo que encerra precisa conter a correção. Ao instalar esta versão
pela primeira vez, confira as sessões antes e depois da troca. Não há
migração de esquema ou mudança de dependências. Para reverter, consulte
o [registro da versão anterior](releases/v0.7.3-cesar.16.json) e o
[guia de implantação](DEPLOY.md).

A [CI da versão integrada](https://github.com/cesar-carlos/evolution-go/actions/runs/52132980880)
e a [publicação da imagem](https://github.com/cesar-carlos/evolution-go/actions/runs/52133205984)
passaram. O [registro da release](releases/v0.7.3-cesar.17.json) também está
disponível no [GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.17).
Verificamos o download anônimo pelo digest em Linux AMD64 e ARM64 e a versão
do WhatsMeow no binário AMD64. A CI não usou sessões reais do WhatsApp.

## Release 0.7.3-cesar.18

A [correção F-040](patches/F-040.md) distingue sucesso e falha após mudança
da identidade do remetente. O [fork do WhatsMeow](https://github.com/cesar-carlos/whatsmeow/commit/71c396cb426b87900637fa21d6026d9dfe61dc42)
passou na [CI com duas versões do Go](https://github.com/cesar-carlos/whatsmeow/actions/runs/52134819214).
O ajuste preserva as regras de confiança, o pareamento e o contrato da API.
Não há migração de banco. Para reverter, consulte o [registro da versão
anterior](releases/v0.7.3-cesar.17.json) e o [guia de implantação](DEPLOY.md).

A [CI da versão integrada](https://github.com/cesar-carlos/evolution-go/actions/runs/52135923428)
e a [publicação da imagem](https://github.com/cesar-carlos/evolution-go/actions/runs/52136537738)
passaram. O [registro da release](releases/v0.7.3-cesar.18.json) também está
disponível no [GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.18).
Verificamos o download anônimo por digest em Linux AMD64 e ARM64 e a revisão
do WhatsMeow no binário AMD64. Os testes de publicação usaram sessões simuladas
ou rodaram sem conexão com o WhatsApp.

## Release 0.7.3-cesar.19

A [correção F-041](patches/F-041.md) trata a falta de chave do remetente em
grupos e preserva o filtro de grupos ignorados. O [fork do WhatsMeow](https://github.com/cesar-carlos/whatsmeow/commit/85b63fa3e82e9b72652d3c9c2ede855012a5f520)
passou na [CI com duas versões do Go](https://github.com/cesar-carlos/whatsmeow/actions/runs/52137991069).
O reenvio depende da disponibilidade de uma cópia. Não há migração de banco
nem mudança na API HTTP. Para reverter, consulte o [registro da versão
anterior](releases/v0.7.3-cesar.18.json) e o [guia de implantação](DEPLOY.md).

A [CI da versão integrada](https://github.com/cesar-carlos/evolution-go/actions/runs/52139555564)
e a [publicação da imagem](https://github.com/cesar-carlos/evolution-go/actions/runs/52140079649)
passaram. O [registro da release](releases/v0.7.3-cesar.19.json) também está
disponível no [GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.19).
Verificamos o download anônimo pelo digest nas duas arquiteturas Linux
e a revisão do WhatsMeow no binário AMD64. O teste de recuperação usou
dispositivos simulados e um transporte local.

## Release 0.7.3-cesar.20

O [PR #58](https://github.com/cesar-carlos/evolution-go/pull/58) atualiza
[Alpine e WebP](patches/F-043.md), trata [avatares de comunidades](patches/F-001.md)
e limita novas tentativas na [inicialização do banco](patches/F-019.md)
e na [recuperação de mensagens](patches/F-041.md). O [PR #57](https://github.com/cesar-carlos/evolution-go/pull/57)
registra a [retenção no host](patches/F-042.md), independente da imagem.

A [fila criptografada](patches/F-044.md) permanece desativada por padrão.
A atualização padrão preserva a API, o formato das sessões e a entrega em memória.
Somente a ativação explícita cria as tabelas da fila no PostgreSQL de usuários.
Antes de reverter, confira [as pendências](WEBHOOK-DELIVERY.md#reversão-e-recuperação)
e use o [digest anterior](releases/v0.7.3-cesar.19.json) conforme o [guia](DEPLOY.md).

A [CI da main](https://github.com/cesar-carlos/evolution-go/actions/runs/52814134737)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52814414415)
passaram. O [registro da release](releases/v0.7.3-cesar.20.json) também está
disponível no [GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.20).
Os testes nativos cobriram Linux AMD64 e ARM64. Conferimos o download anônimo
pelo digest nas duas arquiteturas e as versões do WebP e WhatsMeow no binário
AMD64 sem iniciar sessões reais na homologação da imagem.

## Release 0.7.3-cesar.21

O [PR #61](https://github.com/cesar-carlos/evolution-go/pull/61) fixa a revisão
[`f4ef70afa0d8` do WhatsMeow](https://github.com/cesar-carlos/whatsmeow/pull/1).
Na [F-045](patches/F-045.md), o reenvio e o recebimento usam a sessão do
dispositivo hospedado de origem. Uma pré-chave de outro dispositivo continua
inválida. Os eventos públicos mantêm os identificadores normalizados.

A atualização preserva os limites de reenvio, a API, o banco e o formato das
sessões. Os testes isolados cobrem os dois domínios hospedados. A entrega no
aparelho depende de homologação separada. Para reverter, use o [digest da
versão anterior](releases/v0.7.3-cesar.20.json) conforme o [guia](DEPLOY.md).

A [CI da main](https://github.com/cesar-carlos/evolution-go/actions/runs/52823480451)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52823739445)
passaram. O [registro da release](releases/v0.7.3-cesar.21.json) também está
disponível no [GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.21).
As imagens Linux AMD64 e ARM64 passaram pelos testes nativos e pelo download
anônimo por digest. A conferência do binário AMD64 confirmou a revisão
do WhatsMeow registrada na [F-045](patches/F-045.md).

## Release 0.7.3-cesar.22

O [PR #64](https://github.com/cesar-carlos/evolution-go/pull/64) corrige o
[diagnóstico de MarkChatAsRead](patches/F-037.md). A sincronização de leitura
da conversa passa a DEBUG com `reason=chat_read_sync` e contador próprio.
Os eventos desconhecidos continuam em WARN. Os recibos de mensagens
`Read` e `ReadSelf` mantêm o encaminhamento pelo webhook `Receipt`.

A versão mantém o WhatsMeow `f4ef70afa0d8`, a API e o formato das sessões.
Não há migração de banco ou mudança de configuração. Para reverter, use o
[digest anterior](releases/v0.7.3-cesar.21.json) conforme o [guia](DEPLOY.md).

A [CI da main](https://github.com/cesar-carlos/evolution-go/actions/runs/52831284364)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52831656914)
passaram. O [registro da release](releases/v0.7.3-cesar.22.json) também está
disponível no [GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.22).
As imagens Linux AMD64 e ARM64 passaram pelos testes nativos e pelo download
anônimo por digest. A conferência do binário AMD64 confirmou a presença de
`chat_read_sync` da [F-037](patches/F-037.md) e do WhatsMeow `f4ef70afa0d8`.

## Release 0.7.3-cesar.23

O [PR #67](https://github.com/cesar-carlos/evolution-go/pull/67) inclui
[`CallReject`](patches/F-046.md) na categoria `CALL`. Os assinantes de
`CALL` e `ALL` devem aceitar esse novo valor de `event`. O webhook e o
WebSocket mantêm o formato dos eventos de chamada. RabbitMQ e NATS usam
`<instanceId>.callreject` por instância e `callreject` no modo global.
O [filtro específico do RabbitMQ](../wiki/recursos-avancados/events-system.md#rejeição-de-chamada)
continua com prioridade. A rejeição automática permanece restrita a `CallOffer`.

O WhatsMeow continua em `f4ef70afa0d8`. Não há migração de banco, sessões
ou configuração. Para reverter, use o [digest anterior](releases/v0.7.3-cesar.22.json)
conforme o [guia](DEPLOY.md).

A [CI da main](https://github.com/cesar-carlos/evolution-go/actions/runs/52838689212)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52838971822)
passaram. O [registro de verificação](releases/v0.7.3-cesar.23.json) também
está anexado à [release no GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.23).
As imagens Linux AMD64 e ARM64 passaram pelos testes nativos e pelo download
anônimo por digest. A verificação adicional do binário AMD64 confirmou
`CallReject`, `callreject` e o WhatsMeow `f4ef70afa0d8`.

## Release 0.7.3-cesar.24

O [PR #70](https://github.com/cesar-carlos/evolution-go/pull/70) atualiza o
WhatsMeow para [44638702edd1](https://github.com/cesar-carlos/whatsmeow/commit/44638702edd1081fbfd6fab54e32070b0e3a68f1).
O [diagnóstico por instância](patches/F-047.md) distingue a leitura com
uma sessão anterior da falha da tentativa. Apenas os dois registros
intermediários conhecidos da libsignal passam a DEBUG.

A [recuperação em grupos](patches/F-041.md) registra por que não solicitou
uma cópia ao celular. Nos casos de indisponibilidade comum ou idade acima
de 14 dias, observa o reenvio nativo por 35 segundos. O fim da janela sem
cópia legível não comprova perda. Envelopes vazios ou só de contexto deixam
a recuperação ativa aberta para uma cópia posterior.

Sem migração de banco, sessões ou configuração. Os contratos de eventos
e limites de reenvio permanecem iguais. Para reverter, use o
[digest anterior](releases/v0.7.3-cesar.23.json) conforme o [guia](DEPLOY.md).

A [CI da main](https://github.com/cesar-carlos/evolution-go/actions/runs/52848210343)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52848443727)
passaram. O [registro de verificação](releases/v0.7.3-cesar.24.json) também
está anexado à [release no GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.24).
As imagens Linux AMD64 e ARM64 passaram pelos testes nativos e pelo download
anônimo por digest. A inspeção do binário AMD64 confirmou os diagnósticos
de sessão e de reenvio nativo, o WhatsMeow `44638702edd1` e o WebP 1.4.0.

## Release 0.7.3-cesar.25

O [PR #73](https://github.com/cesar-carlos/evolution-go/pull/73) atualiza o
WhatsMeow para [4008b49ff190](https://github.com/cesar-carlos/whatsmeow/commit/4008b49ff19004c279463d2cafcd77463d8a888f)
e o leitor de [figurinhas](patches/F-038.md) para `golang.org/x/image v0.49.0`.
A conversão em PNG conserva a transparência em WebP sem perdas com VP8X e VP8L.
Animações e arquivos que não puderem ser convertidos mantêm os bytes originais.

O [diagnóstico de canais](patches/F-048.md) diferencia conteúdo ausente,
aninhado e inválido. A [observação em grupos](patches/F-041.md) acompanha
reenvios nativos no modo oculto elegível por 35 segundos sem pedir uma
cópia ao celular. O [AppState](patches/F-049.md) distingue divergências com
progresso de falhas na mesma versão, sem redefinir coleções automaticamente.

Sem migração de banco, sessão ou configuração. Contratos de eventos e limites
de reenvio preservados. Para reverter, use o [digest anterior](releases/v0.7.3-cesar.24.json)
conforme o [guia](DEPLOY.md).

A [CI da main](https://github.com/cesar-carlos/evolution-go/actions/runs/52967496696)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52967697077)
passaram. O [registro de verificação](releases/v0.7.3-cesar.25.json) também
está anexado à [release no GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.25).
Os testes nativos e o download anônimo por digest passaram em Linux AMD64
e ARM64. O binário AMD64 contém os diagnósticos de canais, grupos e AppState,
o WhatsMeow `4008b49ff190` e o pacote `golang.org/x/image v0.49.0`.

## Release 0.7.3-cesar.26

O [PR #76](https://github.com/cesar-carlos/evolution-go/pull/76) integra o
[WhatsMeow b21ef1226cb7](https://github.com/cesar-carlos/whatsmeow/commit/b21ef1226cb7913cdd0cfd9dcd7d119ef75a8d5b).
O [diagnóstico de grupos](patches/F-041.md) distingue a falta da chave
do remetente da falta de um estado específico e informa o resultado local
do pedido de reenvio. Só uma cópia legível confirma a recuperação.

A observação passiva libera a vaga inicial aos 35 segundos e pode reconhecer
cópias tardias por até cinco minutos desde a falha. Os [logs](LOGS.md#chave-ausente-em-grupo)
contam ocorrências por grupo e remetente com referências protegidas por sessão.
O modo oculto continua sem pedido adicional ao celular.

Sem migração de banco, sessão ou configuração. Contratos de eventos e limites
de reenvio preservados. Para reverter, use o [digest anterior](releases/v0.7.3-cesar.25.json)
conforme o [guia](DEPLOY.md).

A [CI da main](https://github.com/cesar-carlos/evolution-go/actions/runs/52979422234)
e a [publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52979695842)
passaram. O [registro de verificação](releases/v0.7.3-cesar.26.json) também
está anexado à [release no GitHub](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.26).
As imagens Linux AMD64 e ARM64 passaram pelos testes nativos e pelo download
anônimo por digest. A inspeção do binário AMD64 confirmou o WhatsMeow
`b21ef1226cb7` e os diagnósticos de recibos, recorrência e cópias tardias.

## Release 0.7.3-cesar.27

O [PR #79](https://github.com/cesar-carlos/evolution-go/pull/79) integra o
[WhatsMeow 67b14b54be7e](https://github.com/cesar-carlos/whatsmeow/commit/67b14b54be7ee43bd095f9aef42ee26aa2417212).
Com `ignoreGroups` ou `EVENT_IGNORE_GROUP` ativo, a falta de chave ou de
estado da chave em [grupos ignorados](patches/F-041.md#grupos-ignorados)
deixa de gerar pedidos de reenvio ao remetente. A opção por instância pode
mudar sem reconexão. O [log em DEBUG](LOGS.md#chave-ausente-em-grupo)
registra a dispensa antes da contagem de tentativas.

A recuperação de mensagens individuais, as confirmações do protocolo e a
distribuição de chaves continuam ativas. Sem migração de banco, sessão ou
configuração. Para reverter, use o [digest anterior](releases/v0.7.3-cesar.26.json)
conforme o [guia](DEPLOY.md).

### Evidência da publicação 0.7.3-cesar.27

A [release](https://github.com/cesar-carlos/evolution-go/releases/tag/v0.7.3-cesar.27) e o
[registro de verificação](releases/v0.7.3-cesar.27.json) identificam a
imagem obtida anonimamente por digest para Linux AMD64 e ARM64. A
[publicação](https://github.com/cesar-carlos/evolution-go/actions/runs/52990036263)
validou as duas arquiteturas. A inspeção do binário AMD64 confirmou a
revisão do WhatsMeow com o filtro de reenvio em grupos ignorados.
