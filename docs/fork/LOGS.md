# Tratamento dos logs antigos e das credenciais

A correção de [F-008](patches/F-008.md) na 0.7.3-cesar.11 filtra mensagens antigas conhecidas na consulta
administrativa. Os arquivos existentes, rotações, cópias externas e
backups conservam os dados originais. Trate os tokens que apareceram em
logs como expostos. Planeje a intervenção em janela aprovada.

1. Restrinja o acesso aos arquivos, históricos de container, proxies,
   coletores, exportações e backups. Identifique instâncias e períodos
   afetados sem reproduzir tokens, QR, URLs de pareamento ou mensagens.
   Preserve a evidência necessária conforme a política de retenção.
2. Após instalar a correção, verifique com dados fictícios a gravação e
   a consulta de logs. Revise a configuração dos proxies para ocultar
   também os caminhos de cerimônia e parâmetros de autenticação.
3. Inventarie consumidores de cada token, incluindo ERP, webhooks, integrações
   e clientes WebSocket. Combine a substituição por instância, em canal
   seguro, com invalidação de cache e atualização coordenada dos clientes.
   Valide que o token antigo é recusado, o novo funciona e as sessões e
   assinaturas permanecem corretas. Nunca exclua a sessão para rotacionar
   uma credencial. Este guia não executa a rotação.
4. Após autorização, sanitize ou descarte os registros afetados conforme
   as obrigações de auditoria. Inclua arquivos compactados e réplicas.
   Proteja o último backup validado e evite reativar tokens antigos numa
   restauração. Registre apenas datas, escopo e resultados.

## Diagnóstico de 401 no ERP

