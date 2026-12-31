# 35 fóruns/comunidades — verificação e mapeamento para os agentes

Verificado em 31/12 via curl/urllib (UA de browser). "OK" = conteúdo acessível; "BLOQUEADO" = 403/WAF; "REDDIT" = responde 200 mas devolve página de bloqueio/anti-bot (não dá para ler). Reddit/Medium/StackExchange/Kali/mente-binaria bloquearam scraping deste IP.

## 1. Pentest, Red Team & Engenharia Reversa
| Site | Status | O que ensina / extrair | Agentes que se beneficiam |
|---|---|---|---|
| **Tuts 4 You** (forum.tuts4you.com) | OK (189KB) | RE clássica: unpacking, x64dbg/IDA/Ghidra, análise de binários, anti-debug, crackmes | `mobile_recon` (APK/RE), `injection_misc`, `post_exploit` |
| **r/netsec** | REDDIT (bloqueado) | pesquisa de vuln, análise de CVE, write-ups, whitepapers | todos os especialistas (referência) |
| **r/redteamsec** | REDDIT | C2, movimentação lateral, AD, TTPs | `post_exploit`, `admin_panel`, `mitm_lab` |
| **Crackmes.one** | OK | desafios de RE com soluções em assembly | `mobile_recon`, `js_recon`? (RE binário) |
| **Hack The Box Forum** | OK (230KB) | discussões de labs/CTF, metodologia de exploração, ferramentas ofensivas | todos |

## 2. Bug Bounty, Exploit Dev & CTF
| Site | Status | O que ensina | Agentes |
|---|---|---|---|
| **CTFtime Writeups** | OK | write-ups por categoria (Web/Pwn/Crypto/Rev), scripts de exploit | todos (Web→injection/API; Pwn→`mobile_recon`/RE) |
| **HackerOne Hacktivity** | OK | relatórios reais (RCE, auth bypass, SSRF, IDOR) com metodologia | `idor_bola`, `ssrf_injection`, `sql_injection`, `xss_injection`, `admin_panel` |
| **InfoSec Write-ups** | BLOQUEADO (403) | cadeias de exploração, WAF bypass, labs | `sql_injection`, `xss_injection`, `cve_finder` |
| **r/bugbounty** | REDDIT | recon, bypasses, triagem, automação | `recon_passive`, `surface_discovery` |
| **r/SecurityCTF** | REDDIT | exploração binária, cripto, RE, desafios | `mobile_recon`, `hash_crack`, `jwt_attack` |

## 3. Análise de Malware, Blue Team & Threat Intel
| Site | Status | O que ensina | Agentes |
|---|---|---|---|
| **BleepingComputer** | OK (290KB) | resposta a incidentes, ransomware, infostealers, remoção | `evidence_curator`, `post_exploit` (defesa) |
| **MalwareTips** | BLOQUEADO (403) | análise comportamental, hardening, testes EDR/AV | `mitm_lab`/defesa |
| **Wilders Security** | BLOQUEADO (403) | segurança de endpoint, privacidade, threat hunting | defesa |
| **r/Malware** | REDDIT | triagem de amostras, PCAP, unpacking, RE de malware | `mobile_recon`, `evidence_curator` |
| **MISP Communities** | OK | IoCs, regras YARA/Sigma, CTI | `evidence_curator`, `cve_finder` |

## 4. Hardware Hacking, IoT, Firmware & RF/RFID
| Site | Status | O que ensina | Agentes |
|---|---|---|---|
| **IoTSec Forum** | OK (205KB) | firmware, UART/JTAG, desmontagem, CVE embarcado | novo `hardware_recon` (não existe ainda) |
| **r/hardwarehacking** | REDDIT | dump SPI flash, secure boot, shell em embedded | novo `hardware_recon` |
| **Proxmark3 (GitHub)** | OK (397KB) | RFID/NFC (Mifare/HID), criptoanálise, smart cards | novo `rfid_recon` |
| **r/RTLSDR** | REDDIT | SDR, análise de espectro, decodificação | novo `rf_sdr` |
| **Flipper Zero Forum** | OK (1.2MB) | firmware, sub-GHz, RFID/NFC, controle de acesso | novo `rfid_recon` |

