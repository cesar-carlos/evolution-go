# Revisão da documentação — 2026-11-29

Revisão local sobre a versão **0.7.3-cesar.6**, preservando as correções documentais
de homologação já presentes na árvore. Nenhum acesso a produção, envio real,
ativação de NATS ou alteração de código/configuração foi feito nesta revisão.

## Organização e correções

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

## Lacunas e próximos passos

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

## Validação e limites

- Comparação estática das rotas dos grupos de `routes.go` com a referência.
- Conferência de destinos de links Markdown locais e das âncoras adicionadas.
- Revisão do diff e `git diff --check`.
- Mudanças somente em Markdown; testes Go e geração Swagger não são necessários
  conforme [AGENTS.md](../../AGENTS.md). Não foram executadas novas homologações
  de WhatsApp, testes de instalação ou verificações de produção.

Este registro não declara todos os guias auditados integralmente nem todos os
recursos homologados. Ele delimita as correções feitas e o trabalho ainda necessário.