Confira a [autenticação da rota](../wiki/conceitos-core/authentication.md).
Uma listagem administrativa bem-sucedida não valida a chave de envio.
Teste o token da instância com [uma consulta de status](../wiki/desenvolvimento/debugging.md#isolar-uma-instância)
sem enviar mensagens. Confira também se o proxy encaminha `apikey`.

O [middleware](../../pkg/middleware/auth_middleware.go) pode devolver 401
antes de identificar a instância. Correlacione horário, rota e cadastro do
cliente no ERP. IP compartilhado e coincidência de horário são indícios.
O logout remoto do WhatsApp tratado em [F-021](patches/F-021.md) é outro caso.

## Eventos sem webhook

Em [F-037](patches/F-037.md), procure `WEBHOOK SKIPPED` no log da instância.
O registro indica uma decisão anterior à publicação. Não mede falhas HTTP
do destino nem inclui todos os filtros que retornam antes dessa decisão.

| Nível | Evento | Motivo |
|---|---|---|
| DEBUG | AppState / AppStateSyncComplete | internal_state / sync_complete |
| DEBUG | MarkChatAsRead | chat_read_sync |
| DEBUG | OfflineSyncPreview | offline_sync_preview |
| DEBUG | IdentityChange | internal_identity |
| DEBUG | BusinessName | internal_business_name |
| DEBUG | Message / UndecryptableMessage de status pessoal | personal_status |
| DEBUG | Connected / PushNameSetting | missing_push_name |
| WARN | UndecryptableMessage fora dos caminhos de reconexão e view_once | undecryptable |
| WARN | Tipo sem tratamento | unhandled |

O campo `process_total` conta ocorrências desde o início do processo, somando
as instâncias. Há um contador por tipo listado, um compartilhado para tipos
sem tratamento e outro para `UserAbout ignored reason=nil_content` em DEBUG.
Esse último indica recado sem conteúdo interpretável. Não apaga o recado
nem gera evento. A prévia da fila offline não gera webhook. O evento
`OfflineSyncCompleted` continua indicando o fim da sincronização.

### Rejeição de chamada

Em `0.7.3-cesar.22`, `WEBHOOK SKIPPED event=CallReject reason=unhandled`
indicava que o evento ficou fora do despacho. Esse aviso por si só não
comprova uma requisição a `/call/reject` nem uma falha HTTP. Com
[F-046](patches/F-046.md), confira os [filtros de chamada](../wiki/recursos-avancados/events-system.md#rejeição-de-chamada)
e o resultado no canal configurado. `UnknownCallEvent` continua em WARN.

### Leitura da conversa em outro dispositivo

`MarkChatAsRead` sincroniza a marcação da conversa inteira como lida ou
não lida, inclusive durante uma sincronização completa. O diagnóstico
`chat_read_sync` tem contador próprio e omite o identificador da conversa
e o conteúdo da ação. Essa marcação interna não gera webhook.

Até a versão `0.7.3-cesar.21`, o mesmo evento aparecia em WARN com
`reason=unhandled`. Esse aviso isolado não indica falha de entrega. Para
conferir a leitura de mensagens individuais, procure o evento `Receipt`
com estado `Read` ou `ReadSelf`.

### Chave ausente em status pessoal

Desde 0.7.3-cesar.16, `Personal status unavailable reason=missing_sender_key`
registra em DEBUG uma tentativa de leitura sem a chave do remetente ou sem
o estado da chave solicitada em `status@broadcast`. O contador é independente
do filtro `personal_status`. Uma mesma tentativa pode passar pelos dois.
Ele conta tentativas, sem indicar se uma entrega posterior teve sucesso.
O WhatsMeow mantém a recuperação normal. Para um erro de sessão, consulte
[descriptografia por instância](#descriptografia-por-instância).

## Notificação pq_count

Desde a versão 0.7.3-cesar.14, o WhatsMeow registra em DEBUG a notificação
do servidor que contém apenas `<pq_count/>` vazio. O registro omite o
identificador e o conteúdo da notificação. Se houver também um elemento
`count`, a biblioteca continua verificando seu valor. Uma contagem inválida
continua gerando WARN. Consulte a [ficha F-039](patches/F-039.md).

## Identidade do remetente

Desde 0.7.3-cesar.18, ao receber uma mensagem com pré-chave e detectar
uma identidade diferente da armazenada, o WhatsMeow informa o resultado
da recuperação automática quando ela está habilitada.

- INFO `Sender identity changed: prekey decryption succeeded on retry` indica
  que a nova tentativa de descriptografia passou. A identidade do contato
  não foi verificada por um canal independente. A entrega do webhook é outra etapa.
- WARN `Sender identity changed: prekey recovery failed` indica falha. Verifique
  os erros do armazenamento e da descriptografia na mesma janela. Preserve
  a sessão e evite apagar chaves durante o diagnóstico.

Esses dois registros omitem o identificador do remetente e o conteúdo.
O envio mantém o diagnóstico anterior. Consulte a [ficha F-040](patches/F-040.md).

## Descriptografia por instância

Com [F-047](patches/F-047.md), procure `Session decryption` no log da
instância. O campo `scope` distingue `personal_status`, `newsletter`,
`direct`, `group` e `broadcast`. Cada resultado descreve a leitura de um
elemento recebido. A entrega do evento ao consumidor exige verificação própria.

| Registro | Interpretação |
|---|---|
| `result=recovered reason=previous_session` | A sessão anterior funcionou. DEBUG em status pessoal e INFO nos demais casos. |
| WARN `result=failed` | A tentativa falhou. Verifique recorrência por instância, escopo e motivo, inclusive em status pessoal. |
| WARN `result=unknown` | O formato do diagnóstico mudou. Revise a dependência fixada. |
| DEBUG `result=pending` no processo, com `DEBUG_ENABLED=1` | Etapa intermediária da libsignal, sem identificação de cliente. Não atribua pelo horário. |

`missing_session` e `no_valid_session` indicam ausência de sessão ou de
uma sessão utilizável. `verification_failed` indica falha de verificação e
`recovery_failed` indica que a tentativa com a sessão anterior não terminou
com sucesso. Preserve sessões e chaves. Uma tentativa falha pode ser seguida
de reenvio. Os registros antigos sem instância continuam sem atribuição segura.

## Chave ausente em grupo

Desde 0.7.3-cesar.19, `Group message unavailable reason=missing_sender_key`
em DEBUG indica que faltou a chave do remetente ou o estado necessário
para ler aquela mensagem. Confira o desfecho no log da instância.

- `reason=ignored_group` indica que o Evolution Go dispensou o pedido ao
  celular. Até a versão `0.7.3-cesar.26`, o WhatsMeow ainda podia solicitar
  reenvio ao remetente. Com o [filtro de F-041](patches/F-041.md#grupos-ignorados),
  procure também `Group retry receipt` em DEBUG com `result=skipped attempt=0`
  e `prekey_failed=false`. O pedido nativo foi dispensado antes da primeira
  tentativa. Esse resultado não indica erro nem recuperação da mensagem.
- `Group recovery waiting for sender retry` aguarda o reenvio nativo.
- `Group message recovered` em INFO identifica a primeira cópia legível
  com `source=sender` ou `source=primary_device`. Verifique a entrega do
  webhook separadamente.
- WARN indica falha de solicitação, limite, ausência de dispositivo ou
  falta de resposta no prazo. O aviso de tentativa exclusivamente nativa
  identifica mensagens fora dos critérios da [recuperação](patches/F-041.md).

Com a revisão de [F-041](patches/F-041.md#observação-do-reenvio-nativo-em-30122026),
`native retry only` inclui o motivo do bloqueio do pedido ao celular.
Na versão `0.7.3-cesar.24`, em `reason=unavailable` ou `reason=too_old` (mais de 14 dias),
`observation=started` abre uma janela de 35 segundos. `result=readable`
confirma uma cópia legível. `result=not_observed` indica apenas que nenhuma
cópia foi observada nesse período. O recebimento posterior continua possível.
`observation=skipped` identifica exclusões como edição ou visualização única.
`observation=capacity` indica que os oito observadores já estavam ocupados.

A revisão de 31/12/2026 também observa `reason=hidden` quando o modo
recebido é exatamente `hide` e as demais restrições permitem. Modos
desconhecidos geram `reason=unknown_mode observation=skipped`. Visualização
única e indisponibilidade especial têm prioridade sobre o modo. Nenhum
desses casos dispara pedido ao celular. Antes dessa revisão, `hidden`
também incluía valores desconhecidos.

### Diagnóstico após a versão 0.7.3-cesar.25

1. Consulte o log da instância. Em `Group retry receipt`, a causa
   `missing_sender_key` indica que faltou a chave do remetente.
   `missing_key_state` indica que faltou o estado da chave solicitada.
   O pedido pode parar no processamento do evento (`handler_failed`), na
   preparação da identidade (`identity_failed`), no envio (`send_failed`)
   ou no limite (`limit`). A tentativa vale 0 antes da contagem, 1 a 4 nos
   pedidos e 5 ao atingir o limite. Mesmo com `prekey_failed=true`, a
   biblioteca pode enviar o pedido. `submitted` confirma só o envio local.
2. Em `Group recovery`, `window=35s observation=continued` é uma etapa
   intermediária. Para `hidden`, `unavailable` e `too_old` elegíveis, a
   observação passiva pode durar até cinco minutos desde a primeira falha.
   `observation=capacity` indica limite de espaço. `observation=expired`
   indica que o prazo acabou sem identificar cópia legível. Uma cópia ainda
   pode chegar depois. Nenhum desses registros comprova perda definitiva.
3. Em `Group message recovered`, procure `result=readable` no modo nativo.
   `timing=early` indica leitura antes de 35 segundos. `timing=late` cobre o
   intervalo de 35 segundos até antes dos cinco minutos. Verifique o webhook
   separadamente. Horários próximos, por si só, não vinculam um recibo a
   uma mensagem quando há falhas simultâneas.
4. Em `Group key failure`, compare `group_ref` e `sender_ref` na mesma
   sessão. O segundo identificador vale só dentro daquele grupo. Os campos
   `group_events` e `sender_events` contam ocorrências em janelas de cinco
   minutos, inclusive falhas repetidas da mesma mensagem. Podem reiniciar por
   limite de memória. As referências mudam ao recriar o cliente.

Preserve a sessão e as chaves existentes. A cópia do celular não reconstitui
a chave ausente e não garante a recuperação de outras mensagens.

## Reenvio para dispositivo hospedado

O erro `didn't get prekey bundle` durante um `retry receipt` indica que
faltou uma pré-chave utilizável para o dispositivo solicitado. O trecho
`response size: 1` conta os resultados recebidos. Esse número sozinho não
identifica a causa nem confirma falha de entrega ao destinatário.

Confira a revisão do WhatsMeow em uso e a [correção F-045](patches/F-045.md).
Correlacione o horário, a instância e os recibos posteriores da mesma mensagem
por aparelho. Um dispositivo vinculado pode pedir outra cópia depois da
entrega ao contato. Evite duplicar o envio pelo ERP ou apagar a sessão por
esse aviso isolado. Ao compartilhar o diagnóstico, omita identificadores,
chaves e conteúdo das mensagens.

## Canais do WhatsApp

Em [F-048](patches/F-048.md), `Newsletter skipped` registra a categoria de
`stanza`, de edição e a causa. O contador `client_total` soma as ocorrências
desde a criação do cliente. Uma publicação válida passa normalmente pelo
despacho de mensagens, inclusive quando a assinatura é `MESSAGE`.

- `missing_content` indica corpo nulo. Só a combinação com `stanza=message`
  e `edit=revoke` vai para DEBUG. A marca de revogação vem do protocolo.
- `nested_content`, `unexpected_type` e `invalid_protobuf` ficam em WARN.
  Investigue recorrência e compatibilidade do formato. Não registre o corpo
  nem assuma que seja uma exclusão ou que a publicação tenha sido entregue.
- A ausência do elemento `plaintext` e um elemento com bytes vazios são
  caminhos diferentes, preservados como antes.

## Figurinhas

[Formato e conversão](patches/F-038.md). O aviso `Sticker conversion failed`
mantém o arquivo original. Compare `bytes` com o tamanho do download.
`format` descreve o cabeçalho, sem afirmar que a imagem inteira é válida.
`extended_alpha` indica transparência sinalizada no VP8X. Uma animação
reconhecida continua em WebP. Confira o resultado do webhook separadamente.

## Progresso de AppState

Em [F-049](patches/F-049.md), consulte a mesma instância e `collection`.
Os contadores ficam em memória por cliente, limitados às cinco coleções
conhecidas. A troca do cliente reinicia os contadores.

| Registro | Interpretação e procedimento |
|---|---|
| `stored_mismatch` | O patch passou pela política de validação e foi gravado com divergência de LTHash. Acompanhe a versão. |
| `check_consistency` | Três ou mais divergências em versões consecutivas. Compare as configurações sincronizadas com o aparelho. |
| `fetch_failed` ou `apply_failed` | Falha na consulta ou no processamento. A versão é o último ponto concluído na tentativa. Verifique rede, limite remoto e gravação. |
| `review_resync` | Três ou mais falhas na mesma versão. Avalie somente a coleção afetada após eliminar falhas transitórias. |
| `check_version` | Gravação de patch sem avanço depois de uma versão conhecida. Confira repetição ou regressão. |
| `progress` | Patch normal ou snapshot concluído após alertas. Confira a versão e o estado no dispositivo. |

Uma consulta sem atualizações não é falha. A ressincronização completa
com `FetchAppState` remove a versão local antes de buscar o snapshot.
Exija evidência de inconsistência persistente, backup validado e janela
de manutenção antes de considerar essa intervenção. Não há redefinição
automática, alteração das verificações ou necessidade de excluir a sessão.
