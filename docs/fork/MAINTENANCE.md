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
  exigem tarefas próprias.
- Publicação de imagem não atualiza servidores. Homologação e implantação são etapas distintas.

## Antes de alterar código

Para uma mudança local, use a política desta página e apenas as fichas
pertinentes do [índice](PATCHES.md). Siga [AGENTS.md](../../AGENTS.md)
para escolher regras e validações. Sincronizar a base exige revisar todos os
itens ativos. Para as demais operações, abra só o procedimento correspondente.
Verifique árvore de trabalho, remotes e HEAD; preserve mudanças existentes.
Não assuma que branch de PR, fork de terceiros ou tag oficial contém uma correção:
compare código e testes. Use commits específicos para dependências e registre o motivo.

Atualize a ficha afetada em `patches/F-NNN.md` no mesmo conjunto de mudanças.
Ao mover código, testes ou guias, corrija os atalhos em [PATCHES.md](PATCHES.md).
Para um problema novo, use o próximo ID livre em ordem crescente, sem reutilização.
Crie a ficha e acrescente ao índice o título literal `## F-NNN — Assunto` e a
linha de links, como na [entrada F-036](PATCHES.md#f-036--política-do-bucket-e-urls-assinadas-do-minio).
O [gerador de notas](../../scripts/release/release.py) extrai os títulos de
`PATCHES.md`. Preserve a ordem e as âncoras existentes. Confira a
[prévia local](../../COMMANDS.md#índice-de-implementações).

Registre problema, comportamento esperado, commits/tag, PR/issue, testes,
evidências, limitações, data, base comparada e condição objetiva de retirada.
Use um dos estados abaixo.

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

[Sincronização, comparação e migração](UPSTREAM.md)

### Histórico sem ancestral comum

[Migração com preservação da main anterior](UPSTREAM.md#histórico-sem-ancestral-comum)

## Publicar uma versão do fork

[Versão, tag, CI, GHCR e evidências](PUBLISH.md)

### Falha parcial e reexecução

[Retomada sem mover a tag](PUBLISH.md#falha-parcial-e-reexecução)

## Instalação, homologação e reversão

[Digest, backup, validação e retorno à imagem anterior](DEPLOY.md)

## Sessões e parada de instâncias

[Propriedade do cliente, tentativas e shutdown](SESSIONS.md)

### Diagnóstico de reconexões

[Gatilhos, duração, resultados e recorrência](SESSIONS.md#diagnóstico-de-reconexões)

### Tratamento dos logs antigos e das credenciais

[Contenção, troca coordenada e diagnóstico de 401](LOGS.md)
