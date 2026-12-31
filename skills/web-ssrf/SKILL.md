---
name: web-ssrf
description: 'Invoke when testing SSRF on an authorized web target: URL/fetch/import params, OOB callbacks, cloud metadata.'
---

# SSRF (web)

## Fluxo
1. Achar parâmetros de URL/fetch/import/webhook; primeiro callback OOB (`interactsh-client`, requestbin/ceye).
2. Testar scheme: `http`, `https`, `file://`, `dict://`, `gopher://`.
3. Bypass blacklist: `127.1`, `0x7f000001`, `2130706433`, `[::1]`, `@`, redirect próprio, DNS rebinding.
4. Serviços internos: gopher → Redis/MySQL/FastCGI (`gopherus`); cloud metadata 169.254.169.254 (AWS IMDSv2 precisa header `X-aws-ec2-metadata-token`).
5. Blind: só DNS/HTTP OOB; sem callback = time-based.
6. Pivô: sem OOB → `cloud_exposure` (origin), `cloud_attack` (metadata).
## Evidência
Callback com timestamp + request original; hash.
