# Bypass de Cloudflare, WAF, DNS e .git — playbook (pentest autorizado / lab)

Escopo: descoberta de origem, evasão de WAF com taxa controlada, enumeração DNS e vazamento de
código-fonte. Nada de fraude de cartão/gateway e nada de DoS — os limites remanescentes estão no fim.

---

## 1. Cloudflare — achar a origem (bypass de CDN)

**Objetivo:** achar o IP real da origem para contornar o proxy/CDN (testes diretos no origin, sem
o WAF da Cloudflare). Passivo primeiro, ativo só depois e com poucas requisições.

Passivo (zero toque no site):
1. **DNS histórico**: SecurityTrails, ViewDNS, DNSDB; `crt.sh` (CT logs) filtra por nome e mostra subdomínios antigos (`dev`, `staging`, `mail`, `cpanel`, `ftp`, `vpn`).
2. **Subdomínios sem proxy**: a Cloudflare só esconde hosts com nuvem laranja; subdomínio DNS-only vaza o IP (`subfinder`/`amass`, depois `dig`/`host` para ver se o A aponta para ASN da CF ou para IP do provedor de origem).
3. **Certificado**: emitir certificado direto no origin (mesmo CN/SAN) → buscar no Censys/Shodan `ssl.cert.subject.cn:"DOM"` e correlacionar IP.
4. **Favicon hash**: `http.favicon.hash:<hash>` no Shodan; calcula com `python favicon.py URL` (hash MurmurHash3 do favicon).
5. **SPF/TXT/MX**: registros de e-mail costumam apontar para o provedor/host real (ex.: MX em Google Workspace não vaza; MX próprio/registro SPF com include do IP sim).
6. **ASN/faixa**: achar o ASN da empresa e listar IPs (asnmap/amass) e cruzar com portas 80/443.
7. **CloudFlair/CloudFail** (checam CRT + Shodan) e `securitytrails-api`.
8. **Funcionalidades que "falam" com a origem**: webhook/ping/import URL, RSS, CORS com origin, `<img src>` de outro host, DNS rebinding (lab).

Ativo (cuidado, baixo volume):
9. Para cada candidato: `curl -sk https://IP/ -H "Host: alvo.com"` → resposta igual à do site, `server` diferente, ausência de `cf-ray`/`x-cache` = origem confirmada. Comparar tamanho/hash do HTML com a resposta da CF.
10. HTTPS SNI: `curl --resolve alvo.com:443:IP https://alvo.com/`.
11. Portas alternativas na origem: 8080/8443/8000/8888.
12. Cache bypass conhecido: `?cb=1`, `Cache-Control: no-cache`, path com `;`/`%00`, `X-Forwarded-Host` para diferenciar regra.

**Pivô se falhar:** não há IP direto → verificar subdomínio DNS-only esquecido (`dig` de todos os subs),
Censys/Shodan por cert/título, faixas ASN, e-mails (MX/TXT), NFT/analytics IDs (GTM-*, UA-*) no site,
`securitytrails`, e vazamento de IP em ERROS (500 com stack, `server-status`).

---

## 2. WAF — identificar e evadir (taxa baixa, sempre)

Identificação: `wafw00f URL` (Cloudflare, AWS WAF, Imperva/Incapsula, F5, ModSecurity, Akamai, Sucuri, Barracuda, Radware, Azure).
Fingerprint por resposta 403 (corpo padrão, cookies `__cfduid`, `incap_ses`, header `server`).

Ordem de evasão (parar quando passar):
1. **Codificação**: URL encode simples → duplo (`%2520`) → HTML entities → `%uXXXX` → unicode → base64 no parâmetro (se app decodifica).
2. **Comentários/case**: `UNION/**/SELECT`, `UnIoN SeLeCt`, `/*!50000SELECT*/` (MySQL), `%0a`, `%09` no lugar de espaço.
3. **Operadores alternativos**: `=` → `LIKE`/`RLIKE`, `>` → `NOT BETWEEN 0 AND`/`GREATEST`, `'` → char()/0xhex.
4. **Tamper sqlmap em cascata**: `space2comment,between,charencode,chardoubleencode,randomcase,apostrophemask,equaltolike,greatest,modsecurityversioned,modsecurityzeroversioned,commentbeforeparentheses`.
5. **Trocar a dimensão**: GET→POST, form→JSON, cookie, header (`X-Forwarded-For`, `X-Real-IP`, `Referer`), path segment.
6. **HPP / duplicidade**: `?id=1&id=2`, array `id[]=1`, JSON com chaves duplicadas.
7. **HTTP também é bypass**: `X-Original-URL`/`X-Rewrite-URL`, `X-HTTP-Method-Override`, `HTTP/1.0`, chunked transfer, sem Content-Length, `Accept-Encoding: gzip`.
8. **Content-Type mismatch**: enviar JSON como `text/plain`, XML como `application/xml`, multipart com nome estranho.
9. **Rate/identidade**: `--random-agent`, rotação de cookie/sessão própria, `--delay`, IP de lab permitido. Nunca brute-forçar WAF (DoS).
10. **Técnica cega**: time-based (`SLEEP(5)`/`WAITFOR DELAY`/`pg_sleep(5)`/`BENCHMARK`) e OOB com `interactsh`/DNSLog quando o WAF bloqueia resposta.

