# Estudo das ferramentas extras (AD, OOB/exploit, cloud, mobile, pivô, C2, SAST, fuzz binário)

Verificação: 63/67 repos existem (subjack → **haccer/subjack**, 2146★; peirates → inguardians/peirates; drozer/checksec 301 redirect OK).
Todas foram registradas como shell tools no ARTEX (249 tools agora) e vinculadas aos agentes
`ad_attack`, `cloud_attack`, `exploit_helpers`, `mobile_dynamic`, `pivot_post` + especialistas web/APK.

## 1. AD / Windows interno (`ad_attack`)
| Ferramenta | Uso (N1 → N2 → N3) | Pivô quando falha |
|---|---|---|
| NetExec (nxc) | `nxc smb IP -u u -p p` → `--shares`, `-M lsassy/samrdump`, `nxc winrm/ldap` | sem credencial → kerbrute enum; SMB assinado → relay (ntlmrelayx) |
| Impacket | `secretsdump.py`, `GetUserSPNs.py` (kerberoast), `GetNPUsers.py` (AS-REP), `ntlmrelayx.py`, `wmiexec/psexec/smbexec` | sem hash → coerção (PetitPotam/Coercer) + relay |
| BloodHound/SharpHound | SharpHound `-c All` → importar zip; `shortestPaths`/`cypher` | coleta bloqueada → `ldapdomaindump`/`nxc ldap` |
| Certipy | `certipy find -u u@dom -p p -dc-ip IP` → ESC1..ESC8 | sem ADCS → kerberoast/AS-REP |
| kerbrute | `userenum`, `passwordspray`, `bruteforce` | lockout → delay, 1 user/vez |
| evil-winrm | `evil-winrm -i IP -u u -p p` | 5985 fechado → psexec/smbexec/wmi (445) |
| ldapdomaindump / enum4linux-ng | dump LDAP (`-u DOM\\u -p p`) / `-A IP` | — |
| Coercer / PetitPotam | `coercer scan -u -p -t IP` / EFSRPC | sem relay → só DoS (não usar) |
| Snaffler / ManSpider | busca segredos em shares (`Snaffler.exe -s`, `manspider IP`) | — |

## 2. Exploit/OOB web (`exploit_helpers` + especialistas)
| Ferramenta | Uso | Pivô |
|---|---|---|
| interactsh | `interactsh-client -v` → callback OOB para blind SSRF/XSS/XXE | — |
| gopherus | `gopherus --exploit mysql\|redis\|fastcgi\|smtp\|zabbix` (payload gopher p/ SSRF) | SSRF sem gopher → `dict://`/`file://` |
| ysoserial / ysoserial.net | `java -jar ysoserial.jar CommonsCollections1 "cmd"`; .NET ViewState/JSON.NET | gadget quebrado → `marshalsec`/`phpggc`/JDK version |
| phpggc | `phpggc Laravel/RCE1 system id` | — |
| marshalsec / JNDI-Exploit-Kit | LDAP/RMI ref + servidor malicioso (Log4Shell etc.) | — |
| SSTImap | `SSTImap -u URL` (sucessor do tplmap: detecta engine + explora) | engine não suportada → `tplmap`/`ssti_map` |
| kiterunner | `kr scan URL -w routes.kite` (rotas de API) | sem wordlist → `ffuf`/`dirsearch` |
| clairvoyance / graphql-cop | GraphQL sem introspecção (field suggestion) / auditoria | introspecção ligada → `graphql_map` |
| wpscan | `wpscan --url URL --enumerate u,p` (WordPress) | versão nova → nuclei templates WP |
| h2csmuggler | h2c smuggling via proxy | — |
| jmapproxy | proxy JMX/RMI para Java | — |
| subjack | `subjack -w subs.txt -t 100 -ssl` (takeover) | sem lista → `dnsx`/`crt.sh` |

