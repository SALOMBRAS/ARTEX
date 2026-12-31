---
name: web-upload
description: 'Invoke when testing insecure file upload on an authorized web target.'
---

# File Upload

## Fluxo
1. Mapear endpoint e validação (extensão, content-type, tamanho, magic bytes, auth).
2. Extensões/bypass: `.php`, `.php5`, `.phtml`, `.phar`, `.jsp`, `.aspx`, `.svg`, `.html`; dupla extensão, `%00`, `.htaccess`, trailing dot/slash.
3. Content-Type forjado, magic bytes (`GIF89a` + php), polyglot.
4. Path traversal no filename; SVG com XXE/JS; ZIP (zip slip); XML.
5. Verificar URL do arquivo e execução; registrar hash.
## Evidência
Endpoint, tentativa que passou, URL, hash; só arquivo-sonda.
