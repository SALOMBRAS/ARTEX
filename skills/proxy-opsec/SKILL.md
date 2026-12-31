---
name: proxy-opsec
description: "Invoke when routing authorized traffic through a proxy/VPN/Tor (own infra) for source-IP control, pivoting, or egress testing. Covers per-tool proxy flags and safe rotation."
---

# Proxy / OPSEC (infra própria)

Use somente proxy/VPN da sua infraestrutura (ProtonVPN, WireGuard, Tor, Cloudflare WARP, VPS seu). Nunca contas fake ou listas gratuitas de terceiros.

## Ferramentas e flag de proxy
- `httpx -proxy http://127.0.0.1:8080` · `katana -proxy` · `nuclei -proxy` · `subfinder` (env `HTTPS_PROXY`)
- `ffuf -x http://127.0.0.1:8080` · `feroxbuster --proxy` · `gobuster -proxy` · `wfuzz --proxy`
- `sqlmap --proxy=http://... --proxy-cred` · `ghauri --proxy`
- `dalfox --proxy` · `commix --proxy` · `curl -x socks5h://127.0.0.1:9050` · `wget -e use_proxy=yes`
- `proxychains4 -q comando` (config em `/etc/proxychains4.conf`)
- `mitmproxy -p 8080` (captura) · `chisel`/`ligolo` (pivô)
- env global: `export HTTP_PROXY=http://127.0.0.1:8080 HTTPS_PROXY=... ALL_PROXY=... NO_PROXY=localhost,127.0.0.1`

## Rotação limpa (lab/escopo)
1. Lista propria de saídas (VPN/WARP/Tor/VPS): testar IP com `curl -x ... https://api.ipify.org`.
2. Rotação manual por comando (1 proxy por execução) — evitar trocar a cada request.
3. Registrar IP de saída + horário no evidence.jsonl (correlacionar logs do alvo).
4. Parar se o proxy cair ou mudar de país e quebrar o escopo (geofence).
5. Tor: `torsocks comando` (SOCKS 9050) — lento; não usar em fuzz pesado.

## OPSEC
- Não usar UA fixo estranho; alinhar UA do navegador.
- VPN kill-switch quando disponível; verificar vazamento de DNS/IPv6.
- Nunca expor credenciais no proxy (--proxy-cred só em infra sua).