## 3. Cloud / container (`cloud_attack`)
| Ferramenta | Uso | Pivô |
|---|---|---|
| Pacu | `pacu` (sessão AWS: S3/IAM/EC2) | sem chave → `enumerate-iam` com chave vazada |
| CloudFox | `cloudfox aws all-checks` (enum recursos/caminhos) | — |
| ScoutSuite | `scoutsuite aws` (auditoria multi-cloud) | — |
| enumerate-iam | `enumerate-iam.py --access-key --secret-key` | — |
| PMapper | `pmapper graph create` + `query` (privilégio IAM) | — |
| cloud_enum | `cloud_enum -k nome` (buckets S3/Azure/GCP) | — |
| AzureHound / ROADtools | coleta Azure AD / `roadrecon` | — |
| kube-hunter / kube-bench | vulnerabilidades / CIS do K8s | — |
| trivy / grype / syft | `trivy image IMG`; SBOM | — |
| Peirates / CDK | pós-exploração de pod→cluster | — |

## 4. Mobile dinâmico (`mobile_dynamic` + `mobile_recon`)
| Ferramenta | Uso | Pivô |
|---|---|---|
| MobSF | estático+dinâmico de APK/IPA (docker) | sem emulador → só estático (jadx/aapt) |
| Frida | `frida -U -f pkg` hook de funções/SSL pinning | sem root → objection emulado |
| objection | `objection -g pkg explore` → `android sslpinning disable`, root detection | — |
| jadx / apktool | decompilar / manifest+resources | — |
| drozer | `drozer console connect` → components exportados/providers | sem agent → `adb` + manifest |

## 5. Pivô/pós (`pivot_post` + `post_exploit`)
| Ferramenta | Uso | Pivô |
|---|---|---|
| ligolo-ng | `ligolo-ng proxy -selfcert` + `agent -connect` (TUN) | sem TUN → `chisel` SOCKS |
| chisel | `chisel server -p 8080 --reverse` / `client R:socks` | — |
| sshuttle | `sshuttle -r user@host 10.0.0.0/8` | sem SSH → chisel/ligolo |
| swaks / smtp-user-enum | commit SMTP / enum de usuários (VRFY/RCPT) | — |
| LaZagne | credenciais locais (navegador/DB/Windows) | — |
| Seatbelt / SharpUp / PowerView | enum pós-Windows / privesc / AD | — |

## 6. C2 leve (opcional, opsec alto)
Sliver (`sliver-server`/`sliver-client`), Havoc, Mythic — só com contrato cobrindo pós-exploração; em lab.

## 7. SAST / supply chain
semgrep (`semgrep --config auto PATH`), CodeQL (`codeql database create/analyze`), osv-scanner (lockfiles), checkov/tfsec (IaC), pip-audit/npm audit — útil quando o cliente manda fonte (skill `codeaudit`).

## 8. Fuzzing binário
AFL++ (`afl-fuzz`), boofuzz, radamsa (mutações), pwntools (`pwn checksec`, ROP, tubes), ROPgadget, checksec — RE/pwn; fora do foco web/APK, útil se houver binário no escopo.

## Impacto de acrescentar (já aplicado no ARTEX)
- Ferramentas shell: 182 → **249** (+67 net, +72 nesta rodada incluindo saídas).
- Agentes que as usam: os 5 agentes novos que você criou + `ssrf_injection`, `deserialization`, `ssti_injection`, `api_contract`, `graphql_test`, `cms_scan`, `smuggling`, `cloud_exposure`, `source_leak`, `secret_hunter`, `mobile_recon`, `post_exploit`, `mitm_lab`, `cred_brute`, `enum` etc.
- Risco/ruído: AD/cloud/pivô/C2/fuzz são alto impacto — rodar só com escopo autorizado e lab; prompts dos 5 agentes novos dizem "qualquer host autorizado em contrato", então o freio passou a ser o contrato/allowlist do operador.
