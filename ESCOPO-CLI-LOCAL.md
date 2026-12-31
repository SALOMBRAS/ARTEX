# Gerenciamento Local de Escopos (`artex-escopo`)

Documentação da ferramenta auxiliar local criada para manter um cadastro versionável e validado de escopos de laboratório/ativos autorizados e sincronizá-los com o banco PostgreSQL do ARTEX (`artex-postgres-1`).

---

## Arquivos

| Caminho | Função |
|---|---|
| `escopos/links.txt` | Lista simplificada (`<link ou IP/CIDR> : <prazo>`) para entrada rápida. |
| `escopos/escopos-autorizados.json` | Cadastro estruturado por empresa (`empresa`, `contrato_ref`, `valido_ate`, `ativo`, `dominios`, `ips_cidrs`). |
| `escopos/artex-escopo` | CLI em Python 3 (stdlib pura, sem dependências externas) que valida, importa `links.txt` e sincroniza com `companies` e `company_scope`. |

---

## Instalação local do comando `artex-escopo`

```bash
install -m 755 escopos/artex-escopo ~/.local/bin/artex-escopo
```

---

## Formato do `escopos/links.txt`

Uma entrada por linha (linhas vazias ou iniciadas com `#` são ignoradas):

```text
exemplo.local : 30d
127.0.0.1/32 : 15d | ENG-LAB-001
staging.empresa.local : 15/02/2027 | ENG-001 | Nome da Empresa
```

Prazos aceitos:
- `7d`, `30d` — dias a partir de hoje
- `2m` — meses (`30` dias por mês)
- `24h` — horas (mínimo 1 dia)
- `YYYY-MM-DD` ou `DD/MM/YYYY` — data exata de expiração

---

## Comandos prontos

1. **Ver caminhos dos arquivos configurados:**
```bash
artex-escopo path
```

2. **Validar `links.txt` e `escopos-autorizados.json` (sem gravar no banco):**
```bash
artex-escopo check
```

3. **Importar `links.txt` para `escopos-autorizados.json` (sem gravar no banco):**
```bash
artex-escopo import
```

4. **Simular a sincronização com o PostgreSQL (dry-run — padrão seguro):**
```bash
artex-escopo sync
```

5. **Gravar no PostgreSQL (`artex-postgres-1`) com aprovação pendente na interface (`http://127.0.0.1:8787`):**
```bash
artex-escopo sync --apply
```

6. **Gravar já marcado como aprovado pelo operador (`approved_by_operator = true`):**
```bash
artex-escopo sync --apply --approve
```

7. **Listar escopos do arquivo local e do PostgreSQL:**
```bash
artex-escopo list
```

---

## Travas de governança

- Entradas sem `contrato_ref`, com `ativo: false` ou com `valido_ate` vencido são rejeitadas/ignoradas.
- Domínios e IPs/CIDRs passam por validação sintática antes de gerar SQL.
- Inserções são idempotentes (`ON CONFLICT DO NOTHING`) e executadas em transação única (`BEGIN ... COMMIT`).
- Sem `--apply`, `artex-escopo sync` apenas simula a operação.

---

## Rollback

Para remover os registros inseridos no banco local:

```bash
docker exec -it artex-postgres-1 psql -U artex -d artex -c "DELETE FROM companies WHERE nkey = '<nkey-da-empresa>';"
```

*(A FK `company_scope_company_id_fkey` usa `ON DELETE CASCADE`, removendo automaticamente os escopos vinculados.)*
