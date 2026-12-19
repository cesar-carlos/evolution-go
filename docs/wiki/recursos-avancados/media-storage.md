# Mídia recebida e MinIO/S3

O [serviço WhatsApp](../../../pkg/whatsmeow/service/whatsmeow.go) pode incluir
arquivos no evento `Message`. O comportamento depende de duas opções.

| `WEBHOOK_FILES` | `MINIO_ENABLED` | Quando o download da mídia funciona |
|---|---|---|
| `false` | Qualquer | O fluxo de anexar o arquivo ao evento fica desativado |
| `true` | `false` | O conteúdo pode vir em `data.Message.base64` |
| `true` | `true` | Após upload bem-sucedido, procure `data.Message.mediaUrl` e `data.Message.mimetype` |

Se o upload falhar, o processamento pode prosseguir sem URL. Para solicitar
o arquivo pela API, veja [download de mídia](../guias-api/api-messages.md#download-de-mídia).
O envio de mídia para o WhatsApp tem [uma rota própria](../guias-api/api-messages.md#enviar-mídia).

## Antes de ativar

Use um bucket privado e dedicado. O [cliente MinIO](../../../pkg/storage/minio/media_storage.go)
usa URLs assinadas para leitura e preserva a política do bucket. A credencial
da API pode operar sem permissão para alterar essa política.

**Ao atualizar uma instalação existente, revise o acesso anônimo.** Versões
anteriores tentavam conceder `s3:GetObject` a `Principal: "*"` em todos os
objetos. Se o provedor aceitou a regra, ela continua em vigor após a atualização.
Remova concessões públicas indevidas no provedor e confirme com um objeto de
teste que a leitura sem assinatura é recusada e a URL assinada funciona.

## Configuração

O [Compose da raiz](../../../docker-compose.yml) não inclui MinIO. Provisione o
bucket antes de iniciar a API. Substitua os marcadores abaixo e informe um
endpoint acessível tanto pelo servidor quanto pelos consumidores das URLs.

```dotenv
WEBHOOK_FILES=true
MINIO_ENABLED=true
MINIO_ENDPOINT=storage.example.com
MINIO_USE_SSL=true
MINIO_BUCKET=evolution-media
MINIO_ACCESS_KEY=SUBSTITUA_PELA_CHAVE
MINIO_SECRET_KEY=SUBSTITUA_PELO_SEGREDO
```

Use host e porta sem esquema no endpoint. Se necessário, informe `MINIO_REGION`.
O carregador exige endpoint, chave, segredo e bucket quando o recurso está ativo.

## Objetos e validade

O caminho é `evolution-go-medias/<nome-do-arquivo>`. Para a mídia recebida,
o nome é formado pelo ID da mensagem e pela extensão. O cliente solicita uma
URL assinada para leitura por sete dias. A expiração da URL não apaga o objeto.

Trate a URL completa como dado sensível. O upload envia a URL no evento e
omite o endereço nos logs. Proteja os logs antigos e os registros de quem
consome o evento. Atualizar a API não revoga URLs já emitidas.

Em caso de falha, confira primeiro o endereço, a existência do bucket,
as permissões de gravação e leitura e a validade da URL. Para conferir o
evento, veja [formato do payload](events-system.md#formato-de-payload).
