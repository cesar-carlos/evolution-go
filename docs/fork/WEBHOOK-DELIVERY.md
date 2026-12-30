# Entrega e encerramento do webhook — F-033

Correção integrada pelo PR #32 e publicada na release `0.7.3-cesar.7`.
[Publicação e implantação verificadas em 2026-11-29](releases/v0.7.3-cesar.7.json);
a entrega a consumidores reais de webhook ainda não foi homologada.
Preserva o POST JSON, payloads, nomes de eventos e os destinos global/por instância
recebidos pelo producer. O filtro de eventos e a condição de despacho do service
não mudam: esta correção não habilita destinos nem muda assinaturas de instâncias.

O modo padrão usa memória. A [fila opcional](#fila-persistente-opcional)
altera a retenção de eventos admitidos e os intervalos de nova tentativa.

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
- Esses limites descrevem o modo em memória.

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

No modo em memória não há persistência, outbox ou garantia de entrega após reinício. O limite é global,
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

## Fila persistente opcional

[F-044](patches/F-044.md) protege eventos já admitidos durante reinícios e
indisponibilidade temporária do receptor. O padrão `WEBHOOK_DURABLE_QUEUE=false`
preserva o envio em memória, sem criar tabelas ou workers adicionais.
Apenas o valor literal `true` ativa a fila. Eventos de QR e passkey continuam
em memória porque expiram rapidamente. Assinaturas, filtro por instância e
formato do POST continuam iguais.

### Ativação

1. Faça backup do PostgreSQL de usuários. Confirme `CLIENT_NAME`, o destino
   da instância e, se usado, o `WEBHOOK_URL` global. Use URLs HTTPS finais
   autorizadas. Entregas persistidas recusam redirecionamentos.
2. Gere em um gerenciador de segredos uma chave independente de 32 bytes
   aleatórios em Base64 padrão. Configure `WEBHOOK_QUEUE_KEY` por injeção
   segura. Mantenha cópia protegida separada do banco e use a mesma chave
   e configuração nas réplicas do mesmo escopo. Não reutilize a chave da API.
3. Ative `WEBHOOK_DURABLE_QUEUE=true` e reinicie. O processo cria
   `evo_webhook_scopes` e `evo_webhook_jobs` em `POSTGRES_USERS_DB`,
   com referência a `instances.id`. Garanta permissão para tabelas, índices
   e sequência. Uma chave ausente, inválida ou diferente da registrada, ou
   uma falha de inicialização da fila, interrompe o início da aplicação.
4. Confira a fila sem selecionar corpos, tokens ou URLs.

```sql
SELECT scope, count(*) AS pendentes, min(ready_at) AS proxima_tentativa,
       count(*) FILTER (WHERE expires_at <= now()) AS expiradas
FROM evo_webhook_jobs GROUP BY scope;
```

### Garantias e limites

- A fila usa o banco de usuários mesmo se a autenticação usar SQLite.
  O corpo contém dados privados e fica criptografado com AES-256-GCM.
  Os metadados de roteamento, datas e tentativas ficam visíveis no banco.
  O destino é lido da configuração na reserva. Mudanças de token, cliente,
  assinatura ou webhook da instância invalidam entregas pendentes quando
  detectadas. Uma mudança da URL global invalida a parte global.
  A exclusão da instância remove suas pendências. Um POST em andamento
  pode terminar no destino já selecionado.
- Uma transação admite os destinos juntos. Cada destino ocupa uma vaga.
  Limites por escopo de `CLIENT_NAME` de 10 mil entregas e 512 MiB de
  corpos cifrados. Cada evento aceita até 8 MiB de JSON, incluindo mídia.
  Há até 64 admissões ou entregas em memória concorrentes por processo.
  Erro, saturação ou excesso de tamanho impedem a admissão. Confira os
  erros do dispatcher. Uma interrupção antes do commit pode perder eventos.
  O resultado do commit pode ficar incerto se a conexão cair.
- Quatro workers por processo reservam cada tentativa por um minuto.
  O POST tem prazo de 10 s. Falhas transitórias aguardam 30 s, 60 s,
  120 s e assim por diante, até uma hora entre tentativas. Limite de
  16 reservas e validade de 24 h. A próxima reserva remove eventos
  expirados sem envio. Erros permanentes, entregas confirmadas e a última
  tentativa concluída removem a linha. Não há fila de descarte.
- Um encerramento interrompe as entregas. Após uma queda, a reserva vencida
  permite retomada. O receptor pode ter aceitado o POST antes da confirmação
  no banco. Deduplicar no consumidor e tolerar mudança de ordem.
  O backup restaurado também pode conter eventos já entregues.

### Reversão e recuperação

Para desligar, aguarde o esvaziamento ou aceite a suspensão das pendências.
Desative a opção e reinicie. As tabelas ficam preservadas. Ao reativar,
use o mesmo escopo e a chave original. Enquanto a fila estiver desativada
não há expurgo automático. Para trocar a chave, primeiro esvazie o escopo,
pare todas as réplicas e faça backup. Remova somente a linha do escopo
em `evo_webhook_scopes` depois de confirmar que não há pendências.
Reinicie todas as réplicas com a nova chave. Preserve a anterior para backups.

### Regressão local

`WEBHOOK_TEST_POSTGRES_DSN` deve apontar para PostgreSQL de testes descartável
em formato `postgres://`. O teste cria e remove seu próprio schema.
Execute `go test -race ./pkg/events/webhook -run Durable`. Sem essa variável,
os casos de PostgreSQL são ignorados. A CI configura o banco de testes.
