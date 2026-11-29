# Documentação do fork Evolution GO

Este é o ponto de entrada da documentação mantida no fork cesar-carlos.
A versão do código está em [VERSION](../VERSION); a versão instalada em um
servidor depende da implantação. Uma release publicada não comprova atualização
de produção nem homologação de todos os recursos.

## Escolha pelo objetivo

| Objetivo | Documento |
|---|---|
| Começar a integrar | [Wiki e guias por domínio](wiki/README.md) |
| Consultar método, rota e autenticação | [Referência da API](wiki/referencia/api-reference.md) |
| Enviar botões, listas e carrossel | [Guia interativo](wiki/guias-api/api-interactive.md) |
| Saber o que foi testado no celular | [Compatibilidade e homologação](fork/INTERACTIVE-COMPATIBILITY.md) |
| Configurar eventos e consumidores | [Sistema de eventos](wiki/recursos-avancados/events-system.md), [webhook](fork/WEBHOOK-DELIVERY.md) e [NATS](fork/NATS-DELIVERY.md) |
| Usar a interface de atendimento | [Sender](fork/SENDER.md) |
| Parear contas que exigem passkey | [Passkey](wiki/guias-api/passkey-pairing.md) |
| Manter ou atualizar o fork | [Manutenção](fork/MAINTENANCE.md), [patches](fork/PATCHES.md) e [migração 0.7.3](fork/UPGRADE-0.7.3.md) |
| Conferir releases e evidências | [Registros de releases](fork/releases/) e [histórico de implantação](fork/deployments/) |
| Conhecer lacunas documentais | [Revisão e melhorias](fork/DOCUMENTATION-REVIEW.md) |

## Configuração e fontes de verdade

- As rotas e os handlers definem o contrato implementado. O Swagger é gerado a
  partir das anotações; consulte `/swagger/index.html` na sua instalação.
- [`.env.example`](../.env.example) usa `SERVER_PORT=8080`. O
  [Compose raiz](../docker-compose.yml) usa 8081 quando essa variável não está
  definida. Exemplos antigos com porta 4000 só funcionam se ela estiver configurada;
  substitua a URL pela da sua instalação.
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
