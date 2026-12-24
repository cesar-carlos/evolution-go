# Publicar uma versão do fork

`VERSION` é a fonte para Makefile, Docker e versão compilada. A primeira versão foi
`0.7.2-cesar.1`, tag `v0.7.2-cesar.1`. Incremente `N` em `X.Y.Z-cesar.N` para cada
publicação na mesma base. Esse sufixo é um identificador SemVer de pré-release;
não representa uma release oficial. Tags publicadas não são movidas/reutilizadas.

1. Prepare versão, fichas afetadas, base e documentação em uma branch `codex/...`.
   Registre o resumo em [HISTORY.md](HISTORY.md) e aponte para ele no
   [inventário](PATCHES.md). Confira [F-012](patches/F-012.md) e preserve
   os títulos usados nas notas. Revise o [plano de reversão](DEPLOY.md).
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

## Falha parcial e reexecução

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
a versão e publique uma tag nova. Documente a tentativa anterior.
