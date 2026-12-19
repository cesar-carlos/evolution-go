# Dispositivos vinculados e histórico

O Evolution Go usa whatsmeow para participar da conta como dispositivo
vinculado. O primeiro vínculo é feito pelo [QR ou código](qrcode-connection.md).
Algumas contas exigem uma [etapa adicional de passkey](../guias-api/passkey-pairing.md).

## O que persiste

O cadastro da instância contém o UUID, o token da API e configurações. O
armazenamento da sessão mantém o vínculo com a conta. Preserve ambos ao
[atualizar ou restaurar a instalação](../conceitos-core/database.md).
O token da API, sozinho, não recupera um vínculo revogado no celular.

Para uma pausa temporária, desconecte a instância. Para desfazer o vínculo,
use logout. Confira as diferenças no [ciclo da sessão](../conceitos-core/instances.md).

## Solicitar histórico

1. Habilite o canal que receberá os dados e inclua `HISTORY_SYNC` nas
   assinaturas. Ao substituir `subscribe`, inclua também as categorias que deseja manter.
2. Escolha uma mensagem real da mesma conversa e preserve o JID, a direção,
   o ID e o horário originais.
3. Envie `POST /chat/history-sync` com `messageInfo` e `count` conforme o
   [exemplo de sincronização](../guias-api/api-chats.md#sincronizar-histórico).
4. Acompanhe o evento `HistorySync` no [canal configurado](events-system.md).
   A resposta HTTP confirma a solicitação. A quantidade de mensagens disponíveis
   depende da sessão e do WhatsApp.

O [serviço de chat](../../../pkg/chat/service/chat_service.go) envia a solicitação
ao dispositivo pareado. A operação é independente da consulta local por
[ID de mensagem](../guias-api/api-messages.md#status-da-mensagem).
