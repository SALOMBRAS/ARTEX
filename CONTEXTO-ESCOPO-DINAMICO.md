# Contexto — Remoção da trava "localhost" dos agentes ARTEX

Data: 2026-12-31

## Missão
Remover a restrição fixa de escopo "somente localhost/faixas privadas/allowlist" dos
agentes de pentest do ARTEX, passando a usar escopo dinâmico definido pelo operador na
tarefa/engajamento (qualquer host autorizado em contrato). Manter a validação real do
ARTEX (`task_scope` aprovado pelo operador) e o restante das regras dos agentes.

## Feito
- Backup dos prompts dos 54 agentes custom (ids >= 21):
  `artex/AGENTES-PROMPTS-BACKUP-2026-12-31.json` (estado anterior às mudanças).
- Banco Postgres do ARTEX (`docker exec artex-postgres-1 psql -U artex -d artex`):
  - 54 agentes (ids 21, 23-73, 75, 76) ganharam nova versão em `agent_prompts`
    (version+1, note `escopo dinamico por tarefa`, updated_by `opencode`) e
    `agents.current_prompt_id` atualizado.
  - Linhas `ESCOPO OBRIGATÓRIO...allowlist (lab: localhost...)` substituídas por
    `ESCOPO: ... qualquer host/domínio/IP/arquivo autorizado em contrato, sem restrição a
    localhost ou faixas privadas...`.
  - Referências `allowlist`/`lab/allowlist` nos prompts trocadas por
    `escopo autorizado da tarefa`.
  - Playbooks que usam 127.0.0.1 como exemplo de payload (ex.: SSRF) foram mantidos de propósito.
- `lab-agent/heavy_agent.py` e `lab-agent/pentest_agent.py`:
  - `host_allowed(host, allowlist, authorized="")` retorna `True, "authorized:<REF>"` quando
    `--authorized` ou env `ARTEX_AUTHORIZED` está definido; sem isso mantém o comportamento antigo.
- `artex/AGENTES-CATALOGO-50.md` (§9) e `artex/AGENTES-PENTEST-PLANO.md` (§7.1 e demais
  menções): escopo agora é dinâmico/por escopo autorizado da tarefa.
- `artex/PROMPT-ENGAJAMENTO-ESCOPO.md`: prompt padrão para colar junto com o link do cliente.

## Como validar
```bash
docker exec artex-postgres-1 psql -U artex -d artex -Atc \
 "select a.id,a.name,p.version,(p.template_text ~* 'ESCOPO OBRIGAT|allowlist') from agents a join agent_prompts p on p.id=a.current_prompt_id where a.id>=21 order by a.id;"
```
Esperado: nenhum true em `ESCOPO OBRIGAT|allowlist` (127.0.0.1 de payload SSRF não tem allowlist).

## Como usar no dia a dia
1. Criar a tarefa no ARTEX com a URL/escopo do cliente.
2. Garantir `task_scope` aprovado pelo operador (tela Escopo da Tarefa ou `POST /api/tasks/{id}/scope`).
3. Para os scripts standalone: `export ARTEX_AUTHORIZED="ENG-<cliente>"` (ou `--authorized ENG-<cliente>`).
4. Colar o prompt de `PROMPT-ENGAJAMENTO-ESCOPO.md` junto ao link.

## Pendências / próximos passos
- Rodar um teste real: criar tarefa com URL externa, aprovar escopo e confirmar que os
  agentes especialistas rodam sem `BLOCKED` e gravam `evidence.jsonl`.
- Revisar se algum agente dos 54 ainda tem limite textual de "somente lab" que incomode
  (não alterado nesta rodada: limites de dump/shell, brute force, destrutivos).
- Se quiser reverter: restaurar cada agente a partir de `AGENTES-PROMPTS-BACKUP-2026-12-31.json`
  inserindo nova versão em `agent_prompts` e apontando `agents.current_prompt_id`.

## Expansão de alto impacto (mesma data)
- 5 agentes novos criados no banco (agents/prompts) e no catálogo (§10):
  - `ad_attack` (id 77): AD/Windows, Kerberos, ADCS, BloodHound, DCSync, lateral.
  - `cloud_attack` (id 78): AWS/Azure/GCP/K8s/containers.
  - `exploit_helpers` (id 79): OOB/SSRF/ysoserial/JNDI/SSTImap/kiterunner/wpscan.
  - `mobile_dynamic` (id 80): MobSF/Frida/objection/drozer/jadx/apktool.
  - `pivot_post` (id 81): ligolo-ng/chisel/pivô/pós-exploração/serviços de rede.
- Prompt do orquestrador `lab_pentest_heavy` (agent 21) atualizado com a linha "alto impacto/expansão".
- `install-pentest.sh` ganhou seções 6-9 (apt/pipx/gem/go/clones) best-effort para a stack.
- Pendência: rodar `install-pentest.sh` (precisa de sudo/rede); validar um agente novo em task real.
