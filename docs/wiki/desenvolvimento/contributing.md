# Como contribuir

O [fork cesar-carlos](https://github.com/cesar-carlos/evolution-go) mantém
correções locais sobre o [projeto oficial](https://github.com/evolution-foundation/evolution-go).
Confira o destino da contribuição antes de abrir uma issue ou um PR.

## Relatar um problema

Pesquise relatos existentes. Para um problema específico do fork, use as
[issues do fork](https://github.com/cesar-carlos/evolution-go/issues). Se o caso
for reproduzível na base oficial, consulte as
[issues do upstream](https://github.com/evolution-foundation/evolution-go/issues).

Inclua versão ou digest, ambiente, passos mínimos, resultado esperado e
observado. Remova credenciais e dados pessoais. **Comunique vulnerabilidades
em privado** pelo e-mail [suporte@evofoundation.com.br](mailto:suporte@evofoundation.com.br).

## Preparar uma alteração

1. Leia [AGENTS.md](../../../AGENTS.md) e consulte a [manutenção](../../fork/MAINTENANCE.md)
   e as fichas afetadas no [índice](../../fork/PATCHES.md). Confira a base e o escopo do patch.
2. Prepare o [ambiente local](development-guide.md). Mantenha cada alteração
   focada e siga o padrão do domínio. Para uma correção, inclua o teste de regressão.
3. Valide os pacotes afetados conforme as instruções do repositório. Formate
   somente os arquivos Go alterados. Confira a documentação e os exemplos
   relacionados ao contrato.
4. Revise `git diff` e `git diff --check`. Use um commit por mudança lógica,
   por exemplo `docs: corrige exemplos de autenticação`.

## Enviar para revisão

Use o [template de PR](../../../.github/pull_request_template.md). Informe
motivação, impacto, testes, limitações e migração quando aplicável. Vincule
a issue correspondente. Responda às revisões no mesmo PR e preserve as
atribuições do projeto. Separe ajustes exclusivos do fork de propostas para
o upstream. Consulte as [contribuições anteriores](../../fork/UPSTREAM-CONTRIBUTIONS.md).
