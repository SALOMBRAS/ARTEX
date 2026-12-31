# Ferramentas de pentest — uso por agente (ARTEX)

Gerado das custom tools kind=shell do ARTEX. Cada ferramenta está vinculada ao(s) agente(s) listado(s). Em lab (localhost/privado) sem teto artificial de taxa: pare apenas se o serviço do lab cair.

## account_creation
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.
- **jwt_tool** — jwt_tool — JWT: decode/test. Uso: python3 jwt_tool.py TOKEN -T; -C para crack.
- **mitmproxy** — mitmproxy — proxy interativo; mitmdump -w flows.mitm.

## admin_panel
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **dirsearch** — dirsearch — arquivos/dirs com extensões. Uso: dirsearch -u URL -e php,bak,sql,zip.
- **ffuf** — ffuf — fuzz dir/arquivo/param/vhost. Uso: ffuf -u URL/FUZZ -w W -mc 200,301,302,401,403,500 -fs 787 -fc 404 -rate 20.
- **gobuster** — gobuster — dir/dns/vhost. Uso: gobuster dir -u URL -w W.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.

## api_contract
- **apidiff** — apidiff — diff de API.
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **dredd** — dredd — valida API vs spec.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.
- **newman** — newman — roda coleção Postman. Uso: newman run collection.json.
- **openapi_diff** — openapi-diff — diff de specs.
- **postgrest_fuzzer** — postgrest-fuzzer — fuzz PostgREST.
- **postman** — postman — coleções/reprodução de API.
- **restler** — restler — fuzz REST por spec.
- **schemathesis** — schemathesis — fuzz por OpenAPI. Uso: schemathesis run spec.yaml --base-url URL.
- **swagger_vuln_scanner** — swagger-vulnerability-scanner — vulns em Swagger/OpenAPI.

## business_logic
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.
- **mitmproxy** — mitmproxy — proxy interativo; mitmdump -w flows.mitm.

## checkout_coupon
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.
- **mitmproxy** — mitmproxy — proxy interativo; mitmdump -w flows.mitm.
- **postman** — postman — coleções/reprodução de API.

## cloud_exposure
- **bucket_streamfinder** — bucket-streamfinder — deriva/testa buckets.
- **cloudfail** — cloudfail — origin IP atrás de Cloudflare.
- **cloudflair** — CloudFlair — origin IP via crtsh/histórico.
- **firebase_enumerate** — firebase-enumerate — endpoints Firebase expostos.
- **s3scanner** — s3scanner — buckets S3 abertos. Uso: s3scanner scan --bucket NOME.
- **securitytrails_api** — securitytrails-api — DNS histórico/registros (API key).

## cms_scan
- **nuclei** — nuclei — varredura por templates. Uso: nuclei -u URL -severity info,low,medium,high -exclude-tags dos,fuzz,intrusive -rate-limit 5 -jsonl -o nuclei.jsonl.
- **nuclei_templates** — nuclei-templates — templates em ~/nuclei-templates; atualize com nuclei -update-templates.
- **whatweb** — whatweb — fingerprint. Uso: whatweb -a 3 URL.

## command_injection
- **commix** — commix — command injection. Uso: commix --url URL --batch --level=1 --delay=1.
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).

## cred_brute
- **hashcat** — hashcat — quebra offline GPU/CPU. Uso: hashcat -m 16500 jwt.txt wordlist.
- **hydra** — hydra — brute online (SÓ lab). Uso: hydra -L users -P pass -t 2 -f -o out.txt TARGET.
- **medusa** — medusa — brute online (lab).
- **patator** — patator — brute modular (lab).
- **seclists** — SecLists — wordlists em /usr/share/seclists (Discovery, Fuzzing, Passwords, Payloads).
- **tpltshammer** — tpltshammer — brute/paralelo de login (lab).

## crlf_injection
- **crlfuzz** — CRLFuzz — CRLF. Uso: CRLFuzz -u URL.
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).

## csrf_checks
- **csrf_generator** — CSRF-generator — PoC CSRF.
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.

