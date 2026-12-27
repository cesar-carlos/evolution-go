# Sessões e parada de instâncias

O serviço Whatsmeow é dono do registro sincronizado e dos workers de cada execução.
Consumidores usam GetClient/WaitClient; não leem nem escrevem os mapas legados dos
construtores. Uma parada manual conserva a sessão persistida e não reconecta.
Logout/exclusão tentam desautenticar o cliente conectado antes de desligar o
transporte. Exclusão bloqueia um início atrasado com o mesmo token; recriação com
novo token é permitida. Nenhuma dessas operações fecha o authDB compartilhado.

Falha transitória com sessão válida permite cinco tentativas automáticas, com
backoff de 1, 2, 4, 8 e 16 segundos e jitter de até 20%. Sucesso exige Connected,
não apenas abrir o WebSocket. Esgotamento ou expiração do QR deixam a instância
desconectada; use connect/reconnect explicitamente para tentar novamente. Consultar
QR não reinicia um pareamento expirado. Pair aguarda QR/passkey disponível sem uma
espera fixa. Uma cerimônia passkey em andamento continua protegida durante sua
janela atual de cinco minutos; pareamento real continua pendente de homologação.

No shutdown, novos inícios são bloqueados, HTTP é drenado (até 10 segundos), as
execuções e reconexões são canceladas/aguardadas e o store SQLite é fechado antes
dos bancos do entrypoint. O orçamento total é 30 segundos; encerramento incompleto
é registrado. O PostgreSQL mantém o pool configurado no entrypoint; SQLite de
sessões usa dbdata/main.db, WAL e uma conexão, separado de users.db.

Desde 0.7.3-cesar.17, um `Disconnected` de sessão pareada durante o
encerramento preserva o campo `connected` usado na próxima inicialização.
Se o encerramento interromper a gravação ou a reconexão automática, o
serviço aguarda os workers e só restaura a indicação de retomada quando
`CONNECT_ON_STARTUP` está ativo e a mesma sessão ainda tem o motivo exato
de queda do transporte. Uma parada manual, revogação, troca de dispositivo
ou exclusão impede a recuperação. Consulte `GET /instance/status` para
confirmar conexão e autenticação reais depois do reinício.

O mecanismo depende de uma parada ordenada e do banco disponível até o fim.
Ele não recupera sessões deixadas offline por versões anteriores nem atua
após encerramento forçado. Compare os estados antes e depois de cada troca.

## Diagnóstico de reconexões

Consulte o arquivo da instância em `LOG_DIRECTORY/<id>/instance.log` ou
`GET /instance/logs/{instanceId}` com autenticação administrativa. Filtre
por `reconnect` e pelo ID da instância. Compare eventos na mesma janela UTC.
O serviço grava o início, as novas tentativas e o resultado da operação.

- `trigger=disconnected` indica que o transporte caiu. O evento
  `Disconnected` não traz a causa. O prefixo `Client/<id>` na saída do
  whatsmeow permite correlacionar avisos de stream e erros de leitura do
  socket. Só registre 503 quando houver um código explícito para aquela
  conexão. EOF sozinho não determina a causa nem identifica um consumidor.
- `trigger=requested` corresponde ao pedido explícito. O gatilho legado
  `undecryptable` usa a mesma fila por instância. Nenhum deles incrementa
  o contador de quedas. Uma queda durante o pedido explícito pode iniciar
  a recuperação automática da sessão pareada.
- `attempt` começa em zero. `duration_ms` mede o tempo desde o início do
  controle de reconexão, incluindo a espera e as tentativas. O resultado
  `connected` exige o evento de autenticação para sessões existentes.
  `pairing` indica que o transporte ficou disponível para pareamento.
- `consecutive_drops` conta ciclos automáticos por instância em memória.
  A segunda queda e as seguintes geram WARN quando o intervalo desde
  a anterior é menor que dez minutos. Dez minutos sem nova queda,
  exclusão ou reinício do processo zeram a série. Tentativas do mesmo
  ciclo não contam como novas quedas.
- WARN também sinaliza `retry`, `permanent` e `session_changed`.
  Verifique revogação, substituição da conexão e a identidade da sessão
  antes de intervir. ERROR sinaliza `load_failed`, `start_failed`, `failed`
  ou `exhausted`. Confira o banco, o estado da instância e o transporte.
  `cancelled` pode acompanhar parada manual ou shutdown. Compare com
  `GET /instance/status` antes de tentar nova conexão.


Consulte [F-020](patches/F-020.md) para as regressões e [LOGS.md](LOGS.md) para o tratamento dos registros.