## 5. Comunidades Brasil (pt-BR)
| Site | Status | O que ensina | Agentes |
|---|---|---|---|
| **Mente Binária** | BLOQUEADO (403) | RE, assembly/C, exploits, malware (pt-BR) | `mobile_recon`, `injection_misc` |
| **TabNews** | OK (71KB; bloqueou urllib mas curl 200) | discussões de AppSec/infra/arquitetura | referência geral |
| **OWASP Brasil** | 404 (URL mudou) | AppSec, traduções, projetos | `api_contract`, `session_posture` |
| **Hacking Club** | OK (301KB) | labs/formação de pentest/Red Team, CTF, CVE | todos |
| **r/secbr** | REDDIT | mercado, certificações, troca técnica pt-BR | referência |

## 6. OSINT, DFIR & AppSec
| Site | Status | O que ensina | Agentes |
|---|---|---|---|
| **Forensic Focus** | BLOQUEADO (403) | DFIR, artefatos, memória, ferramentas forenses | `evidence_curator`, `post_exploit` |
| **Security Stack Exchange** | BLOQUEADO (403) | Q&A rigoroso: cripto, AppSec, protocolos, RE | referência |
| **Bellingcat Resources** | OK (85KB) | OSINT: geolocalização, verificação, ferramentas | `osint_people`, `recon_passive` |
| **Trace Labs** | BLOQUEADO (403) | CTF OSINT ético | `osint_people` |
| **r/OSINT** | REDDIT | recon, busca avançada, correlação pública | `osint_people`, `recon_passive` |

## 7. Exploit DBs, Web Pentest & Linux
| Site | Status | O que ensina | Agentes |
|---|---|---|---|
| **Exploit-DB** | OK (174KB) | exploits públicos, shellcodes, papers (searchsploit) | `cve_finder`, `sql_injection`, `command_injection` |
| **PortSwigger Academy** | OK (116KB) | labs de SQLi, SSRF, XSS, desserialização, auth, etc. | `sql_injection`, `ssrf_injection`, `xss_injection`, `ssti_injection`, `deserialization`, `csrf_checks`, `open_redirect` |
| **Root-Me** | OK (bloqueou anti-bot no urllib; curl 200) | desafios App-System/Web/Crypto/Forensics/Rede | todos |
| **0x00sec** | OK (28KB, artigos) | exploits, RE, Linux low-level, malware (ex.: "ZIP Parser Differentials", "LBOFS: ptrace anti-debugging", "Linux remote stack overflow — bypass PIE/ret2plt") | `mobile_recon`, `post_exploit`, `injection_misc` |
| **Kali Forums** | BLOQUEADO (403) | suporte a ferramentas de pentest, wireless/hardware | referência |

## Lacunas que a lista revelou (agentes ainda não existem)
- `hardware_recon` (IoTSec, r/hardwarehacking, Flipper) — UART/JTAG/firmware/secure boot.
- `rfid_recon` (Proxmark3, Flipper) — RFID/NFC, Mifare, criptoanálise.
- `rf_sdr` (r/RTLSDR) — SDR/sub-GHz.
- `forensics` (Forensic Focus/MISP/BleepingComputer) — DFIR, YARA/Sigma, timeline.

## Plano de "treino" (inject nos agentes)
1. Para cada agente Web/injection acima, puxar 2–4 write-ups públicos (PortSwigger labs/HackerOne/CTFtime/0x00sec), extrair a **técnica** (não o payload de terceiro) e virar bloco `PLAYBOOK` no prompt.
2. Criar os 4 agentes das lacunas + registrar ferramentas (openocd, flashrom, UART/JTAG, proxmark3, rtl_sdr, autopsy/volatility 3, yara, sigma).
3. Registrar a lista de fontes no prompt do `evidence_curator`/`triage` como referência de consulta.
