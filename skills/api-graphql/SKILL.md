---
name: api-graphql
description: 'Invoke for API/GraphQL testing: contract, mass assignment, BOLA/BFLA, introspection, rate-limit.'
---

# API / GraphQL

## Fluxo
1. Spec: `/swagger.json`, `/openapi.json`, `/api-docs`, `/graphql`; JS bundles; `kiterunner`.
2. `newman run`; `schemathesis run`; `dredd`/`restler`; `openapi-diff`; `swagger-vulnerability-scanner`.
3. GraphQL: `graphql_map` (introspecção), `clairvoyance` (sem introspecção), `graphql-cop`; alias/batch; mutations de admin.
4. Auth: BOLA/BFLA com 2 contas; mass assignment; falta de auth em headers; rate-limit (k6/hey em lab).
## Evidência
Request/response + diff_identity/hash.
