---
name: web-business-logic
description: 'Invoke when testing business logic / checkout / coupon / gateway on an authorized web target.'
---

# Business Logic

## Fluxo
1. Quantidade/preço: qty negativa/0/huge, preço injetado, `expected_total` divergente, moeda/país.
2. Cupom: empilhamento, reuso, validade, produto errado, cupom de outra conta.
3. Race: 2 abas/concor­rência no mesmo recurso (cupom/saldo/pedido).
4. Gateway: webhook sem assinatura, callback forjado, replay, status de pedido.
5. Documentar número (ex.: "1 de 10 tentativas passou").
## Evidência
Antes/depois do total/status + request; só valor de teste.
