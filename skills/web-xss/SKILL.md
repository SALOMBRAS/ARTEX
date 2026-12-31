---
name: web-xss
description: 'Invoke when testing XSS (reflected/stored/DOM) on an authorized web target.'
---

# XSS (web)

## Fluxo
1. Achar pontos de reflexão (HTML, atributo, JS string, JSON) com marcador único; `dalfox url URL --waf-evasion --mining-dom --deep-domxss`, `xsstrike -u URL`, `XSSer`.
2. Confirmar contexto: `<script>`, quebra de string, evento (`onerror`/`onload`), SVG/MathML.
3. Stored: postar em perfil/comentário/ticket e observar a tela (conta de teste); blind via `interactsh`.
4. DOM: achar sinks no JS (`innerHTML`, `eval`, `location`, `document.write`) e sources (`location.hash`, `postMessage`).
5. Bypass: encoding HTML/JS/URL, polyglot, case, sem parênteses (`alert\`1\``), JSON unicode.
## Evidência
PoC que executa sem ação de terceiros; request+response; hash.
