# Ciclo de vida das instâncias

Uma instância tem cadastro, token e configurações próprios. O UUID identifica
esse cadastro. O JID identifica a conta WhatsApp pareada. O cliente em memória
representa a conexão atual. Uma instância pode existir antes do primeiro login.

## Escolha a operação

| Situação | Ação | Resultado esperado |
|---|---|---|
| Conta nova | Criar, conectar e [parear](../recursos-avancados/qrcode-connection.md) | Sessão vinculada à conta |
| Verificar se já pode enviar | Consultar `GET /instance/status` | `data.Connected` e `data.LoggedIn` verdadeiros |
| Pausar | `POST /instance/disconnect` | Para o cliente e preserva a sessão persistida |
| Retomar | `POST /instance/reconnect` | Tenta restabelecer o cliente |
| Encerrar o vínculo | `DELETE /instance/logout` | Exige novo pareamento para voltar a enviar |
| Remover o cadastro | `DELETE /instance/delete/:instanceId` com chave global | Exclui a instância |

Uma parada manual não dispara reconexão automática. Em falha transitória com
sessão válida, o serviço tenta reconectar até cinco vezes, com intervalos de
1, 2, 4, 8 e 16 segundos e variação de até 20%. Após o limite ou a expiração
do pareamento, solicite conexão explicitamente. Consulte a
[política de sessões](../../fork/MAINTENANCE.md#sessões-e-parada-de-instâncias).

## Operar várias contas

Guarde o UUID e o token associados à conta correta. Separe também as assinaturas,
os destinos de eventos e as configurações. Consulte a
[API de instâncias](../guias-api/api-instances.md) e os [bancos de sessão](database.md).
A saúde geral em `/server/ok` não indica quantas contas estão conectadas.
