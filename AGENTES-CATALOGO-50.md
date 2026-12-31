# Catálogo de Agentes Especializados — ARTEX (pen-test "de luxo")

Regra: **1 agente = 1 especialidade**. O `triage` produz o raio-X; o Planner escolhe
APENAS os agentes cuja condição aparecer no raio-X. Cada agente lista as ferramentas
da sua especialidade, o que entrega e o limite duro.

---

## 1. Reconhecimento e superfície (10)

| Key | Especialidade | Ferramentas | Quando o triage ativa | Entrega |
|---|---|---|---|---|
| `recon_passive` | subdomínios/URLs passivos | subfinder, assetfinder, amass -passive, findomain, crtsh, certspotter, otxarchives, chaos, waybackurls, gau, waymore | qualquer domínio | inventário passivo de hosts/URLs |
| `dns_engine` | DNS brute/permuta | puredns, shuffledns, dnsx, altdns, dnsgen, gotator, sublist3r, dnsrecon | muitos subdomínios ou wildcard | subdomínios vivos confirmados |
| `port_scan` | portas/serviços | naabu, nmap, rustscan (masscan só lab+janela) | IP/CIDR no escopo autorizado | portas abertas + serviços |
| `tech_fingerprint` | stack/WAF | httpx, whatweb, wappalyzer, wafw00f, Nikto (1x) | host vivo | tech, servidor, WAF, CMS |
| `web_crawl` | crawling/links | katana, hakrawler, cariddi, anew | site com links/JS | árvore de URLs e forms |
| `dir_fuzz` | diretórios/arquivos | ffuf, feroxbuster, gobuster, dirsearch, wfuzz | querer achar rotas ocultas | hits fora do 404/WAF |
| `param_discovery` | parâmetros HTTP | arjun, paramethus, paramSpider, x8, fvweb, gf | endpoint conhecido com poucos params | parâmetros + classe (sqli/xss/ssrf…) |
| `js_recon` | JS bundles | LinkFinder, JSFScan, js-link-extractor, cariddi | SPA/JS grande | endpoints e segredos em JS |
| `source_leak` | `.git`/dotfiles/backups | curl (/.git/HEAD, /.git/config, /.git/index, .svn, .hg, .env*, config.php.bak, wp-config.php, backup.zip, db.sql, .DS_Store, phpinfo, composer.json, package.json) + git-dumper/trufflehog/gitleaks/GitHacker/gitrob/shhgit | **sempre na triagem** (1 GET cada) | arquivos expostos + conteúdo/segredos |
| `cloud_exposure` | buckets/cloud | s3scanner, bucket-streamfinder, firebase-enumerate, CloudFlair, cloudfail | domínio/org com cloud | buckets abertos / IPs de origem |

## 2. Varredura de vulnerabilidades conhecidas (4)

| Key | Especialidade | Ferramentas | Condição | Entrega |
|---|---|---|---|---|
| `cve_finder` | CVEs/misconfigs | nuclei + templates (+NucleiTamper), xray | tech identificada | matches (lead, não finding) |
| `cms_scan` | CMS/plugins | nuclei cms-templates, whatweb, nmap NSE | WordPress/Joomla/Drupal/etc | versão/plugin vulnerável |
| `misconfig_cors` | CORS/headers | corsy, wafw00f | API/SPA | política CORS/headers |
| `default_creds` | credenciais padrão | hydra/medusa/patator com lista default (só escopo autorizado da tarefa) | painel/serviço aberto no lab | credencial default confirmada |

## 3. Segredos e cripto (4)

| Key | Especialidade | Ferramentas | Condição | Entrega |
|---|---|---|---|---|
| `secret_hunter` | segredos em código/repo | gitleaks, trufflehog, GitHacker, gitrob, shhgit, SecretFinder, ParamPitter | repo/source/JS disponível | chave/token com localização e hash |
| `hash_crack` | quebra offline | john, hashcat | hash obtido do lab | senha recuperada (hash mode correto) |
| `jwt_attack` | JWT | jwt_tool, jwt-ui, token-generator | token JWT observado | alg none/segredo fraco/kid |
| `cred_brute` | força bruta online | hydra, medusa, patator, tpltshammer | **só lab** com wordlists do operador | credencial válida (com lockout awareness) |

## 4. Injeção — um agente por classe (14)

