# Introdução ao Evolution Go

O Evolution Go expõe uma API HTTP em Go e Gin para operar contas do WhatsApp
por meio da biblioteca [whatsmeow](https://github.com/tulir/whatsmeow).
Cada conta é vinculada a uma instância. A aplicação cliente envia requisições
à API e pode receber eventos de mensagens, recibos e mudanças de conexão.

## Como as peças se conectam

1. O administrador configura o servidor, ativa a licença pelo Manager e cria a instância.
2. O operador vincula o aparelho por QR, código ou passkey, conforme a conta.
3. A integração usa o token da instância para enviar mensagens e consultar dados.
4. O consumidor recebe eventos pelos canais habilitados. O armazenamento de
   mídia em MinIO/S3 é opcional.

O [Manager](http://localhost:8080/manager) administra a instalação.
O [Sender](../../fork/SENDER.md) oferece uma interface de conversa com token de
instância. Este fork usa o protocolo de dispositivos vinculados. A WhatsApp
Cloud API e os templates oficiais da Meta ficam fora dessa integração.

## Por onde começar

- Para testar uma instalação, veja [Docker Compose](installation.md) e [primeiro envio](quickstart.md).
- Para desenvolver uma integração, veja [autenticação](../conceitos-core/authentication.md)
  e [referência de rotas](../referencia/api-reference.md).
- Para alterar o projeto, consulte a [arquitetura](../conceitos-core/architecture.md)
  e o [ambiente de desenvolvimento](../desenvolvimento/development-guide.md).

Consulte o [índice do fork](../../README.md) para distinguir a versão do código,
as releases e os resultados de homologação. O projeto mantém a
[licença](../../../LICENSE), os [avisos](../../../NOTICE) e as
[regras de marca](../../../TRADEMARKS.md) originais.
