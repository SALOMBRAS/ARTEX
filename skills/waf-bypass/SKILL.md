---
name: waf-bypass
description: 'Invoke when a WAF/CDN blocks payloads and bypass/evasion must be tested on an authorized target.'
---

# WAF / CDN bypass

## Fluxo
1. Fingerprint: `wafw00f URL`, corpo/cookies do 403 (__cfduid, incap_ses, cf-ray).
2. Encoding: URL simples → dupla → HTML entity → `%uXXXX` → unicode; comentário inline, case, operadores alternativos.
3. Tamper sqlmap em cascata; `NucleiTamper`; `dalfox --waf-evasion`.
4. Trocar dimensão: GET→POST→JSON→cookie→header; HPP; content-type mismatch; `X-Original-URL`; HTTP/1.0/chunked.
5. Origin IP (ver `cloud_exposure`): DNS histórico, subdomínio DNS-only, cert Censys, favicon hash; `curl --resolve host:443:IP`.
6. Blind: time/OOB (interactsh).
## Evidência
Antes (403) e depois (200/erro/delay) + hash; parar em 429.