| Key | Classe | Ferramenta certa | NÃO usar quando | Entrega |
|---|---|---|---|---|
| `sql_injection` | SQLi | sqlmap (+tamper/payloadsallthethings/seclists), ghauri | DB não-SQL | parâmetro+DB+injeção confirmada (sem dump) |
| `nosql_injection` | NoSQLi | NoSQLmap | DB SQL | NoSQLi confirmado (Mongo/Couch) |
| `xss_injection` | XSS | xsstrike, dalfox, XSSer | input não refletido/DOM | reflexão/execução confirmada |
| `ssti_injection` | SSTI | tplmap, ssti-map | engine desconhecida | engine + SSTI confirmado |
| `command_injection` | OS cmd | commix | sem parâmetro shell-like | execução de comando confirmada |
| `lfi_rfi` | LFI/RFI | LFISuite, RRIF | sem parâmetro de arquivo (PHP/Java) | leitura/include confirmado |
| `xxe_injection` | XXE | XXEinjector | endpoint não parseia XML | leitura OOB/arquivo confirmada |
| `ssrf_injection` | SSRF | SSRFmap, ssrftest + interactsh/ceye/requestbin | parâmetro não é URL/fetch | callback OOB/interno confirmado |
| `crlf_injection` | CRLF | CRLFuzz | header/URL sem reflexão | header injection confirmado |
| `smuggling` | HTTP smuggling | smuggler, http-request-smuggling | sem front+back mismatch | desync confirmado (lab) |
| `deserialization` | desserialização | pickle-shell, YAML-exploit, ferramentas Java/PHP | stack sem serialização | execução/objeto confirmado |
| `open_redirect` | open redirect | openredirect-tester | sem param de redirect | redirect confirmado |
| `csrf_checks` | CSRF | CSRF-generator | sem formulário/estado | CSRF reproduzível |
| `injection_misc` | misc | jaeles, injector, PyLambda, sqlmap2 | casos custom | payload/check específico |

## 5. API, autenticação, conta e negócio (12)

| Key | Especialidade | Ferramentas | Condição | Entrega |
|---|---|---|---|---|
| `api_contract` | API/contrato | newman/postman, graphql-map, schemathesis, dredd, openapi-diff, apidiff, swagger-vulnerability-scanner, restler, postgrest-fuzzer | API/spec exposta | falhas de contrato/schema |
| `graphql_test` | GraphQL | graphql-map | `/graphql` ativo | introspecção/mutations |
| `rate_limit` | taxa/limite | k6, hey, ab, wrk, vegeta, autocannon, fortio, boom, slowhttptest (lab) | medir rate-limit | limite real + comportamento |
| `account_creation` | cadastro de conta | fluxo de signup: CSRF, validação, mass assignment, verificação de e-mail, enumeração | site tem cadastro | conta de teste + falhas |
| `login_auth` | login/sessão | enumeração, reset de senha, MFA, OAuth, session flags | site tem login | falha de auth confirmada |
| `admin_panel` | painel admin | path padrão, bypass 401/403 (método/headers/paths), IDOR admin | admin detectado | acesso indevido / bypass confirmado |
| `payment_gateway` | pagamento/gateway | fluxo de pagamento: webhook sem assinatura, callback forjado, reparo de valor | site tem checkout | pagamento forjado / status alterado |
| `checkout_coupon` | carrinho/cupom/preço | tamper de preço, qty, cupom, empilhamento, uso múltiplo, race | site tem compra | desconto indevido / preço manipulado |
| `idor_bola` | IDOR/BOLA | troca de ids entre contas próprias, sequenciais | ids em URLs/JSON | objeto de terceiro acessível (prova mínima) |
| `priv_esc_web` | escalação web | mass assignment, role/is_admin, claims de JWT | conta comum disponível | vira admin/role maior |
| `business_logic` | lógica de negócio | saldo, crédito, limites, regras, retry | fluxo de negócio do site | regra quebrada |
| `session_posture` | cookies/TLS/headers | curl/openssl, CSP/HSTS/Cookie flags | sempre em host web | postura HTTP/TLS |

## 6. Rede, proxy, pós e OSINT (4)

| Key | Especialidade | Ferramentas | Condição | Entrega |
|---|---|---|---|---|
| `proxy_traffic` | captura/pivô | mitmproxy, Burp, ZAP, mubeng, gost, proxychains-ng | precisa interceptar/rotear | tráfego salvo/roteado |
| `post_exploit` | pós-exploração local | linpeas/PEASS/WINPEAS, linux-exploit-suggester, privesc-check, pspy, lsof, ss, tcpdump/tshark | **só após shell em lab isolado** | privesc/persistência documentada |
| `mitm_lab` | MITM/LLMNR/ARP | bettercap, responder, mitm6, ntlmicscan | **lab isolado com aprovação** | credenciais de lab |
| `osint_people` | OSINT de pessoas/org | sherlock, holehe, mail-hunter, theharvester, recon-ng | alvo com domínio/email públicos | contas/emails públicos |

