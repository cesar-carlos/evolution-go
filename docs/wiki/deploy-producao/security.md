# Segurança da implantação

Esta página descreve pontos de revisão do [Compose da raiz](../../../docker-compose.yml),
do [Dockerfile](../../../Dockerfile) e da API. Aplique as medidas de rede e acesso
de acordo com a sua infraestrutura.

## Antes de publicar a porta

- O Compose mapeia a porta HTTP da API no host. O PostgreSQL fica na rede
  interna. Confira as portas efetivamente publicadas em `docker compose ps`.
- A aplicação inicia um servidor HTTP. Para acesso externo, termine TLS no
  proxy da instalação e restrinja o acesso direto à porta da aplicação.
- Confira o acesso a `/manager`, `/sender`, `/swagger`, `/license/*` e
  `/server/ok`. Essas rotas não seguem todas a autenticação das operações REST.
- Preserve o header `apikey` e o upgrade de WebSocket quando usar `/ws` ou
  `/sender/ws`. Oculte parâmetros de consulta em logs. O [WebSocket de eventos](../recursos-avancados/events-system.md#websocket)
  recebe a chave global na URL.
- Se usar [passkey](../guias-api/passkey-pairing.md), confirme que o navegador
  da extensão alcança a base configurada em `PASSKEY_PUBLIC_URL`.

## Credenciais e dados

| Recurso | O que conferir |
|---|---|
| Chave administrativa | Substitua o exemplo de `GLOBAL_API_KEY`. Restrinja operações administrativas aos responsáveis pela instalação |
| Instâncias | Gere um token próprio por conta. Trate QR, códigos de pareamento e tokens temporários como segredos |
| Ambiente | Use `docker compose config --quiet` para validar sem imprimir valores. O [carregador](../../../pkg/config/config.go) lê as variáveis diretamente. Para usar arquivos de secrets, a infraestrutura precisa injetar seus valores no processo |
| Logs | Revise acesso e retenção de arquivos locais, saída do Docker e proxy. Remova credenciais, URLs de mídia, identificadores e conteúdo de mensagens antes de compartilhar |
| Backups | Proteja bancos, volumes e arquivos de sessão e valide a restauração em ambiente isolado |

Ao trocar a chave global, atualize os clientes administrativos e o WebSocket
de eventos. A [autenticação por instância](../conceitos-core/authentication.md)
usa outro segredo. Confira as integrações afetadas antes de revogar acessos.

## Destinos e mídia

- Comece com as integrações opcionais desativadas, como na
  [instalação mínima](../fundamentos/installation.md). O `.env.example` inclui
  destinos ilustrativos que devem ser substituídos ou removidos.
- Eventos podem carregar `instanceToken`. Restrinja receptores HTTP, filas,
  subjects e consumidores às instâncias autorizadas.
- Confira a [política do bucket](../recursos-avancados/media-storage.md#antes-de-ativar)
  antes de ativar ou atualizar o MinIO. Remova permissões públicas indevidas
  que uma versão anterior da API possa ter concedido.
- Mantenha `LINK_PREVIEW_ALLOW_PRIVATE=false` para as prévias de links.

## Atualizações e incidentes

Registre a imagem e o digest implantados. Consulte [atualização e reversão](docker-deployment.md#atualizar-ou-reverter)
antes de trocar a imagem. Se houver exposição de credenciais, restrinja o acesso
afetado, substitua os segredos expostos e revise os registros de atividade.
Para relatar vulnerabilidades, use o canal privado
[suporte@evofoundation.com.br](mailto:suporte@evofoundation.com.br).
