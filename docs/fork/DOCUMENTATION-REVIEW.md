# Revisões da documentação

## 2026-12-24 — contexto por implementação

Revisão local de `fc1cd0f` na 0.7.3-cesar.11, base oficial 0.7.3.
[AGENTS.md](../../AGENTS.md) orienta a seleção de contexto. O
[índice](PATCHES.md) preserva os títulos usados pelo gerador de notas.
Cada ID tem uma ficha em `patches/`. Auditorias e publicações ficam no
[histórico](HISTORY.md). A política aponta para procedimentos independentes.

### Volume de leitura

Antes, a orientação para corrigir um bug exigia ler `MAINTENANCE.md` e
`PATCHES.md` completos (91.914 bytes em UTF-8 com LF). Para reproduzir
a comparação, some a política atual, as linhas da [busca](../../COMMANDS.md#índice-de-implementações)
com `rg -i` e a ficha indicada.

| Busca | Ficha | Redução aproximada |
|---|---|---|
| `webhook` | [F-033](patches/F-033.md) | 92% |
| `minio` | [F-036](patches/F-036.md) | 93% |
| `reconexão` | [F-020](patches/F-020.md) | 90% |

A medida considera apenas esses documentos. O contexto real também depende
da ferramenta, das regras selecionadas, do código, dos testes e dos consumidores.
A sincronização da base continua exigindo a revisão de todos os itens ativos.

### Verificações

- Conferidos os 36 IDs, seus títulos e fichas, destinos locais e âncoras.
- A prévia do gerador com digest fictício foi idêntica à anterior, inclusive
  com apenas os arquivos do checkout parcial de notas. Os 16 testes locais
  de `scripts/release` passaram.
- O Cursor passou de cinco regras com `alwaysApply: true` para uma entrada
  global. Conferência estática das regras, sem medir uma sessão do editor.
  Sem mudanças no serviço, na CI ou na produção.

## 2026-12-19 — 0.7.3-cesar.8

Revisão do código em `acb0cd7` sobre a base oficial 0.7.3. O [índice](../README.md)
separa instalação, integração, operação e manutenção. A [wiki](../wiki/README.md)
centraliza os guias por tarefa. Os exemplos de implantação usam o Compose da
raiz. As receitas alternativas de Swarm e Kubernetes e os exemplos anteriores
continuam no [histórico da wiki](https://github.com/cesar-carlos/evolution-go/tree/acb0cd7fd398bcb28a5eb4067bc4178f24a09e6e/docs/wiki).

### O que foi conferido

- As 85 combinações de método e caminho dos grupos de negócio de
  [routes.go](../../pkg/routes/routes.go) coincidem com a
  [referência](../wiki/referencia/api-reference.md). Saúde, licença, interfaces,
  WebSocket e passkey são descritos separadamente.
- Os exemplos de criação, QR, status, envio, votos, configurações de grupo
  e da instância, lista de bloqueios e etiquetas foram revistos a partir do
  código. A documentação de eventos distingue assinatura, nome do evento,
  habilitação por canal e confirmação pelo consumidor.
- A [configuração mínima](../wiki/fundamentos/installation.md#2-prepare-o-ambiente)
  foi verificada com `docker compose config` em diretório temporário, com a
  porta 8080 definida e com a alternativa 8081 quando ausente. A conferência
  incluiu os destinos dos dois bancos e a tag da imagem.
- Foram conferidos links locais, âncoras, sintaxe de blocos JSON e shell,
  nomes de variáveis, alvos do Makefile e o diff. A análise de sintaxe
  não executa as chamadas de API.

### Limites e pendências

- A revisão de `acb0cd7` identificou a falha de inicialização das enquetes
  com SQLite e a tentativa de liberar leitura pública no MinIO. As correções
  locais e as regressões estão em [F-035](patches/F-035.md)
  e [F-036](patches/F-036.md).
- A revisão não cobre campo a campo todas as respostas. As pendências de
  chat e `/group/myall` continuam indicadas nos guias. Faltam testes reais
  por cliente e confirmação de entrega aos consumidores externos.
- A [evidência da 0.7.3-cesar.7](releases/v0.7.3-cesar.7.json) inclui F-033.
  A mudança F-034 consta no código 0.7.3-cesar.8. Esta revisão não verificou
  publicação, digest nem implantação dessa versão.
- A etapa documental alterou somente Markdown. Na etapa de correção, o build,
  `go vet` e os testes Go com e sem `-race` passaram em Linux. Não houve acesso
  ao WhatsApp, envio de mensagens, alteração de bucket externo ou implantação.

## Registro histórico de 2026-11-29

As observações abaixo descrevem a revisão daquela data. Para o comportamento
atual do webhook, consulte [F-033](WEBHOOK-DELIVERY.md).

Revisão local sobre a versão **0.7.3-cesar.6**, preservando as correções documentais
de homologação já presentes na árvore. Nenhum acesso a produção, envio real,
ativação de NATS ou alteração de código/configuração foi feito nesta revisão.

### Organização e correções

- [Índice do fork](../README.md) separa uso da API, manutenção, homologação e
  evidências históricas. A wiki mantém os guias sem prometer cobertura de 100%.
- [Referência de rotas](../wiki/referencia/api-reference.md) conferida com
  [routes.go](../../pkg/routes/routes.go): 85 combinações de método/caminho nos
  grupos de negócio, incluindo status, carrossel, configurações avançadas,
  `markplayed`, configurações de grupo e resultados de enquetes. Esse número
  exclui saúde, interfaces, assets, WebSocket e passkey.
- README corrigido para os caminhos efetivos de QR, envio, status e exclusão.
  Diferenciadas chave administrativa, token da instância e autenticação de WebSocket.
- Links locais quebrados corrigidos, referências antigas do repositório atualizadas,
  requisitos Go alinhados a `go.mod`, `make build-local` substituído por `make build`
  e caminho da extensão passkey corrigido.
- Homologação F-028 vinculada ao cenário e à release testados. Removidas garantias
  gerais de compatibilidade Android/iOS/Web e regras de mídia/card incompatíveis
  com o validador atual.
- NATS descrito como Core NATS sem persistência/replay no producer; F-029 identificada
  como publicada na 0.7.3-cesar.4. O webhook não possui timeout HTTP explícito no
  producer atual, portanto a documentação não o anuncia como configurável.

### Lacunas e próximos passos

| Prioridade | Lacuna e evidência | Melhoria necessária |
|---|---|---|
| Alta | Exemplos de payload/resposta dos guias não foram todos confrontados campo a campo com handlers e DTOs; a conferência integral desta revisão cobre método/caminho dos grupos de negócio | Revisar exemplos por domínio e comparar com Swagger/handlers, sem presumir envelope de resposta uniforme |
| Alta — tratada localmente em F-033 | Na revisão original, `pkg/events/webhook/webhook_producer.go` usava `http.Client{}` sem timeout explícito | [Correção de timeout/cancelamento](WEBHOOK-DELIVERY.md), ainda sem publicação/implantação; não implica entrega garantida |
| Alta | Registro de homologação não demonstra entrega de `BUTTON_CLICK` a broker e consumidor externos | Em tarefa autorizada, conectar consumidor antes dos cliques e correlacionar IDs, sem expor tokens |
| Média | Guias de instalação/deploy incluem exemplos alternativos com porta 4000 e topologias diferentes do Compose raiz | Harmonizar os roteiros com uma topologia explicitamente escolhida e validá-los em ambiente descartável; os exemplos antigos não representam o default |
| Média | Rotas como configurações avançadas, resultados de enquetes e status constam na referência, mas faltam guias detalhados consistentes | Acrescentar payloads, respostas, erros e limites a partir dos respectivos handlers |
| Média | `routes.go` ainda contém comentários `TODO: not working` em operações de chat e `/group/myall` | Verificar funcionamento em tarefa própria; presença de rota não equivale a homologação, e comentário não prova falha atual |
| Média | Homologação interativa não identifica aparelho/SO/versão do cliente nem cobre todas as combinações | Registrar matriz por cliente, mídia, grupos e tipo de botão em testes reais autorizados |
| Baixa | Há contagens e descrições duplicadas entre guias, com risco de divergência futura | Centralizar a lista de rotas na referência e considerar verificação automática de links/rotas em tarefa própria |

### Validação e limites

- Comparação estática das rotas dos grupos de `routes.go` com a referência.
- Conferência de destinos de links Markdown locais e das âncoras adicionadas.
- Revisão do diff e `git diff --check`.
- Mudanças somente em Markdown; testes Go e geração Swagger não são necessários
  conforme [AGENTS.md](../../AGENTS.md). Não foram executadas novas homologações
  de WhatsApp, testes de instalação ou verificações de produção.

Este registro não declara todos os guias auditados integralmente nem todos os
recursos homologados. Ele delimita as correções feitas e o trabalho ainda necessário.