## cve_finder
- **jaeles** — jaeles — templates de checks. Uso: jaeles scan -s templates -u URL.
- **metasploit** — metasploit — exploit framework (lab).
- **nikto** — nikto — checks de servidor web (1x, rate baixo). Uso: nikto -h URL -Tuning 123.
- **nmap** — nmap — portas/serviços. Uso lab: nmap -sV -sC -p- HOST (janela aprovada); scripts http-title,http-enum,vuln.
- **nuclei** — nuclei — varredura por templates. Uso: nuclei -u URL -severity info,low,medium,high -exclude-tags dos,fuzz,intrusive -rate-limit 5 -jsonl -o nuclei.jsonl.
- **nuclei_reporter** — nuclei-reporter — relatório nuclei.
- **nuclei_tamper** — NucleiTamper — wrappers de payload para WAF em templates.
- **nuclei_templates** — nuclei-templates — templates em ~/nuclei-templates; atualize com nuclei -update-templates.
- **xray** — xray — scanner passivo/ativo (2ª opinião).

## db_dump
- **sqlmap** — sqlmap — SQLi (MySQL/MSSQL/Postgres/Oracle/SQLite). Uso: sqlmap -u URL --batch --level=2 --risk=1 --technique=BEUSTQ --threads=1 --delay=1; tamper: --tamper=space2comment,between,charencode,randomcase; enum: --dbs/--tables/--columns; dump SÓ por db_dump no lab.

## default_creds
- **hydra** — hydra — brute online (SÓ lab). Uso: hydra -L users -P pass -t 2 -f -o out.txt TARGET.
- **medusa** — medusa — brute online (lab).
- **patator** — patator — brute modular (lab).

## deserialization
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).
- **pickle_shell** — pickle-shell — deserialização Python.
- **yaml_exploit** — YAML-exploit — deserialização YAML.

## dir_fuzz
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **dirsearch** — dirsearch — arquivos/dirs com extensões. Uso: dirsearch -u URL -e php,bak,sql,zip.
- **feroxbuster** — feroxbuster — content discovery recursivo. Uso: feroxbuster -u URL -w W --rate-limit 20.
- **ffuf** — ffuf — fuzz dir/arquivo/param/vhost. Uso: ffuf -u URL/FUZZ -w W -mc 200,301,302,401,403,500 -fs 787 -fc 404 -rate 20.
- **gobuster** — gobuster — dir/dns/vhost. Uso: gobuster dir -u URL -w W.
- **seclists** — SecLists — wordlists em /usr/share/seclists (Discovery, Fuzzing, Passwords, Payloads).
- **wfuzz** — wfuzz — fuzzing com filtros. Uso: wfuzz -u URL/FUZZ -w W --hc 404 --hh 787.

## dns_engine
- **altdns** — altdns — permutações de subdomínio. Uso: altdns -i subs.txt -o out.txt.
- **amass** — amass — enumeração ampla. Passivo: amass enum -passive -d DOM; ativo só com allowlist.
- **dnsgen** — dnsgen — gera candidatos DNS a partir de lista. Uso: cat subs.txt | dnsgen -
- **dnsrecon** — dnsrecon — zone transfer/brute. Uso: dnsrecon -d DOM -t std,brt.
- **dnsx** — dnsx — resolva/probe em massa. Uso: dnsx -l subs.txt -a -cname -silent.
- **gotator** — gotator — permutação DNS. Uso: gotator -sub subs.txt -perm wordlist.
- **puredns** — puredns — brute/permuta DNS wildcard-safe. Uso: puredns bruteforce list.txt DOM.
- **seclists** — SecLists — wordlists em /usr/share/seclists (Discovery, Fuzzing, Passwords, Payloads).
- **shuffledns** — shuffledns — brute DNS com massdns. Uso: shuffledns -d DOM -w wordlist.
- **sublist3r** — sublist3r — enum de subdomínios (fontes públicas). Uso: sublist3r -d DOM.

## evidence_curator
- **csvkit** — csvkit — CSV CLI.
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **curlie** — curlie — curl com formatação.
- **cyberchef** — cyberchef — transformações de dados.
- **gnuplot** — gnuplot — gráficos.
- **hawkeye** — hawkeye — relatório/gestão de achados.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.
- **jq** — jq — JSON CLI (filtros de saída). Uso: ... | jq .
- **matplotlib** — matplotlib — gráficos Python.
- **nuclei_reporter** — nuclei-reporter — relatório nuclei.
- **xan** — xan — csv/tsv CLI.
- **yq** — yq — YAML CLI.

