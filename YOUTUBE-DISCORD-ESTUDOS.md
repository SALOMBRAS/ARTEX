# YouTube + Discord (YuriRDev / WebSec Brasil) — estudos e técnicas

## 1. Vídeo: "Todos os Ataques Hackers Mais Perigosos Explicados em 19 Minutos (WEB)"
Canal: **Geraldo Alcantara - Cybersecurity** · `youtube.com/watch?v=BfZkV40fMYs` · duração 19:06.
Descrição: simulação em loja fictícia; 12 ataques contra sites explicados sem programar; recomenda o livro *Real-World Bug Hunting* e o treinamento Pentest Web Profissional (gaoffsec.com.br).

Capítulos (como no vídeo):
| Tempo | Capítulo | O que é, em uma linha |
|---|---|---|
| 0:00 | Um notebook de R$ 5.000 por R$ 1 | gancho: preço manipulado no carrinho/checkout |
| 0:29 | 1. Brute Force | tentar senhas/credenciais repetidamente contra login/API |
| 1:30 | 2. Credential Stuffing | reutilizar login:senha vazados de outros sites |
| 2:45 | 3. XSS | injetar script em input que outra pessoa/navegador executa |
| 4:12 | 4. CSRF | forçar o usuário logado a executar ação sem perceber |
| 5:38 | 5. IDOR | trocar o ID do próprio recurso e acessar o de outro usuário |
| 7:17 | 6. SQL Injection | manipular consultas via parâmetro (auth bypass, dump) |
| 8:56 | 7. Business Logic Abuse | abusar regra de negócio (cupom, preço, quantidade, limite) |
| 10:32 | 8. Mass Assignment | enviar campos extras (is_admin/role/saldo) e o backend aceitar |
| 12:08 | 9. Path Traversal | `../../` para ler arquivos fora da pasta web |
| 13:32 | 10. File Upload | subir arquivo executável/extensão perigosa |
| 14:46 | 11. SSRF | fazer o servidor requisitar URL interna/metadata |
| 16:15 | 12. O mais sinistro de todos | cadeia/conclusão do vídeo (o ataque encadeado) |
| 17:55 | O que os 12 têm em comum | validação no cliente/confiança excessiva no input |

## 2. Canal @YuriRDev — vídeos (30, via oEmbed)
Temas recorrentes: hacking de golpes, "você não sabe X" (DNS, captchas, autenticação, criptografia),
pentest em sites próprios/terceiros (com autorização), CTF, honeypots, dados/privacidade, Discord/OSINT.

Lista: VOCÊ NÃO SABE DNS · HACK3ANDO PELO SOM DO TECLADO · H4CK3ANDO UM GOLPISTA · INVESTIGANDO CANDIDATOS PELO TSE · H4CK3EI O SITE DO BUZEIRA · VOCÊ NÃO SABE CAPTCHAS · HACKEEI MILHARES DE SITES (pelo github) · H4CK3ANDO A BL4ZE (matematicamente) · HACK3ANDO GOLPES DE C4RTÃO · H4CK3ANDO CAMERAS · VOCÊ NÃO SABE AUTENTICAÇÃO · H4CK3ANDO Servidores de Minecraft · 1 HACKER VS 4 VIBECODERS · H4CK3ANDO O Club Penguin · H4CK3ANDO GOLPES do TikTok · Desafiei H4CK3RS a invadirem meu site (2x) · H4CK3EI O CURSO DO RUYTER · Hackeando Golpes 1/2/3 · Você está VENDENDO seus DADOS · RECRIEI o Akinator · Corrigindo o FALSO H4CKER · Estou te vigiando no Discord · VOCÊ NÃO SABE CRIPTOGRAFIA · Como COMEÇAR no Hacking · HoneyPots: faça hackers de otários · Lucas Montano hackeei seu jogo · Como hackeei MIL casas.

## 3. Discord "WebSec Brasil 🎄" (servidor 1356269887747526899) — lido pela sessão aberta
Estrutura: INFO (regras, tickets, anúncios, como-começar-em-cyber) · EVENTOS (últimos-eventos, comunicação, palco) ·
CHATS (chat-geral, memes, level-up) · ESTUDOS (ferramentas, dúvidas, notícias-e-papers, forum) · CALLS (voz: programando, CTF, estudando; privados level 10/20).

**Canal 「🔨」ferramentas (mensagens recentes)**
- Pedido "ferramenta pra testar API, além do Burp Suite" → recomendação **Caido** (caido.io, "intercept, replay, automate web security testing", disponível no Kali) e **Burp Suite**.
- Projeto compartilhado: **Kazumi** (github.com/zaureliu/Kazumi) — assistente de IA local-first para Windows (voz, pesquisa web, engenharia de hardware, operação do desktop).

**Canal 「🤔」como-começar-em-cyber (tópicos do fórum)**
- **Como é trabalhar em um SOC e como começar** (BEZERRA DA SEC): pilares (pessoas, processos, tecnologia; SIEM/EDR/SOAR), modelos de SOC, times.
- **Conheça os teams da cibersegurança**: Red Team (ofensivo autorizado), Blue Team (defesa), Purple Team, Threat Hunting.
- **Web security** (Aky): fundamentos — Redes (Tanenbaum), Sistemas Operacionais (Tanenbaum/Bos), Programação (Eloquent JavaScript; HTML/CSS/JS/SQL/HTTP); plataformas gratuitas (PortSwigger Web Security Academy é a principal; Trilhas/Grátis) e pagas; "como estudar de verdade" (teoria+prática+revisão).
- **Como começar em PWN**: pwn.college (ASU, grátis: assembly, reverse, shellcode, memory corruption, ROP, race conditions) → HTB Labs/challenges.
- **Aulas de Redes essencial para CyberSecurity**; **CTF [App live, 3 flags: Django/PostgreSQL]** (alvo real feito com IA: dado de outro usuário, dado escondido no banco e 3ª flag — falar falha só no privado); **The Secure Mindset** (base de conhecimento OSINT em Obsidian); **MEGAs/Drives de cursos abandonados**; **Rust**.

## 4. Como isso integra ao nosso plano por ferramenta
- Os 12 ataques do vídeo mapeiam direto nos nossos agentes: `cred_brute`, `xss_injection`, `csrf_checks`, `idor_bola`, `sql_injection`, `business_logic`, `priv_esc_web`(mass assignment), `lfi_rfi`, `upload` (criar agente), `ssrf_injection`.
- Discord confirmou trilha: PortSwigger Academy → labs → CTF (HTB/pwn.college para pwn) e ferramenta nova para API/HTTP: **Caido** (adicionar ao catálogo e ao `api_contract`/`proxy_traffic`).
- Falta criar `upload_injection` (file upload) que apareceu no vídeo e não está nos 49 agentes.
