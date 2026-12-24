# Atualizar a base oficial

Siga a [política do fork](MAINTENANCE.md). Use o [índice](PATCHES.md) para
revisar cada ficha e a [última comparação](HISTORY.md#revisão-da-base-oficial-073--2026-11-17) como referência.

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

## Histórico sem ancestral comum

Na comparação de 2026-10-09, `main` e `develop` oficiais não compartilham ancestral.
Revalide isso a cada atualização. Se a release escolhida vier de histórico independente,
não use `--allow-unrelated-histories` nem force-push para fingir um merge normal.

Crie uma branch de migração a partir da nova tag. Transporte por problema apenas
as mudanças ainda necessárias, usando o inventário para adaptar patches e testes.
Compare as árvores antiga/nova, contratos e configuração, e mantenha a `main`
anterior acessível por tag/branch de arquivo. Registre o novo plano de migração e
obtenha decisão explícita sobre a transição da branch principal antes de trocar
seu histórico. Atualize a base registrada para a nova origem real.
