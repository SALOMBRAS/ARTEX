# Comunidade, forks/modificações e técnicas (dossiê de estudo)

Verificado em 31/12: GitHub API/raw ✔ · Reddit/DDG bloqueados do IP (403/anomaly) então os
links de fórum são referência de destino, não lição extraída do thread.

---

## 1. Onde a comunidade ensina (fontes para estudar)

**Documentação/wikis dos próprios projetos**
- sqlmap — Wiki "Usage" (github.com/sqlmapproject/sqlmap/wiki/Usage) e `sqlmap -hh`; páginas por técnica: boolean/time/stacked/out-of-band.
- ProjectDiscovery — docs.projectdiscovery.io (nuclei, httpx, katana, subfinder, naabu, dnsx) + GitHub Releases com changelog de flags novas.
- dalfox — github.com/hahwul/dalfox (`--help`/docs) e GitHub Discussions.
- PayloadsAllTheThings (swisskyrepo) — github.com/swisskyrepo/PayloadsAllTheThings; é a lista viva de payloads por classe.
- Awesome Penetration Testing (enaqx) — github.com/enaqx/awesome-pentest.
- SecLists (danielmiessler) — wordlists por fase (Discovery/Fuzzing/Passwords/Payloads).
- HackTricks (book.hacktricks.wiki) e PortSwigger Research / Web Security Academy.
- Kali Tools pages (kali.org/tools/<tool>/) — resumo com flags e exemplos de cada binário.
- TryHackMe / HackTheBox — salas guiadas (ex.: room `sqlmap`).

**Fóruns/Reddit (destino; acesso bloqueado do IP atual)**
- reddit.com/r/netsec, r/AskNetsec, r/bugbounty, r/HowToHack, r/cybersecurity, r/blueteamsec
- 0x00sec.org, HackForums, Exploit.in, PortSwigger Community (community.portswigger.net)
- HackerOne Hacktivity (relatórios reais), ProjectDiscovery GitHub Discussions/Discord, dalfox Discussions
- Blogs: Orange Tsai/HackTricks/PortSwigger Research (boas fontes de bypass e técnicas)

---

## 2. Modificações e forks (verificados via GitHub API — estrelas em 31/12)

| Ferramenta | Forks/derivados (top por ★) | O que costuma ser adicionado |
|---|---|---|
| sqlmap | gosirys/sqlmap (43★), black18x/sqlmap (10★), evilsocket/sqlmap (7★) | tampers custom, ajustes de fingerprint/WAF; **tamper scripts oficiais**: 0eunion, apostrophemask, blindbinary, chardoubleencode, charunicodeencode, commentbeforeparentheses, dollarquote, halfversionedmorekeywords, etc. (`sqlmap --list-tampers`) |
| nuclei | Yeachan-Heo/nuclei (10★), gotr00t0day/nuclei (6★), Marshal-EASM/nuclei (6★) | templates custom, workflows próprios; **nuclei-templates** local: 14.933 YAML em cloud/code/dast/dns/file/headless/http/javascript; **NucleiTamper** (wrappers de payload p/ WAF) |
| ffuf | tomnomnom/ffuf (54★), eur0pa/ffuf (6★), sw33tLie/ffuf (4★) | wordlists/matrizes custom, filtros de auto-calibração e recursão |
| dalfox | blackhatethicalhacking/dalfox (8★), 0xk1h0/dalfox (6★) | `--waf-evasion`, `--deep-domxss`, `--blind` OOB, `--custom-payload`, `--mining-dom` |
| NoSQLMap | alexdetrano/NoSQLMap (25★), timkon99/NoSQLMap (5★) | operadores NoSQL/JSON extras e alvos MongoDB/Redis |
| tplmap | **TheWation/TplMap3 (4★)** e 0xdbe/tplmap3 — modernização (TplMap3) | engines novas (Jinja2/Twig/Freemarker/Thymeleaf/etc.), bypass de sandbox, RCE |
| SSRFmap | ForbiddenProgrammer/SSRFmap (3★), Hellsc4/SSRFmap (3★) | módulos (portscan, readfiles, gopher, redis, mysql, smtp, fastjson…) |
| commix | g0tmi1k/commix (7★), x3omdax/commix (6★) | tamper scripts, blind/OOB (DNS/HTTP), `--os-shell` |
| GraphQLmap *(nome correto)* | swisskyrepo/GraphQLmap ✔; dolevf/graphql-cop ✔ | introspecção, mutations, alias/batch bypass |

