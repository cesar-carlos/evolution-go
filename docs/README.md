# Documentação do fork Evolution GO

Este é o ponto de entrada da documentação mantida no fork cesar-carlos.
A versão do código está em [VERSION](../VERSION); a versão instalada em um
servidor depende da implantação. Uma release publicada não comprova atualização
de produção nem homologação de todos os recursos.

## Ajustar uma implementação

Comece por [AGENTS.md](../AGENTS.md) e busque o termo no
[índice de implementações](fork/PATCHES.md). A ficha de cada correção reúne
a decisão, os limites e a condição de retirada. O índice aponta para o código,
uma verificação e o guia relacionado. Para um ajuste no timeout do webhook,
por exemplo, consulte [F-033](fork/patches/F-033.md) e
[entrega HTTP](fork/WEBHOOK-DELIVERY.md). Consulte o histórico apenas se
precisar reconstituir a publicação ou comparar bases.

## Escolha pelo objetivo

| Objetivo | Documento |
|---|---|
| Instalar e testar | [Docker Compose](wiki/fundamentos/installation.md), [configuração](wiki/fundamentos/configuration.md) e [primeiro envio](wiki/fundamentos/quickstart.md) |
| Integrar a aplicação | [Guias por domínio](wiki/README.md), [autenticação](wiki/conceitos-core/authentication.md) e [erros HTTP](wiki/referencia/error-codes.md) |
| Operar e diagnosticar | [Variáveis](wiki/referencia/environment-variables.md), [bancos](wiki/conceitos-core/database.md), [imagens e volumes](wiki/deploy-producao/docker-deployment.md) e [diagnóstico](wiki/desenvolvimento/debugging.md) |
| Desenvolver localmente | [Ambiente Go](wiki/desenvolvimento/development-guide.md), [comandos](../COMMANDS.md) e [contribuição](wiki/desenvolvimento/contributing.md) |
| Consultar método, rota e autenticação | [Referência da API](wiki/referencia/api-reference.md) |
| Enviar botões, listas e carrossel | [Guia interativo](wiki/guias-api/api-interactive.md) |
| Saber o que foi testado no celular | [Compatibilidade e homologação](fork/INTERACTIVE-COMPATIBILITY.md) |
| Configurar eventos e consumidores | [Sistema de eventos](wiki/recursos-avancados/events-system.md), [webhook](fork/WEBHOOK-DELIVERY.md) e [NATS](fork/NATS-DELIVERY.md) |
| Usar a interface de atendimento | [Sender](fork/SENDER.md) |
| Parear contas que exigem passkey | [Passkey](wiki/guias-api/passkey-pairing.md) |
| Investigar quedas ou 401 | [Reconexões](fork/SESSIONS.md#diagnóstico-de-reconexões), [credenciais e 401 no ERP](fork/LOGS.md#diagnóstico-de-401-no-erp) |
| Manter ou atualizar o fork | [Política](fork/MAINTENANCE.md), [sincronização](fork/UPSTREAM.md) e [migração 0.7.3](fork/UPGRADE-0.7.3.md) |
| Publicar, implantar ou reverter | [Release e GHCR](fork/PUBLISH.md) e [backup, homologação e reversão](fork/DEPLOY.md) |
| Conferir releases e evidências | [Histórico por versão](fork/HISTORY.md), [registros de releases](fork/releases/) e [histórico de implantação](fork/deployments/) |
| Conhecer lacunas documentais | [Revisão e melhorias](fork/DOCUMENTATION-REVIEW.md) |

## Configuração e fontes de verdade

- As [rotas](../pkg/routes/routes.go) e os handlers definem o contrato implementado. O Swagger é gerado a
  partir das anotações; consulte `/swagger/index.html` na sua instalação.
- [`.env.example`](../.env.example) usa `SERVER_PORT=8080`. O
  [Compose raiz](../docker-compose.yml) usa 8081 quando essa variável não está
  definida ou está vazia. Ajuste a URL à porta publicada.
- Requisitos de Go e dependências: [go.mod](../go.mod). Regras de alteração e
  validação: [AGENTS.md](../AGENTS.md). Não confunda versão da wiki com versão do código.
- Operações administrativas usam `GLOBAL_API_KEY`; operações de uma instância
  usam seu token no header `apikey`. WebSocket e passkey têm regras próprias.
- A integração deste projeto usa whatsmeow. Não há integração implementada com
  a WhatsApp Cloud API da Meta nem gestão de templates oficiais neste fork.

## Como interpretar os resultados

**Implementado** significa que o contrato existe no código. **Teste automatizado**
verifica os cenários da suíte. **Homologação** registra um teste real delimitado por
release, cliente e cenário. **Entrega ao consumidor** requer evidência própria,
além de a API receber a resposta do WhatsApp.

A F-028 registra lista com uma opção, carrossel com dois cards e três respostas
recebidas no celular em 2026-11-18, na 0.7.3-cesar.3. O aparelho/SO/versão do
cliente não foram informados. Não extrapole esse resultado para todos os clientes,
tipos de botões, grupos ou consumidores NATS/webhook.

Os arquivos de releases e implantação são evidências históricas. Preserve-os;
novas validações devem registrar data, versão e escopo, sem reescrever resultados
anteriores como se fossem verificações atuais de produção.
