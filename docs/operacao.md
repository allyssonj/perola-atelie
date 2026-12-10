# Operação em produção

Uma VPS com Docker Compose. O Caddy cuida do TLS e é o único serviço com portas
abertas; API, PostgreSQL e Valkey ficam na rede interna.

Todos os comandos rodam na raiz do repositório. Para encurtar:

```bash
alias perola='docker compose -f deploy/compose.yaml --env-file deploy/.env'
```

## Antes da primeira subida

1. **VPS** com Docker e Compose, relógio em dia (o 2FA depende dele) e firewall
   liberando só SSH, 80 e 443.
2. **DNS**: `SITE_DOMAIN` e `ADMIN_DOMAIN` apontando para a VPS.
3. **R2**: bucket de produção, chave de acesso restrita a ele e o domínio
   público (`MEDIA_PUBLIC_URL`).
4. **E-mail**: conta SMTP com SPF, DKIM e DMARC no domínio do remetente.
5. **Segredos**: `cp deploy/.env.example deploy/.env`, `chmod 600 deploy/.env` e
   preencher. Gerar cada segredo com `openssl rand -hex 32`.
6. Guardar uma cópia do `deploy/.env` num cofre de senhas, **fora** do servidor.
7. Trocar os dados provisórios do site (`apps/web/src/config/site.ts`).

## Subir

```bash
perola up -d --build
perola run --rm api seed     # só na primeira vez: envia o convite do super admin
perola ps                    # todos "healthy" ou "running"
```

O super admin abre o convite, define a senha e ativa o 2FA. As migrações rodam
no serviço `migrate`, antes de a API subir.

O site é montado com o catálogo local. Ele troca para o catálogo do painel na
primeira publicação de produto ou em até uma hora.

## Atualizar

```bash
deploy/backup.sh                      # sempre antes
git pull
export VERSION="$(git rev-parse --short HEAD)"
perola up -d --build
```

Se a migração falhar, a versão antiga da API continua no ar. Para voltar uma
versão: `git checkout <commit>` e `perola up -d --build`. Migração já aplicada
não é desfeita sozinha: se a versão antiga não funcionar com o banco novo,
restaure o backup feito antes da atualização.

## Backup

Agendar no cron do servidor (como um usuário com acesso ao Docker):

```cron
15 3 * * * /caminho/do/repo/deploy/backup.sh >> /var/log/perola-backup.log 2>&1
```

O script grava em `/var/backups/perola`, confere que o dump é legível e apaga os
com mais de 14 dias (`KEEP_DAYS`).

- **Copie os dumps para fora da VPS** (outro bucket R2 ou outra máquina). Um
  backup só no próprio servidor não protege contra a perda dele.
- Os dumps têm dados pessoais: mesmo cuidado do banco.
- O dump não serve sem o `deploy/.env`: sem a `ENCRYPTION_KEY`, os 2FA se perdem.
- As fotos ficam no R2, fora do dump.

## Restaurar

O script sempre cria um banco novo; ele não sobrescreve nada.

```bash
deploy/restore.sh /var/backups/perola/perola-AAAAMMDDTHHMMSSZ.dump perola_restaurado
```

Para colocar o banco restaurado no ar:

```bash
perola stop api web admin
perola exec postgres psql -U perola -d postgres \
  -c 'ALTER DATABASE perola RENAME TO perola_antigo' \
  -c 'ALTER DATABASE perola_restaurado RENAME TO perola'
perola up -d
```

Apague `perola_antigo` só depois de conferir o painel. E-mails que estavam na
fila no momento do dump podem ser enviados de novo.

**Ensaio mensal:** restaurar o último dump em `perola_ensaio`, conferir a
contagem de produtos, usuários e movimentações, e apagar o banco de ensaio.

## Trocar segredos

Depois de mudar o `deploy/.env`: `perola up -d` (recria o que usa a variável).

| Segredo | Como | Efeito |
| ------- | ---- | ------ |
| `INTERNAL_TOKEN` | Novo valor e `up -d` | Alguns segundos de erro enquanto os serviços reiniciam |
| `WEB_REVALIDATE_TOKEN` | Novo valor e `up -d` | Nenhum |
| `POSTGRES_PASSWORD` | Antes: `perola exec postgres psql -U perola -c '\password perola'`; depois o `.env` | A variável só vale na criação do banco, por isso o `\password` |
| `SMTP_PASSWORD`, `R2_*` | Criar a chave nova no provedor, trocar, apagar a antiga | Nenhum |
| `IP_HASH_SECRET` | Novo valor e `up -d` | Os hashes de IP antigos deixam de ser comparáveis |
| `ENCRYPTION_KEY` | Só em caso de vazamento | **Todos os 2FA e convites pendentes deixam de funcionar.** Recupere cada super admin com `admin reset-access` e reenvie os convites |

## Acesso de emergência

Se o único super admin perder a senha e o 2FA:

```bash
perola run --rm api admin reset-access pessoa@dominio
```

Imprime um link de nova senha, desliga o 2FA e encerra as sessões. Fica
registrado na auditoria.

## Saúde e logs

- `perola ps` mostra o estado; a API tem `healthcheck` próprio.
- `perola logs -f api` (JSON, com `requestId`). O Docker guarda 5 arquivos de
  20 MB por serviço.
- Monitoramento externo e alerta de erro **ainda não existem**: no mínimo,
  um serviço de disponibilidade apontando para os dois domínios.

## Retenção de dados

A API roda uma tarefa diária que:

- anonimiza mensagens **arquivadas** recebidas há mais de 12 meses;
- apaga sessões e links de convite ou senha vencidos há mais de 30 dias.

A auditoria não é apagada.

Só mensagem **arquivada** é anonimizada, e arquivar é manual. A política de
privacidade promete os 12 meses: arquive as mensagens já atendidas.
