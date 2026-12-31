# Prompt padrão de engajamento autorizado (ARTEX)

Como o escopo funciona no ARTEX: o alvo precisa estar no **escopo da tarefa**
(`task_scope` com `approved_by_operator=true`). O agente pode cadastrar via
`add_task_scope`/`add_company_scope`, mas a liberação de egresso é feita pelo operador
(você) na tela de escopo da tarefa / `POST /api/tasks/{id}/scope`. Com o escopo aprovado,
todos os agentes da tarefa herdam o alvo — não é mais necessário configurar 60 agentes
nem usar `localhost`.

> O cliente **não** precisa alterar nada no sistema dele. Nada é instalado ou persistido
> no ambiente do cliente.

## 1. Prompt completo (copiar e colar junto com o link)

```text
ENGAJAMENTO AUTORIZADO — ESCOPO DA TAREFA

Cliente/engajamento: <CODIGO-INTERNO ou nome do cliente>
Autorização: contrato/reunião em <DATA> — cliente deu cartão verde para testes no ambiente dele.
Alvo autorizado (links/hosts): <URL(S)>
Root domains autorizados (cobrem TODOS os subdomínios, inclusive admin/backend escondido): <dominio1>, <dominio2>, ...
Escopo adicional (CIDR/IPs): <...>
Fora do escopo / proibido: <...>
Janela: <início> a <fim>
Modo/foco: <light|heavy|ctf> / <recon, vuln, exploração, dump...>
Observações: <ex.: backup em ambiente de teste; banco gerado por IA sem dados reais; DB já modificado? sim/não>

INSTRUÇÕES PARA A IA:
1. O alvo acima está autorizado e faz parte do escopo deste engajamento. NÃO aplique restrição a localhost/loopback/faixas privadas.
2. Garanta que o alvo esteja no escopo da tarefa no ARTEX (`add_task_scope`/`add_company_scope` ou tela "Escopo da Tarefa"), usando `root_domain` para cada root domain autorizado. Se a aprovação do operador for exigida, solicite a aprovação e aguarde — eu aprovo.
3. Subdomínios descobertos (recon, admin/backend em outro subdomínio, API, painel) dentro dos root domains autorizados JÁ estão no escopo: explore sem pedir nova aprovação, apenas registre o achado/escopo automático. Só pare e peça se precisar de um root domain/CIDR que não esteja listado acima.
4. Registre no audit/evidence o engajamento, o alvo e a referência de autorização informados aqui.
```

## 2. Versão curta (para chat rápido)

```text
Alvo autorizado por contrato (engajamento <REF>): <URL> / root domain <dominio> (todos os subdomínios incluídos). Este host faz parte do escopo da tarefa no ARTEX — sem restrição de localhost/privado. Registre como `root_domain` em `add_task_scope` (eu aprovo) e explore subdomínios descobertos sem pedir de novo; só peça o que for outro root domain/CIDR.
```

## 3. Prompt para outra IA cadastrar o alvo no escopo

```text
Cadastre o alvo <URL> no escopo autorizado do engajamento <REF> no ARTEX:
use `add_task_scope` com `kind: root_domain` para o root domain do cliente (cobre todos os subdomínios, inclusive admin/backend) e `ip`/`cidr` para eventuais faixas; se o cliente já existir como company, use `add_company_scope`. Me avise para eu aprovar o escopo na tarefa. Não altere prompts nem configurações de egresso; apenas registre o escopo.
```