## graphql_test
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **graphql_map** — graphql-map — introspecção/mapeamento GraphQL.

## hash_crack
- **hashcat** — hashcat — quebra offline GPU/CPU. Uso: hashcat -m 16500 jwt.txt wordlist.
- **john** — john — quebra offline. Uso: john --format=raw-md5 --wordlist=w hashes.txt.
- **seclists** — SecLists — wordlists em /usr/share/seclists (Discovery, Fuzzing, Passwords, Payloads).

## idor_bola
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.
- **mitmproxy** — mitmproxy — proxy interativo; mitmdump -w flows.mitm.
- **token_generator** — token-generator — gera tokens/ids para teste.

## injection_misc
- **injector** — injector — payloads de injeção.
- **jaeles** — jaeles — templates de checks. Uso: jaeles scan -s templates -u URL.
- **sqlmap2** — sqlmap2 — variante/payloads SQL.

## js_recon
- **cariddi** — cariddi — crawl + segredos + URLs. Uso: cariddi -d 2 URL.
- **js_link_extractor** — js-link-extractor — extrai links de JS.
- **jsfscan** — JSFScan — análise de JS (endpoints/segredos).
- **katana** — katana — crawler (JS, forms). Uso: katana -u URL -d 3 -jc -silent -rate-limit 5.
- **linkfinder** — LinkFinder — endpoints em JS. Uso: python3 linkfinder.py -i URL -o cli.
- **param_pitter** — ParamPitter — valores/params em requests.
- **secretfinder** — SecretFinder — segredos em JS. Uso: python3 SecretFinder.py -i URL -o cli.

## jwt_attack
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **jwt_tool** — jwt_tool — JWT: decode/test. Uso: python3 jwt_tool.py TOKEN -T; -C para crack.
- **jwt_ui** — jwt-ui — edição/inspeção de JWT.
- **token_generator** — token-generator — gera tokens/ids para teste.

## lfi_rfi
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **lfisuite** — LFISuite — LFI. Uso: python3 LFISuite.py -u URL.
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).
- **rrif** — RRIF — LFI/RFI. Uso: python3 RRIF.py -u URL.

## login_auth
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.
- **hydra** — hydra — brute online (SÓ lab). Uso: hydra -L users -P pass -t 2 -f -o out.txt TARGET.
- **jwt_tool** — jwt_tool — JWT: decode/test. Uso: python3 jwt_tool.py TOKEN -T; -C para crack.
- **medusa** — medusa — brute online (lab).

## misconfig_cors
- **corsy** — corsy — auditoria CORS. Uso: corsy -i urls.txt.
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **nuclei** — nuclei — varredura por templates. Uso: nuclei -u URL -severity info,low,medium,high -exclude-tags dos,fuzz,intrusive -rate-limit 5 -jsonl -o nuclei.jsonl.
- **wafw00f** — wafw00f — detecta WAF. Uso: wafw00f URL.

## mitm_lab
- **bettercap** — bettercap — MITM/ARP (SÓ lab isolado).
- **mitm6** — mitm6 — DHCPv6 MITM (SÓ lab).
- **ntlmicscan** — ntlmicscan — NTLM relay (lab).
- **responder** — responder — LLMNR/NBT-NS (SÓ lab).

## nosql_injection
- **nosqlmap** — NoSQLmap — NoSQLi (Mongo/Couch). Uso: NoSQLmap -u URL --id.
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).

## open_redirect
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **openredirect_tester** — openredirect-tester — open redirect.
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).

## osint_people
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **holehe** — holehe — e-mail em serviços. Uso: holehe email@x.com.
- **mail_hunter** — mail-hunter — padrões de e-mail corporativo.
- **recon_ng** — recon-ng — framework OSINT modular.
- **sherlock** — sherlock — procura username em redes. Uso: sherlock USER.
- **theharvester** — theharvester — OSINT de e-mails/domínios/subdomínios. Uso: theharvester -d DOM -b all.

