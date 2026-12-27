# Retenção do Evolution Go com systemd

A [rotina do fork](../../scripts/maintenance/evolution-go-cleanup) opera no host
Linux com Python 3.11 ou superior, Docker e Compose do projeto `evolution-go`.
É independente da imagem e da publicação no GHCR. Consulte a [implantação](DEPLOY.md)
e a [ficha F-042](patches/F-042.md).

## Contrato da implantação

Use um diretório privado de root por atualização, no padrão
`/root/maintenance/evolution-go-X.Y.Z-cesar.N-AAAAMMDD`. A versão é ordenada
numericamente e a data desempata. Preserve os arquivos abaixo. A rotina consome
as evidências produzidas pela implantação e não cria backups nem restaura bancos.

1. Grave `baseline.json` como mapa do UUID de cada instância para dois booleanos
   de conexão e login. Guarde os registros apenas no servidor.
2. Em `backup/`, grave `config.tar.gz` com `.env`, `docker-compose.yml`,
   `docker/examples/init-db.sql` e `_data`. Inclua `previous` com a referência
   por digest, `oldid`, `previous-image.tar.gz` do Docker, `globals.sql`,
   `evogo_auth.dump` e `evogo_users.dump`. Gere `SHA256SUMS` desses sete arquivos
   com nomes relativos e dois espaços após cada hash.
3. Restaure em ambiente isolado. Registre `auth-stats` com contagens de dispositivos
   e sessões em linhas separadas, `user-stats` com total e conectadas separados
   por barra vertical e `restored-status` com uma linha por UUID seguida de
   `|t` ou `|f`. Crie `restore-ok` somente após conferir a restauração.
4. Na raiz da atualização mantenha `publication-ok`, `pulls-ok`, `smoke-ok`,
   `digest`, `new-id` e `started` em ISO 8601 com fuso. Após sucesso, grave
   `deployed` e gere `after.sha256` sobre `tag` (referência por digest),
   `index.json`, `revision`, `binary.sha256`, `verified-config.tar.gz`,
   `verified-bin.log` e `vX.Y.Z-cesar.N.json`. O arquivo de configuração
   verificada deve corresponder ao Compose e ao ambiente em `/root/evolution-go`.

## Instalação e conferência

Execute os testes sem privilégios na raiz do checkout Linux. Eles usam
arquivos temporários e substituem as chamadas externas.

```sh
python3 -I scripts/maintenance/test_cleanup.py -v
```

No host de implantação autorizado, revise primeiro as unidades e eventuais
sobreposições com `systemctl cat`. As [unidades](../../scripts/maintenance/systemd/)
já incluem os ajustes de permissões e comandos antes aplicados por drop-ins.
Confira a simulação antes de habilitar os timers. Comandos como root a partir da raiz do checkout:

```sh
install -m 0700 scripts/maintenance/evolution-go-cleanup /usr/local/sbin/
install -m 0644 scripts/maintenance/systemd/evolution-go-* /etc/systemd/system/
systemctl daemon-reload
/usr/local/sbin/evolution-go-cleanup
systemctl enable --now evolution-go-post-update.timer evolution-go-cleanup.timer
systemctl list-timers 'evolution-go-*'
journalctl -u evolution-go-post-update.service -u evolution-go-cleanup.service -n 30
```

O timer pós-atualização verifica a cada dois minutos e aguarda pelo menos
cinco minutos após o manifesto final e a inicialização do container. Confere
a saúde da aplicação e do PostgreSQL, imagem, configuração, hashes, arquivo
de rollback e estados individuais via API local. Remove somente backups
anteriores reconhecidos, imagens antigas do fork sem containers associados
e saídas de laboratório e compilação selecionadas em `candidates`. Preserva
o último backup, relatórios e ferramentas de verificação. O diretório legado
fica fora do escopo. O timer diário roda às 04h15 de Brasília e trata apenas
logs rotacionados ou de instâncias removidas, com mais de 30 dias e sem uso.

## Diagnóstico e pausa

- `pending_or_incomplete_deployment` indica espera ou evidência ausente.
  `already_checked` indica validação já registrada. Uma simulação sem argumentos
  repete a conferência completa. Somente `--apply` permite exclusão.
- Em falha, confira datas, integridade, permissões, arquivos abertos, montagens,
  sessões e a versão ativa. Um diretório de tentativa incompleta pode bloquear
  a retenção até revisão. Não fabrique marcadores nem altere os hashes para liberar a rotina.
- Antes de restaurar, suspenda novas execuções com `systemctl stop evolution-go-post-update.timer`
  e aguarde o término do serviço. A rotina repete a verificação de arquivos abertos
  e montagens antes de cada exclusão, mas não bloqueia novos leitores de forma atômica.
  Corrija a causa, simule novamente e reative com `systemctl start evolution-go-post-update.timer`.
  Para reversão da aplicação, siga [DEPLOY.md](DEPLOY.md).
