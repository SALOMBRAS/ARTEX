---
name: web-idor-admin
description: 'Invoke when testing IDOR/BOLA and admin-panel access control on an authorized web target.'
---

# IDOR / Admin

## Fluxo
1. Duas contas próprias (A e B), `diff_identity`; mapear ids em URL/body/header.
2. Trocar id A→B em pedido/perfil/endereço/cupom/ticket; testar sequenciais e UUID.
3. Admin: paths `/admin /painel /gestao /backend /operator /cp /dashboard /manage`; bypass 403 por método, path (`/%2e/admin`, `/admin/../admin`, `//admin`, `/ADMIN`), headers (`X-Original-URL`, `X-Rewrite-URL`, `X-Forwarded-For`).
4. Mass assignment de `role/is_admin`; JWT claims (ver `jwt_attack`).
## Evidência
Prova mínima (1 objeto seu), request/response, hash.
