# Como usar a API

Use a [referência de rotas](../referencia/api-reference.md) para localizar o
método e o caminho e o [primeiro envio](../fundamentos/quickstart.md) para
executar uma sequência completa. O [Swagger local](http://localhost:8080/swagger/index.html)
apresenta os esquemas gerados a partir das anotações.

## Preparar uma chamada

1. Defina a URL base. Os exemplos usam `http://localhost:8080`.
2. Substitua segmentos como `:instanceId` pelo UUID real, sem os dois-pontos.
3. Para as rotas de negócio, envie `apikey` com a [credencial da operação](../conceitos-core/authentication.md).
4. Envie `Content-Type: application/json` com um objeto nos exemplos JSON.
   Para upload com `curl -F`, deixe o curl gerar o cabeçalho multipart.

```bash
curl -i "$BASE_URL/instance/status" -H "apikey: $INSTANCE_TOKEN"
```

## Interpretar respostas

| Operação | Onde ler o resultado |
|---|---|
| Criar uma instância | `data.id` e `data.token`. Proteja a resposta |
| Consultar sessão | `data.Connected` e `data.LoggedIn` |
| Enviar texto | `data.Info.ID` identifica a mensagem |
| Consultar configurações avançadas | Objeto diretamente na raiz |
| Alterar configurações avançadas | Objeto atualizado em `settings` |
| Consultar votos | `totalVotes`, `optionCounts` e demais campos na raiz |

Trate a capitalização dos nomes como parte do contrato. Em caso de falha,
consulte [erros HTTP](../referencia/error-codes.md). Para acompanhar respostas
e recibos, configure os [eventos](../recursos-avancados/events-system.md).

## Identificadores

Um número de telefone pode ser enviado como string com DDI, DDD e número,
por exemplo `"5511999999999"`. Quando já tiver um JID da sessão, preserve o
sufixo apropriado, como `@s.whatsapp.net`, `@lid` ou `@g.us`. Os campos variam
por operação. Uma lista de participantes usa um array, e o envio de texto
recebe um destino em `number`.