## param_discovery
- **arjun** — arjun — descoberta de parâmetros. Uso: arjun -u URL --stable. JSON: -m JSON.
- **ffuf** — ffuf — fuzz dir/arquivo/param/vhost. Uso: ffuf -u URL/FUZZ -w W -mc 200,301,302,401,403,500 -fs 787 -fc 404 -rate 20.
- **fvweb** — fvweb — descoberta de parâmetros.
- **gf** — gf — filtros de padrão (gf sqli, gf xss). Uso: cat urls.txt | gf sqli.
- **param_pitter** — ParamPitter — valores/params em requests.
- **paramethus** — paramethus — enum de parâmetros.
- **paramspider** — paramspider — colhe params de URLs históricas. Uso: paramspider -d DOM.
- **seclists** — SecLists — wordlists em /usr/share/seclists (Discovery, Fuzzing, Passwords, Payloads).
- **wfuzz** — wfuzz — fuzzing com filtros. Uso: wfuzz -u URL/FUZZ -w W --hc 404 --hh 787.
- **x8** — x8 — param discovery. Uso: x8 -u URL.

## payment_gateway
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.
- **mitmproxy** — mitmproxy — proxy interativo; mitmdump -w flows.mitm.
- **newman** — newman — roda coleção Postman. Uso: newman run collection.json.
- **postman** — postman — coleções/reprodução de API.

## port_scan
- **masscan** — masscan — varredura TCP em lote (SÓ lab isolado). Uso: masscan CIDR -p1-65535 --rate 1000.
- **naabu** — naabu — descoberta de portas rápida. Uso: naabu -host HOST -top-ports 1000.
- **nmap** — nmap — portas/serviços. Uso lab: nmap -sV -sC -p- HOST (janela aprovada); scripts http-title,http-enum,vuln.
- **rustscan** — rustscan — portas rápido + nmap. Uso: rustscan -a HOST -- -sV.

## post_exploit
- **linpeas** — linpeas — enum privesc Linux. Uso: ./linpeas.sh.
- **linux_exploit_suggester** — linux-exploit-suggester — sugere exploits locais.
- **lsof** — lsof — arquivos/portas por processo.
- **metasploit** — metasploit — exploit framework (lab).
- **netstat** — netstat — conexões.
- **peass** — PEASS-ng — coleção privesc.
- **privesc_check** — privesc-check — checa privesc.
- **pspy** — pspy — processos/agendamento sem root.
- **ss** — ss — sockets.
- **tcpdump** — tcpdump — captura de pacotes.
- **tshark** — tshark — pcap em CLI.
- **winpeas** — WINPEAS — privesc Windows.
- **wireshark** — wireshark — análise de pcap.

## priv_esc_web
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.
- **jwt_tool** — jwt_tool — JWT: decode/test. Uso: python3 jwt_tool.py TOKEN -T; -C para crack.
- **token_generator** — token-generator — gera tokens/ids para teste.

## proxy_traffic
- **burp_suite** — Burp Suite — interceptação/scanner manual.
- **clash** — clash — proxy cliente.
- **gost** — gost — túnel/proxy.
- **mitmproxy** — mitmproxy — proxy interativo; mitmdump -w flows.mitm.
- **mubeng** — mubeng — proxy anônimo/rotação.
- **proxybroker** — proxybroker — descobre proxies.
- **proxychains_ng** — proxychains-ng — força proxy por linha de comando (proxychains4 cmd).
- **rotatesocks** — rotatesocks — rotação de SOCKS.
- **sing_box** — sing-box — proxy/VPN.
- **tcpdump** — tcpdump — captura de pacotes.
- **tor** — tor — rota SOCKS.
- **tun2socks** — tun2socks — tun→socks.
- **wireguard** — wireguard — VPN de lab.
- **zaproxy** — ZAP — proxy/scanner OWASP.

## rate_limit
- **ab** — ab — ApacheBench. Uso: ab -n 500 -c 10 URL.
- **autocannon** — autocannon — carga Node. Uso: autocannon -c 10 -d 30 URL.
- **boom** — boom — carga simples. Uso: boom -n 1000 -c 10 URL.
- **fortio** — fortio — carga. Uso: fortio load -c 10 -qps 50 -t 30s URL.
- **hey** — hey — carga HTTP. Uso: hey -n 1000 -c 10 URL.
- **k6** — k6 — carga em script. Uso: k6 run script.js.
- **slowhttptest** — slowhttptest — slow HTTP (SÓ lab isolado). Uso: slowhttptest -c 100 -H -u URL.
- **vegeta** — vegeta — carga. Uso: echo "GET URL" | vegeta attack -rate=50 -duration=30s | vegeta report.
- **wrk** — wrk — carga HTTP. Uso: wrk -t2 -c10 -d30s URL.

