---
name: web-sqli
description: 'Invoke when testing or exploiting SQL injection on an authorized web target: detection, DBMS fingerprint, enum, WAF/tamper, blind/OOB, dump scope per engagement.'
---

# SQL Injection (web)

## Fluxo
1. Localizar parâmetros: query, POST form, JSON, cookie, header; teste quebra de aspas (`'`, `"`, `\`), erro/tempo.
2. Fingerprint DBMS: MySQL (`@@version`, `SLEEP`, `BENCHMARK`), MSSQL (`@@version`, `WAITFOR DELAY`), PostgreSQL (`version()`, `pg_sleep`), Oracle (`v$version`), SQLite (`sqlite_version()`).
3. sqlmap com `-r request.txt` (Burp/Caido) `--batch --random-agent`, `--level 2 --risk 1`, `--technique=BEUSTQ`; WAF → `--tamper=space2comment,between,charencode,chardoubleencode,randomcase,commentbeforeparentheses` e cascata; plano B `ghauri`.
4. Confirmação: `--current-db --banner --dbs`; enum `--tables --columns`; dump só no lab/escopo autorizado (`db_dump`).
5. Blind: boolean (`AND 1=1/1=2`), time (`SLEEP(5)`/`WAITFOR`/`pg_sleep`), OOB via DNS (interactsh/MSSQL `xp_dirtree`).
6. Pivô: NoSQL → `nosql_injection`; bloqueio de aspas → encoding, `char()`, `0xhex`; 403 → trocar dimensão/param.
## Evidência
Comando + resposta (diferença de tempo/erro) + hash em evidence.jsonl; finding com request/response.
