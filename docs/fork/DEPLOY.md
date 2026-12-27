# Instalação, homologação e reversão

Verifique a [publicação](PUBLISH.md) e o [registro do digest](releases/).
Para uma instalação reproduzível, copie da release o digest verificado:

```sh
docker pull ghcr.io/cesar-carlos/evolution-go@sha256:<digest-da-release>
```

No Compose raiz, `EVOLUTION_IMAGE` permite usar esse mesmo valor completo. O default
identifica a versão em `VERSION`; use digest em produção. As demais configurações seguem
[.env.example](../../.env.example). Prepare a configuração antes de executar o Compose;
este guia não autoriza iniciar serviços de produção durante testes da manutenção.

Os checks automatizados não usam licença, WhatsApp, banco de produção nem credenciais
reais. Smoke checks conferem os recursos da imagem e executam apenas `server -h`.
Homologação funcional deve registrar versão/digest, ambiente e resultados para sessões,
consultas, menções, eventos, configurações e isolamento. A [homologação móvel de F-028](INTERACTIVE-COMPATIBILITY.md#homologação-móvel-de-f-028--2026-11-18)
cobre somente o cenário registrado de lista e carrossel; outras combinações de
botões, mídia e clientes exigem validação própria.

Antes de implantar, registre o digest anterior e revise migrações de aplicação,
whatsmeow e formato de sessões. Voltar a imagem não desfaz migrações. Se o banco não
for compatível, planeje restauração consistente de banco/sessões antes da reversão.

Antes de uma atualização autorizada, guarde o estado por instância, faça backup
consistente dos bancos, sessões e configuração e valide a restauração em ambiente
isolado. Proteja o último backup validado. Não inclua credenciais nos relatórios.

Após a atualização, confira saúde e compare os estados de conexão e autenticação
com a linha de base. Verifique as [reconexões](SESSIONS.md#diagnóstico-de-reconexões)
e a entrega de eventos no consumidor. Registre resultados e eventuais regressões
separadamente da publicação. Em uma restauração, confira também o tratamento
das [credenciais antigas](LOGS.md).

Para instalações com systemd, confira o [formato de backup e a retenção](RETENTION.md)
antes de criar o diretório da atualização. A limpeza depende dos registros de
restauração e das verificações posteriores à implantação.

Referências: [Git merge](https://git-scm.com/docs/git-merge),
[sincronizar forks](https://docs.github.com/en/pull-requests/how-tos/work-with-forks/syncing-a-fork),
[GHCR](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry).