Outros agregadores: `ghauri` (alternativa moderna ao sqlmap, menos assinatura), `jaeles`
(templates), `interactsh` (OOB), `cyberchef` (recipes para decode/encode em bypass).

---

## 3. Técnicas que a comunidade mais usa (por ferramenta)

**sqlmap**
- Sempre preferir `-r request.txt` (exportado do Burp) + `--batch`; `--tamper` em cascata com `--random-agent` e `--delay`.
- Ordem de bypass quando o WAF bloqueia: (1) charencode/chardoubleencode → (2) space2comment/between → (3) randomcase/commentbeforeparentheses → (4) `--technique=T` time cego → (5) OOB.
- Enum: `--dbs --tables --columns --dump` só no lab; `--os-shell`/`--sql-shell`/`--file-read` em lab isolado.
- `--level` sobe o nº de payloads/testes (headers, cookies); `--risk` sobe o perigo (3 usa OR/UPDATE). Não subir os dois sem motivo.

**nuclei**
- Seleção por `-tags`/`-severity`/`-exclude-tags dos`, `-jsonl -o` para ingest (ingest_scan_output), `-t custom.yaml`, workflows.
- Templates DSL (matchers/extractors), `dast`/`fuzz`, headless (JS), `code` protocol (novo) e `-rate-limit`.
- Match = pista: reproduzir manualmente antes de `report_finding`.

**ffuf**
- Baseline de soft-404 (tamanho/tempo) → `-fs`/`-fc`; `-e` extensões; `-mode clusterbomb`; vhost `-H "Host: FUZZ.dom"`; recursão; `-maxtime`/`-t` p/ WAF; `-enc` para encodings.

**dalfox**
- `url`/`pipe`/`file`; `--waf-evasion`; `--deep-domxss`; `--mining-dom`; `--blind` com interactsh/Burp Collaborator; `--custom-payload`; `--only-discovery`; `-b`/`--cookie`.

**katana/httpx/subfinder/dnsx**
- katana: `-jc` (JS crawl), `-jsluice`, `-xhr`, `-headless`, `-fs` (forms), `-d/-kf`.
- httpx: `-path`, `-mc/-fc/-fs`, `-json`, `-cdn`, `-tls-grab`, `-favicon`, `-asn`, `-l`.
- subfinder: `-all -recursive`, `-sources`, provider-config; dnsx `-wd` wildcard; puredns `resolve`/`bruteforce`.

**outros**
- ghauri: `--batch`, `--level/--risk`, `--dbms`, `--technique`; bom quando sqlmap é bloqueado/assinado.
- commix: `--level 1-3`, `--tamper`, `--blind`, `--os-cmd`, `--os-shell`, `--technique`.
- SSRFmap: `-r req -p param -m portscan,readfiles,gopher,redis,mysql,smtp`; OOB com interactsh.
- tplmap/TplMap3: `-u URL`, `--os-cmd`, `--level 1-5`; testar payload por engine (`{{7*7}}`, `${7*7}`, `<%=7*7%>`, `*{7*7}`).
- jwt_tool: `-M at` (alg none/scan), `-T` tamper, `-C -d wl` crack (hashcat -m 16500), `-X` exploits (kid/jwk/jku).
- hydra/medusa/patator: `-L/-P`, `-t` (lab), `-f` stop-on-hit, `-o`; lockout é sinal de parar.
- hashcat/john: `-m` correto (hashid), `-a 0/3/6`, rules, `--show`; `john --list=formats`.
- arjun/x8: `-m GET,POST,JSON`, `--stable`, `-w` wordlist custom, `-o`.
- LinkFinder/SecretFinder: `-i URL -o cli`, regex custom `-d`.
- feroxbuster: `--auto-tune`, `--smart`, `-t`, `--extract-links`; wfuzz: `--hc --hl --hw --hh`, `-z payloads`.
- graphql: GraphQLmap / graphql-cop — introspecção, sugestão de campos por erro, alias/batch, mutations de admin.
- nuevos: `-e` env, `--bail`; schemathesis `--checks`, stateful; k6/hey/ab p/ medir rate-limit.
- metasploit: `search`, `use auxiliary/scanner/*`, `set RHOSTS`, `run` (lab).

---

## 4. Cadeias ("teia") que a comunidade repete