## recon_active
- **httpx** — httpx — probe HTTP: httpx -u URL -status-code -title -tech-detect -follow-redirects. Lista: -l hosts.txt.

## recon_passive
- **amass** — amass — enumeração ampla. Passivo: amass enum -passive -d DOM; ativo só com allowlist.
- **anew** — anew — dedup/append em pipe. Uso: cat a b | anew urls.txt.
- **assetfinder** — assetfinder — fontes passivas de subdomínio (crt.sh/wayback). Uso: assetfinder --subs-only DOM.
- **certspotter** — certspotter — CT logs via API; curl https://api.certspotter.com/v1/issuances?domain=DOM&include_subdomains=true&expand=dns_names.
- **chaos** — chaos — dataset de subdomínios ProjectDiscovery (chave de API).
- **crtsh** — crt.sh — certificados (CT logs). Curl: https://crt.sh/?q=%25.DOM&output=json | jq ".[].name_value".
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **dnsx** — dnsx — resolva/probe em massa. Uso: dnsx -l subs.txt -a -cname -silent.
- **findomain** — findomain — passivo.
- **gau** — gau — URLs históricas (Wayback/CommonCrawl/OTX). Uso: gau --o urls.txt DOM.
- **otxarchives** — otxarchives — URLs/hosts históricos da AlienVault OTX.
- **recon_ng** — recon-ng — framework OSINT modular.
- **securitytrails_api** — securitytrails-api — DNS histórico/registros (API key).
- **subfinder** — subfinder — enumeração passiva de subdomínios. Uso: subfinder -d DOM -all -silent. Fontes públicas, sem tocar no alvo.
- **theharvester** — theharvester — OSINT de e-mails/domínios/subdomínios. Uso: theharvester -d DOM -b all.
- **waybackpackages** — waybackpackages — baixar arquivos/URLs antigos do Wayback.
- **waybackurls** — waybackurls — URLs do Wayback. Uso: waybackurls DOM | sort -u.
- **waymore** — waymore — URLs históricas + arquivos (Wayback).

## secret_hunter
- **gitleaks** — gitleaks — segredos no git. Uso: gitleaks detect -v --source PATH.
- **gitrob** — gitrob — repos/segredos em org GitHub.
- **secretfinder** — SecretFinder — segredos em JS. Uso: python3 SecretFinder.py -i URL -o cli.
- **shhgit** — shhgit — segredos em GitHub em tempo real.
- **trufflehog** — trufflehog — segredos (entropia). Uso: trufflehog filesystem PATH --only-verified.

## session_posture
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **httpie** — httpie — HTTP bonito. Uso: http GET URL.

## smuggling
- **http_request_smuggling** — http-request-smuggling — smuggling (lab).
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).
- **smuggler** — smuggler — HTTP smuggling. Uso: python3 smuggler.py -u URL.

## source_leak
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **dirsearch** — dirsearch — arquivos/dirs com extensões. Uso: dirsearch -u URL -e php,bak,sql,zip.
- **githacker** — GitHacker — baixa .git exposto. Uso: python3 GitHacker.py URL/.git/.
- **gitleaks** — gitleaks — segredos no git. Uso: gitleaks detect -v --source PATH.
- **trufflehog** — trufflehog — segredos (entropia). Uso: trufflehog filesystem PATH --only-verified.
- **waybackpackages** — waybackpackages — baixar arquivos/URLs antigos do Wayback.

## sql_injection
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **ghauri** — ghauri — SQLi alternativa (leve). Uso: ghauri -u URL --batch --level 2 --risk 1.
- **injector** — injector — payloads de injeção.
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).
- **sqlmap** — sqlmap — SQLi (MySQL/MSSQL/Postgres/Oracle/SQLite). Uso: sqlmap -u URL --batch --level=2 --risk=1 --technique=BEUSTQ --threads=1 --delay=1; tamper: --tamper=space2comment,between,charencode,randomcase; enum: --dbs/--tables/--columns; dump SÓ por db_dump no lab.
- **sqlmap2** — sqlmap2 — variante/payloads SQL.

