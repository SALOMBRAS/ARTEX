---
name: web-auth
description: 'Invoke when testing authentication/session on an authorized web target: login, reset, MFA, OAuth, cookies.'
---

# Auth/Session

## Fluxo
1. Enumeração: resposta/tempo diferente para usuário existente; reset genérico.
2. Reset: token previsível, reuso, sem expiração, troca de e-mail.
3. MFA: bypass por resposta divergente, reuso de código, força bruta com lockout awareness.
4. OAuth: `redirect_uri`, `state`, `scope`, open redirect.
5. Cookies: `HttpOnly`/`Secure`/`SameSite`, session fixation, JWT (ver `jwt_attack`).
## Evidência
Fluxo passo a passo + request/response; conta de teste.