1. **403/401 → bypass**: método (`POST/OPTIONS/HEAD`), path (`/admin/../admin`, `/%2e/admin`, `/ADMIN`, `//admin`), headers (`X-Original-URL`, `X-Rewrite-URL`, `X-Forwarded-For`, `X-Forwarded-Host`), trailing dot/slash, HTTP/1.0.
2. **WAF bloqueia → camadas**: encoding duplo (`%2520`), unicode (`\u0020`), comentário inline (`/* */`), case aleatório, `--tamper` em cascata, `--random-agent`, `--delay`, depois time cego/OOB.
3. **GET reflete nada → mesmo endpoint em outras dimensões**: POST form → POST JSON → cookie → header → path segment; ou rota equivalente em API (`/api/v1/...`) descoberta via JS/katana.
4. **Query param morto → body JSON** (ou vice-versa) e `Content-Type` trocado (`application/x-www-form-urlencoded` → `json` → `xml` → `multipart`).
5. **Login/JWT**: decode → `alg:none` → assinatura inválida → segredo fraco (hashcat 16500) → `kid`/`jku` path traversal; claims de `role/sub` → IDOR com 2 contas próprias.
6. **SPA fallback 200** não é achado: checar `content-type`, `server`, cookies, tamanho vs 404 real.
7. **Valor rejeitado (total/preço)**: `qty` negativa, `expected_total` divergente, cupom empilhado/reuso, moeda/país, race com duas abas.
8. **Falhou 1–2x**: trocar ferramenta equivalente (sqlmap↔ghauri, XSStrike↔dalfox, ffuf↔feroxbuster↔gobuster, nuclei↔jaeles) e dimensão; registrar tentativa para não repetir.

---

## 5. Honestidade sobre o que não deu para verificar
- Reddit/DDG retornaram 403/anomaly deste IP; não li tópicos diretamente.
- 4 nomes da lista original sem repo confirmado (`http-request-smuggling`, `medusa`).
- Flags marcadas como avançadas (dump/os-shell/reverse shell/MITM) restritas a lab/allowlist.

---

## 6. 1500chan.org — /pc/ (lido 31/12)

Catálogo: https://1500chan.org/pc/catalog.html — 223 threads ativos. Filtrei os de segurança/tech:
`/pc/res/23602` Cyber Security GENERAL (80 posts) · `/pc/res/11298` Anonimato, Privacidade e Segurança Digital (144) ·
`/pc/res/17076` OPSEC GENERAL FIO (38) · `/pc/res/26399` OPSEC · `/pc/res/25059` "De leigo até Hackerman" ·
`/pc/res/26479` certificações HackTheBox · `/pc/res/25889` Wplace leak (alegação sem prova) · `/pc/res/24430` "hackerfag" (monitorar celular).

O que o fórum realmente ensina (conteúdo dos posts):
- **Carreira/estudo**: Google Cybersecurity Certificate, CompTIA Security+, ISC2 CC, eJPT, CyberOps Cisco, TryHackMe, HackTheBox, TheForage; roadmap de recon → web → labs.
- **OPSEC/privacidade** (não é ofensivo): distros (Debian/Devuan/Void/Arch/Artix, Qubes OS, Whonix, Gentoo Hardened), navegadores (LibreWolf, ungoogled Chromium, Tor Browser), Android (GrapheneOS, LineageOS, Shelter, AdGuard, Firefox Klar), VPN (OpenVPN/WireGuard self-host, ExpressVPN com ressalvas), proxies (Privoxy), criptografia (VeraCrypt, LUKS, BitLocker), limpeza (BleachBit, Eraser, DBAN), e-mail alternativo.
- **Links úteis citados**: guias em IPFS (OpSec-Privacy-Checklist, TorPi-Guide, Combatting-Enemy-Surveillance, Phone-Mod-Part1) e canais Telegram (CIG, opsec1, hackernewslive, InstitutoBased, PrivSecGoy);
  guia de hardening Linux: https://madaidans-insecurities.github.io/guides/linux-hardening.html.
- **Prática**: o fio de Cyber Security não traz payloads/técnicas de ataque por ferramenta; parte do conteúdo é conversa geral/"hackfag" sem detalhe técnico.
- Aviso do próprio fórum: bane VPN/proxy (vimos no /res/11298) e tem regras/posts de baixa qualidade; tratar como fonte secundária de estudo, não como referência de técnica.