## 7. Apoio/cierre (4)

| Key | Função | Ferramentas | Entrega |
|---|---|---|---|
| `evidence_curator` | normalizar evidência | jq, yq, csvkit, cyberchef, nuclei-reporter, hawkeye | evidence.jsonl + hashes consistentes |
| `goal_planner` | orquestração | (embutidos goals/planner) | metas e intents |
| `retester` | reteste | (embutido) | veredito independente |
| `reporter` | relatório | (embutido) | relatório Markdown com PoC |

> Contagem: 10+4+4+14+12+4+4 = **52 especialidades** (incluindo os 4 embutidos de cierre).
> Nenhum agente tem "tudo": cada um recebe do triage o alvo e a condição (stack/DB/param)
> já satisfeita; se a condição não aparece, o Planner não cria a intent dele.

---

## 8. Regra de seleção no Planner (resumo)

```
triagem → stack/DB/param/WAF/admin/checkout?
  PHP/Laravel      → lfi_rfi, ssti_injection, deserialization, source_leak, sql_injection(MySQL)
  Java/Spring      → xxe_injection, deserialization, ssti_injection(Freemarker), cve_finder(actuator)
  ASP.NET          → sql_injection(MSSQL), xxe_injection, cms_scan
  Node/Express     → nosql_injection, ssrf_injection, api_contract
  SPA/API          → js_recon, api_contract, graphql_test, jwt_attack
  tem login        → login_auth, account_creation, admin_panel, session_posture
  tem compra       → payment_gateway, checkout_coupon, business_logic, idor_bola
  .git/.env achado → source_leak → secret_hunter
  WAF detectado    → sql_injection(--tamper), xss_injection(--waf-evasion), cve_finder(NucleiTamper)
```

## 9. Limites que valem para todos (não mudam com a especialização)
- Escopo dinâmico: definição via input do operador na tarefa/engajamento (qualquer host/domínio/IP autorizado em contrato; sem restrição fixa a localhost).
- `sql_injection`: sem `--dump/--os-shell`; `cred_brute`/`default_creds`: só escopo autorizado da tarefa.
- `smuggling`/`slowhttptest`/`mitm_lab`/`post_exploit`: só lab isolado e aprovação.
- Evidência sempre com comando + hash SHA-256 + timestamp.

## 10. Agentes de alto impacto (expansão)

| Key | Especialidade | Ferramentas | Quando o triage ativa | Entrega |
|---|---|---|---|---|
| `ad_attack` | Active Directory / Windows interno | nxc/NetExec, Impacket, BloodHound/SharpHound, Certipy (ADCS), kerbrute, evil-winrm, ldapdomaindump, enum4linux-ng, Coercer/PetitPotam, Snaffler, manspider, bloodyAD, LaZagne/Seatbelt/SharpUp | domínio/DC/SMB/Kerberos/LDAP detectado | caminho de ataque AD + prova (DA/DCSync/ADCS/lateral) |
| `cloud_attack` | AWS / Azure / GCP / Kubernetes / containers | enumerate-iam, CloudFox, Pacu, PMapper, ScoutSuite, roadrecon/AzureHound, MicroBurst, kube-hunter, kube-bench, cdk/peirates, trivy, grype, gcp_scanner | credencial/cloud/metadata/API/container | identidade, privilégios e recurso comprometido + prova |
| `exploit_helpers` | OOB / SSRF / desserialização / SSTI / API / CMS | interactsh, SSRFmap, gopherus, ysoserial(+net), marshalsec, JNDI-Exploit-Kit, phpggc, SSTImap, kiterunner, clairvoyance, graphql-cop, wpscan, h2csmuggler, subjack | bug que exige callback/payload/rota avançada | PoC reproduzível + evidência |
| `mobile_dynamic` | APK / iOS runtime | MobSF, Frida, objection, drozer, apktool, jadx, aapt2, adb | APK/IPA no escopo | pinning/root bypass, exported components, secrets/API |
| `pivot_post` | pivô / pós-exploração / movimento lateral | ligolo-ng, chisel, sshuttle, socat, nxc, impacket, linPEAS/winPEAS, PowerView, LaZagne, pspy, swaks, smtp-user-enum, ike-scan, aircrack-ng | shell/sessão/credencial obtida | túnel + escalada/lateral + grafo do caminho |

Regra de escopo igual aos demais: escopo dinâmico da tarefa/engajamento (root_domain cobre todos os subdomínios).
