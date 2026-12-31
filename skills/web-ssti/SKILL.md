---
name: web-ssti
description: 'Invoke when testing Server-Side Template Injection on an authorized web target.'
---

# SSTI

## Fluxo
1. Detectar engine: `{{7*7}}`, `${7*7}`, `<%= 7*7 %>`, `*{7*7}`, `#{7*7}`, `{{7*'7'}}` (Jinja/Twig).
2. Ferramentas: `SSTImap -u URL` (sucessor do tplmap), `tplmap`, `ssti_map`.
3. Confirmar execução: matemática → leitura de objecto/variáveis → RCE só no escopo.
4. Bypass blacklist: `attr()`, `request.application.__globals__`, `join`, encoding, `config`.
## Evidência
Payload + resposta; sem RCE persistente.