## ssrf_injection
- **ceye** — ceye — callbacks OOB.
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **interactsh** — interactsh — callbacks OOB (SSRF/XSS/XXE). Uso: interactsh-client -v.
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).
- **requestbin** — requestbin — endpoint de callback.
- **ssrfmap** — SSRFmap — SSRF. Uso: python3 ssrfmap.py -r req.txt -p param -m portscan.
- **ssrftest** — ssrftest — SSRF checks.

## ssti_injection
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).
- **ssti_map** — ssti-map — SSTI. Uso: python3 ssti-map.py -u URL.
- **tplmap** — tplmap — SSTI. Uso: python3 tplmap.py -u URL.

## tech_fingerprint
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **hakcheckurl** — hakcheckurl — status de URLs em massa.
- **httprobe** — httprobe — checa HTTP/HTTPS em lista de hosts.
- **httpx** — httpx — probe HTTP: httpx -u URL -status-code -title -tech-detect -follow-redirects. Lista: -l hosts.txt.
- **nikto** — nikto — checks de servidor web (1x, rate baixo). Uso: nikto -h URL -Tuning 123.
- **wafw00f** — wafw00f — detecta WAF. Uso: wafw00f URL.
- **wappalyzer** — wappalyzer — tech fingerprint (CLI/extensão).
- **whatweb** — whatweb — fingerprint. Uso: whatweb -a 3 URL.

## triage
- **assetfinder** — assetfinder — fontes passivas de subdomínio (crt.sh/wayback). Uso: assetfinder --subs-only DOM.
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **dirsearch** — dirsearch — arquivos/dirs com extensões. Uso: dirsearch -u URL -e php,bak,sql,zip.
- **httpx** — httpx — probe HTTP: httpx -u URL -status-code -title -tech-detect -follow-redirects. Lista: -l hosts.txt.
- **jq** — jq — JSON CLI (filtros de saída). Uso: ... | jq .
- **katana** — katana — crawler (JS, forms). Uso: katana -u URL -d 3 -jc -silent -rate-limit 5.
- **subfinder** — subfinder — enumeração passiva de subdomínios. Uso: subfinder -d DOM -all -silent. Fontes públicas, sem tocar no alvo.
- **wafw00f** — wafw00f — detecta WAF. Uso: wafw00f URL.
- **whatweb** — whatweb — fingerprint. Uso: whatweb -a 3 URL.

## web_crawl
- **anew** — anew — dedup/append em pipe. Uso: cat a b | anew urls.txt.
- **cariddi** — cariddi — crawl + segredos + URLs. Uso: cariddi -d 2 URL.
- **gau** — gau — URLs históricas (Wayback/CommonCrawl/OTX). Uso: gau --o urls.txt DOM.
- **hakrawler** — hakrawler — crawl rápido de links/JS. Uso: echo URL | hakrawler -d 2.
- **katana** — katana — crawler (JS, forms). Uso: katana -u URL -d 3 -jc -silent -rate-limit 5.
- **waybackurls** — waybackurls — URLs do Wayback. Uso: waybackurls DOM | sort -u.
- **waymore** — waymore — URLs históricas + arquivos (Wayback).

## xss_injection
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **dalfox** — dalfox — XSS. Uso: dalfox url URL --waf-evasion --delay 1.
- **interactsh** — interactsh — callbacks OOB (SSRF/XSS/XXE). Uso: interactsh-client -v.
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).
- **requestbin** — requestbin — endpoint de callback.
- **xsser** — XSSer — XSS. Uso: xsser -u URL.
- **xsstrike** — xsstrike — XSS. Uso: python3 xsstrike.py -u URL.

## xxe_injection
- **ceye** — ceye — callbacks OOB.
- **curl** — curl — HTTP cru: curl -s -D- URL; POST -X POST -d "a=b" -H "Content-Type: ..."; cookie -b/-c; upload -F. Ferramenta base de todo teste HTTP.
- **interactsh** — interactsh — callbacks OOB (SSRF/XSS/XXE). Uso: interactsh-client -v.
- **payloadsallthethings** — payloadsallthethings — wordlists/payloads por classe (SQLi/XSS/SSRF/LFI/XXE/SSTI/deser).
- **xxeinjector** — XXEinjector — XXE. Uso: ruby XXEinjector.rb --host=IP --file=req.txt.