**Pivô se falhar:** o WAF pode estar bloqueando o *parâmetro*, não a técnica → testar o mesmo valor em outra rota/parâmetro descoberto no JS; usar `ghauri` (assinatura diferente do sqlmap); `dalfox --waf-evasion`; `NucleiTamper`; tentar acesso direto ao origin (seção 1).

---

## 3. DNS — enumeração e pontos fracos

- **Subdomínios**: subfinder/assetfinder/amass -passive/findomain + crt.sh/certspotter + chaos/otx → dnsx/puredns validam. Permutações: altdns/dnsgen/gotator → puredns/shuffledns.
- **Zone transfer (AXFR)**: `dig axfr @ns1.DOM DOM` (dnsrecon `-t axfr`); raro mas de graça.
- **Wildcard**: resolver nome aleatório; puredns faz wildcard-safe.
- **Subdomain takeover**: CNAME apontando para S3/Heroku/GitHub Pages/Shopify/Azure/CloudFront sem instância (checar com httpx title "NoSuchBucket", "Domain not found"); `subjack`/`nuclei -tags takeover`.
- **DNS rebinding**: domínio próprio com TTL 0 alternando IP público→interno (SSRF).
- **SPF/DMARC/DKIM**: TXT `v=spf1` com `~all`/`?all` e DMARC `p=none` → e-mail spoofing (só teste no domínio do cliente).
- **DNSSEC**: menos comum, verificar assinatura.
- **Proxy DNS**: Cloudflare DNS-only para subdomínio vaza IP (ver §1).

---

## 4. `.git` e dotfiles — vazamento de código/config

Caminhos (1 GET cada; baseline para não confundir SPA fallback 200 com conteúdo real):
```
/.git/HEAD               -> "ref: refs/heads/main" (JSON/plain)
/.git/config             -> [core], [remote "origin"] url = https://user:token@github...
/.git/index              -> binário (file list)
/.git/logs/HEAD          -> histórico de commits
/.git/packed-refs
/.git/COMMIT_EDITMSG
/.svn/entries  /.hg/requires
/.env  /.env.local  /.env.prod  /.env.bak
/config.php.bak  /config.inc.php  /wp-config.php
/composer.json  /package.json  /requirements.txt
/backup.zip  /backup.sql  /database.sql  /db.sql  /.DS_Store
/phpinfo.php  /info.php  /server-status
```

- **200 real vs fallback**: conferir Content-Type, tamanho diferente do 404, primeiros bytes; salvar hash.
- **Baixar repo exposto**: `git-dumper URL/.git/ repo/` ou `GitHacker -u URL/.git/`; com o repo, `git log -p`, `git show`, `strings` nos blobs, `gitleaks detect -v`, `trufflehog filesystem --only-verified`.
- **O que procurar**: `.env` (APP_KEY, DB_PASS, JWT_SECRET, API keys), `config` com credenciais, código fonte (rotas, lógica de auth, SQL, flags admin), histórico com segredos removidos.
- **`/.git` bloqueado por WAF (403)**: testar variações (`/.git/head`, `/.git%2fHEAD`, `/%2e%2e/.git/HEAD`, `/..%2f.git/HEAD`, `/.git/./config`, case), outro subdomínio/porta, e sempre conferir se é 403 genérico de WAF (mesmo tamanho para `.env`) → não concluir "ausente".
- **GitHub público**: `gitleaks`, `trufflehog github --org`, `GitHacker`/`gitrob`/`shhgit`; commits antigos e branches `dev`.

**Pivô**: se `.git` não há, procurar `/.svn`, `/.hg`, backups, `composer.json`/`package.json` (versões → CVE), `/.env` de subdomínio, arquivos `.map` (source maps de JS) e `swagger.json`/`openapi.json`.

---

## 5. Limites (não são negociáveis)
- Sem fraude de cartão/gateway (burlar cartão, dados de cartão de terceiros, clonagem). Teste de gateway
  só no lab com cartão de teste e endpoint do cliente: assinatura de webhook, replay, valor/total.
- Sem DoS/saturação (não é "bypass", é indisponibilidade).
- Tudo dentro da allowlist; taxa baixa; parar em 429/403 repetido.
- Sem grupos "dark"/vazamento de dados de terceiros.
