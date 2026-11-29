# Entrega e encerramento do webhook — F-033

Correção integrada pelo PR #32 e publicada na release `0.7.3-cesar.7`.
[Publicação e implantação verificadas em 2026-11-29](releases/v0.7.3-cesar.7.json);
a entrega a consumidores reais de webhook ainda não foi homologada.
Preserva o POST JSON, payloads, nomes de eventos e os destinos global/por instância
recebidos pelo producer. O filtro de eventos e a condição de despacho do service
não mudam: esta correção não habilita destinos nem muda assinaturas de instâncias.

## Prazos e recursos

- Cliente HTTP reutilizado, com transporte próprio e timeout de **10 segundos**
  por tentativa, incluindo conexão, redirects, headers e leitura da resposta.
- Prazo total de **3 minutos** por destino, incluindo as esperas entre tentativas.
- Até **5 tentativas**, com espera cancelável de **30 segundos** entre elas;
  não há espera depois da última tentativa.
- Até **64 entregas simultâneas** por processo, incluindo as que aguardam retry.
  Não existe fila adicional. Se não houver capacidade para todos os destinos
  configurados daquela chamada, `Produce` retorna `ErrCapacity` sem aceitar nenhum.
  O dispatcher registra o erro; não há replay automático do evento rejeitado.
- Payload copiado antes da execução assíncrona. A resposta é descartada, lendo
  no máximo **64 KiB** para reaproveitar a conexão; o corpo é sempre fechado.
- Limites fixos no código, sem novas variáveis de ambiente.

## Tentativas e confirmação

HTTP 2xx encerra a entrega com sucesso. O corpo não é um protocolo de confirmação:
falha/timeout ao descartar o corpo após receber 2xx não repete uma entrega já aceita
pelo status HTTP. Isso não comprova processamento de negócio pelo consumidor.

Falhas de transporte, HTTP 408, 429 e 5xx podem ser repetidos enquanto houver
prazo e tentativas. Certificado TLS inválido e redirect rejeitado pelo cliente
encerram a tentativa sem retry. Demais status não-2xx encerram a entrega, incluindo 400/401/403.
URLs inválidas são rejeitadas antes de aceitar a chamada, sem expor a URL no erro.
O intervalo é fixo; não há interpretação de `Retry-After` nesta implementação.

Timeout antes de receber o status HTTP é um resultado incerto: o destinatário pode
ter processado o evento. Retries podem duplicar entregas; consumidores devem
deduplicar usando os identificadores existentes. Destinos global e da instância
iguais continuam produzindo duas entregas, como no comportamento anterior.

## Cancelamento e shutdown

Os eventos sobrevivem à requisição HTTP que os originou, mas pertencem ao ciclo
de vida do producer. `Close` bloqueia novas admissões, cancela requisições em voo
e esperas de retry, aguarda as goroutines e fecha conexões ociosas. É idempotente
e seguro em concorrência com `Produce`; novas admissões retornam `ErrClosed`.
Ao receber o sinal de shutdown, o entrypoint primeiro encerra o HTTP e as sessões,
mantendo a admissão de eventos durante essas etapas. Depois fecha webhook e NATS.
Se o encerramento das sessões exceder seu orçamento, o erro é registrado e os
producers ainda são fechados. Eventos pendentes são cancelados, não drenados.

Não há persistência, outbox ou garantia de entrega após reinício. O limite é global,
sem cotas por instância; saturação de um destino pode afetar novas admissões.
Não foi adicionada política nova de redirects ou bloqueio de redes privadas.

## Observabilidade e validação

O dispatcher registra admissão como agendamento, sem confundi-la com entrega.
O producer registra status HTTP, tentativa e possibilidade de retry no logger da
instância; não registra URL, erro HTTP bruto nem corpo da resposta, que podem
conter credenciais ou dados de mensagens.

Regressões em `pkg/events/webhook/webhook_producer_test.go` cobrem timeout antes
dos headers e durante o corpo, retries/permanência, cancelamento em request/backoff,
prazo total, capacidade, snapshot do payload, destinos e concorrência de shutdown.
São testes locais sem credenciais ou WhatsApp real. Não constituem homologação
de um endpoint de produção nem prova de consumo externo.
