# Roadmap

Cada fase termina com algo usável no dia a dia. Nada da fase N+1 entra antes de a fase N estar pronta.

## Fase 0 — Fundação: terminais em painéis

**0a. Prova de emulação (prazo: 1–2 semanas).** O maior risco do projeto: em Go, a emulação VT é menos madura que em Rust. Esta fase responde se Go serve, e o código é escrito para ser mantido se passar: pacotes `pty`, `pane`, `layout` e `app`, tudo num processo só, ainda sem daemon.

Biblioteca VT escolhida para a prova: `github.com/charmbracelet/x/vt`, com renderização por `github.com/charmbracelet/ultraviolet` (ver ADR-008 em [decisoes.md](decisoes.md)).

Critérios, todos com a configuração do próprio usuário (zsh, oh-my-zsh, plugins e prompt como estão no `~/.zshrc`; o noct não reimplementa nada disso):

1. zsh em 2 painéis lado a lado, em 2 tabs.
2. Prompt do powerlevel10k correto, incluindo prompt da direita e ícones de Nerd Font.
3. Sugestão cinza do `zsh-autosuggestions` e menu de completar desenhados corretamente.
4. Redimensionar a janela sem quebrar o layout nem o conteúdo dos painéis.
5. `cat` de um arquivo de 100 MB num painel: a tela acompanha, e digitação e `Ctrl+C` continuam respondendo durante a saída.
6. Desejável: Claude Code, vim e htop utilizáveis num painel.

Resultado: **Go serve**, confirmado pelo mantenedor (ADR-011 em [decisoes.md](decisoes.md)); as correções de vazão das bibliotecas ficam em `third_party/` (2,5 → 7,6 MB/s). Critérios 1–4 e a resposta da entrada no critério 5 passaram; a vazão de saída (~2 MB/s) ficou abaixo do esperado por causa das bibliotecas, com causas e correções identificadas. Se falhar em 1–5 e não houver correção viável na biblioteca, reavaliar a linguagem (Rust com `alacritty_terminal` é o plano B).

**Workspace utilizável (feito junto da 0a).** Home com o corvo quando não há tabs; modo noct persistente para navegar, com popup de comandos; tabs como contêineres de painéis, que fecham com o último painel (ADR-019), preenchidas por painéis de terminal (`p`) ou de scripts (`s`); `Tab`/`Shift+Tab` e setas atravessando a borda da tab; mover painéis entre posições e tabs; renomear tabs; config (`prefixo` + `c`, hoje `prefixo` + `,`) com tecla prefixo, tema e fundo, salvo em `config.toml`; e o scripts panel como porta de entrada das fases 1 e 2 (ver [tui.md](tui.md)).

**Imagens nos painéis (antecipado da fase 5).** Programas que usam o protocolo gráfico do kitty, como o fastfetch, mostram imagens nos painéis quando o terminal de fora é o kitty ou o Ghostty (ADR-014).

**0b. Daemon.** Pacotes `ipc`, `daemon`, `client` e `logstore`: processos continuam rodando com a TUI fechada (`prefixo` + `d` desconecta, `noct` reconecta, `noct quit` encerra), a saída de cada terminal fica gravada em disco, e `prefixo` + `[` rola o histórico do terminal com foco (ADR-017). **Concluída.**

## Fase 1 — Scripts

A primeira base usável: uma biblioteca de scripts com notas (ver [scripts.md](scripts.md) e ADR-018).

- Adicionar, editar e remover scripts pela TUI; cada script é um arquivo YAML com um `notes.md` ao lado.
- Versão de cada programa mostrada na lista, ou `(not found)`.
- Invocações salvas com parâmetros perguntados na hora, lembrando os últimos valores.
- `prefixo + ?` mostra a ajuda do programa em primeiro plano no painel com foco.
- Busca fuzzy (`prefixo` + `Space`) sobre scripts, ações e tabs.
- `noct run`, `noct ls`, `noct check`.

**Concluída.** Além do previsto: pastas de scripts, execução em painel com código de saída, formulário por partes, busca, ajuda por programa, mouse, tiling como o i3 e painéis flutuantes.

**Pronto quando:** um teste repetitivo real da empresa vira um script com notas, roda com parâmetros diferentes pelo formulário e pode ser re-executado em uma tecla.

## Fase 2 — Fluxos

Encadear scripts num editor visual (ver [fluxos.md](fluxos.md)).

- Editor visual na TUI: fluxograma vertical com blocos de script, `se / senão`, repetição e espera.
- Repetição por intervalo (`every`), até uma condição (`until`) ou N vezes (`times`), sempre com limite de segurança.
- Capturas de saída por regex, reutilizadas nos passos seguintes.
- Triggers: manual, cron, mudança de arquivo, fim de outro fluxo; desligados até o usuário habilitar.
- Histórico e **calendário de execuções**: o mês com os dias coloridos por status; escolher um dia lista as execuções, e escolher uma mostra o log completo passo a passo, sem sair da view.

**Implementada; falta a confirmação do mantenedor pelo critério abaixo, num teste real.** Feitos: o inspect (`prefixo` + `i`) com o fluxograma montado pelas teclas, arrastável e com zoom; `script`, `run`, `if/else`, `repeat` (`times`, `until` com `max`, `every`), `wait`, capturas e `expect`; `noct flow run`; a view de logs com o calendário (`prefixo` + `v`), com limites de idade e tamanho dos logs (ADR-028, ADR-029); inserção exata pelas setas do fluxograma (ADR-030); variáveis com painel de escopo, avisos, busca ao digitar, `outputs` nos scripts, saída nos resultados e teste de trechos com `t` (ADR-031); triggers `cron`, `watch` e `after` disparados pelo daemon, adicionados pelo inspect (`T`) e habilitados por máquina (`o`, `noct enable`); `on_fail: ask`; passos em painel próprio (`pane: new`, `background`); abrir uma execução do calendário no fluxograma (`i`) e filtrar os logs (`f`) (ADR-032); params com tipo e o formulário `p`, e os passos `prompt`, `set` e `unset` (ADR-034).

**Próximo no inspect (ADR-062):** editar um passo existente num formulário, em vez do YAML; menus para `with`, `capture`, `expect`, `on_fail`, `timeout`, `pane`/`background`, o `id` e o `every`/`max` do `repeat`; definir os params do fluxo (nome, tipo, padrão, obrigatório); editar e remover triggers; renomear e duplicar fluxos; mover um passo para dentro e para fora de `if` e `repeat`; desfazer; e o visual do fluxograma.

**Tela de fluxos (pedido do mantenedor, 2026-11-11; feita, ADR-065 a ADR-068).** Em ordem, cada uma com testes, docs e commit:

1. **Campos de texto:** o item selecionado muda só a cor do texto, sem fundo; o cursor é uma célula com o fundo de destaque, sem caractere inserido no meio do texto. Vale para todo campo.
2. **Setas e caixas:** linhas mais limpas, que a FiraCode desenha bem (`│`, `╭╮╰╯`, ponta `▾`), e setas para baixo mais longas, com espaço para a animação.
3. **Adicionar sem os `+`:** os vãos entre os cartões saem; `a` adiciona logo abaixo do passo selecionado, e o topo de cada lista (o `start`, o `yes`/`no` de um `if`, a entrada de um `repeat`) é selecionável para adicionar acima de tudo.
4. **Mover e trocar de lugar:** `J`/`K` atravessam `if` e `repeat`, entrando e saindo deles como numa linguagem; `m` liga o modo de mover com as setas; arrastar com o mouse solta o cartão onde ele cai.
5. **Desfazer e refazer:** `z` e `y`, por fluxo, sobre cada mudança feita no inspect.
6. **Execução ao vivo:** o passo que roda fica destacado, e três bolinhas de tamanhos e cores diferentes descem pela seta até o próximo cartão, em laço contínuo, enquanto ele roda.
7. **Tipos de parâmetro:** adicionar um param mostra todos os tipos (texto, número, sim/não, escolha, caminho, segredo) e pede o que cada um precisa.
8. **Variáveis:** autocompletar ao digitar `{{.`; nomes curtos (`{{.output}}`, `{{.passed}}`) além de `{{.steps.<id>.…}}`; escopo de bloco, como numa linguagem: um `if`, um `repeat` ou uma função mudam uma variável que já existe fora, e as novas somem no fim do bloco, a não ser que ele as exporte com outro nome.
9. **Funções:** passos reutilizáveis num arquivo próprio, com params e retornos, chamados por `call:` em qualquer fluxo; editar uma muda todos os que a chamam, e o inspect mostra quem chama cada uma.
10. **Agente:** um passo `agent:` com um prompt que roda um agente de linha de comando do usuário (`claude -p`, `ollama run`, `opencode run`, ou um comando próprio) e devolve a resposta, opcionalmente uma entre `choices`, para os passos seguintes decidirem.
11. **MCP:** as ferramentas leem e rascunham funções, passos de agente, tipos e o escopo novo, com a mesma política de aprovação.

**Editores no painel (pedido do mantenedor, 2026-11-24; ADR-071, na branch `feat/flow-editor`).** Os params numa tabela, um por linha em colunas, e cada passo num formulário, os dois no lugar do fluxograma e sem travar o noct, com as variáveis do escopo e exemplos ao lado; tipos `boolean`, `option`, `list` e `object` (JSON com recursão); nomes curtos em toda lista e o aviso de escopo; sem o `Ctrl+T`, e dicas numa linha só. Depois, a pedido também: navegar com `hjkl` e editar com `Enter` ou clique, menus e listas com filtro embaixo da célula (as opções de um `option` com a padrão marcada, os itens de um `list`), `+ add param`, mover (`J`/`K`), remover (`Ctrl+Delete`), desfazer (`Ctrl+Z`/`Ctrl+Y`), a ordem dos params guardada, `v` para esconder a ajuda e o fluxo `demo-params`. Com isso saem do "Próximo no inspect" acima: editar um passo existente num formulário (menos o script, ainda em YAML), os `every`/`max` do `repeat` e definir os params do fluxo.

**Pastas e onde parou (pedido do mantenedor, 2026-11-25; ADR-072, na mesma branch).** Scripts, fluxos e funções em pastas dentro de pastas, lidas pelo mesmo código (`internal/tree`) e listadas pela mesma árvore no scripts panel e no inspect, com as funções na pasta `ƒ functions`; o nome de um fluxo numa pasta é o caminho (`ops/deploy`). O inspect abre no último fluxo, e a sessão lembra o fluxo e o script de cada painel.

**`$nome` nos templates (pedido do mantenedor, 2026-11-25; ADR-073, na mesma branch).** `$nome`, `$passo.campo` e `$obj.campo` leem valores; só os nomes do fluxo, o resto é do shell; numa linha `run`, escapados conforme as aspas, sem `{{quote}}`.

**Expressões no lugar de `{{ }}` (pedido do mantenedor, 2026-11-25; ADR-074, na mesma branch).** `if`, `until`, `switch` e `each` são expressões com nomes soltos (`login == expected and not ok`), operadores, lambdas e funções, num parser próprio (`internal/expr`); os textos leem `$nome`, `$f(…)` e `${…}`; `{{ }}` sai dos fluxos, sem compatibilidade, e `params:` vira `variables:`. Falta decidir os scripts, que mantêm `params` e `{{quote .nome}}`.

**Execuções fora de vista, debug e o inspect sem caixas (pedido do mantenedor, 2026-11-27; ADR-077, na branch `feat/background-runs-debug`).** Cada fluxo tem um terminal, que existe antes de rodar: `r` roda nele, fora de vista, `t` o mostra no lugar do fluxograma e `T` o espelha num painel; `b` marca um passo que pausa a execução até `Enter`; `X` testa e o retry vai para o formulário do passo; as áreas do inspect se separam por linhas, dobram com um clique e têm o tamanho arrastável. Em seguida (2026-11-29, branch `fix/inspect-navigation`), a seleção do fluxograma anda pelo fluxo, e não pela tela, e `c` a centraliza; `J`/`K` não cruzam mais de um ramo para outro, e `H`/`L` levam o passo ao ramo do lado.

**Passos ao mesmo tempo (pedido do mantenedor, 2026-11-29; ADR-078, na branch `feat/parallel-async`).** `parallel` com raias, `repeat each` com `parallel: N` e `async` com `await`, cada parte numa cópia dos valores, juntada na ordem escrita.

**Pronto quando:** um teste de ponta a ponta com várias etapas é montado sem editar YAML à mão, roda sozinho por cron, para no passo certo em caso de falha, e a execução de ontem é encontrada pelo calendário.

## Fase 3 — IA (MCP)

**Implementada antes da confirmação da fase 2, a pedido do mantenedor (ADR-033).** `noct mcp` com todas as ferramentas de [mcp.md](mcp.md); política, popup do MCP (`prefixo` + `y`: aprovações, clientes conectados, comandos para adicionar o noct a cada IA), rascunhos com `P`/`noct promote` e auditoria. Falta a confirmação pelo critério abaixo.

Pacotes `mcp` e `policy` (ver [mcp.md](mcp.md)).

- A IA lista e lê scripts e fluxos com suas notas.
- A IA cria fluxos como rascunho a partir de prompts; o usuário revisa e promove.
- A IA executa e lê resultados **estruturados**: status por passo, exit codes, durações, capturas e o caminho percorrido pelos `se` e repetições, além de busca nos logs.
- View de Aprovações para ações que exigem confirmação; log de auditoria.

**Pronto quando:** o Claude, num painel, cria um fluxo como rascunho, o usuário promove, e o Claude o executa, lê o resultado estruturado e corrige um passo que falhou, sem nenhum comando arbitrário rodar sem aprovação.

## Fase 4 — Removida

A instalação de pacotes saiu do plano (ADR-062): o noct não mostra, não recomenda e não instala programas de fora. Cada usuário instala as próprias ferramentas e as chama em painéis, por binds próprias (ADR-057). A numeração das fases fica como estava.

## Fase 5 — Polimento

Imagens em outras views do noct (as das notas dos scripts já entraram: kitty e Ghostty em resolução cheia, meios-blocos nos outros), temas, layouts salvos, notificações e os itens de qualidade de vida em [tui.md](tui.md). Itens pequenos de polimento podem entrar antes, em qualquer fase. Já antecipados: terminal novo no diretório do painel com foco (ADR-048), temas editáveis e por sessão ([temas.md](temas.md), ADR-049, ADR-050), cores por painel e por tab (ADR-051), templates de tab ([templates.md](templates.md), ADR-052), duplicar o terminal com foco (`prefixo` + `D`), a pasta no título do shell sem título próprio (`zsh · ~/proj`), templates de projeto (`.noct/templates/`, comandos sempre perguntados) e `noct new --template`, filtrar a saída de um painel por regex (`f` rolando), abrir URLs e caminhos com `Ctrl` + clique, levar tema, config e teclas para outra máquina (`noct export`/`noct import`, com QR code, ADR-064), importar temas do kitty, Ghostty e base16, a paleta ANSI do tema nos painéis (`[ansi]`, com `background = theme`; [temas.md](temas.md)), o aviso ao fim de uma execução fora de vista (notificação do sistema, OSC 9 ou sino; [fluxos.md](fluxos.md)), animações ([animacoes.md](animacoes.md), ADR-053) e o instalador ([instalador.md](instalador.md), ADR-056 a ADR-058).

**Animações (antecipado, ADR-062).** Feitos: fade só na cor do texto, fechar sumindo aos poucos, sem o corte no último quadro, e os efeitos `dissolve` (ordem aleatória) `wipe` (de um lado ao outro), `grow` (do centro para fora) `slide-left` e `slide-right` (entram e saem por uma borda, como uma gaveta) e `shine` (um brilho que atravessa o texto). O hover leva nomes de tab, títulos de painel e linhas das listas da cor normal à de selecionado. Ver [animacoes.md](animacoes.md).

**Releases e atualização (antecipado, a pedido do mantenedor; ADR-047).** Cada tag `vX.Y.Z` publica uma release no GitHub com os binários de Linux e macOS e o changelog do `CHANGELOG.md`; o noct mostra a versão na barra de tabs, avisa de uma nova, mostra o changelog (`prefixo` + `c`) e se atualiza quando o usuário pede, também por `noct update`. A primeira é a v0.1.0, o primeiro beta.

### Ideias para depois

Sem compromisso nem ordem:

- **Painéis web** para o que o `noct export` gera (ver um tema, montar um config e levar com o QR), como o mantenedor sugeriu.
- **Diretório e comando por terminal no template** (hoje os terminais abrem no diretório herdado).
- **OSC 7** como segunda fonte do diretório, para o macOS e para saber quando ele é de outra máquina.
- **Painéis sem foco esmaecidos**, estilo de borda no tema (fina, arredondada, grossa, nenhuma), ícone por tipo de painel no título.

## Fase 6 — Plugins

Ferramentas que o usuário já instalou, ligadas ao noct por um manifesto: como abrir, teclas, ações e o conteúdo que vem com elas (ver [plugins.md](plugins.md) e ADR-079). O noct continua sem mostrar, recomendar ou instalar programas (ADR-062).

1. **Básico do nível 1:** leitura do `plugin.yaml`, versão ou `(not found)`, `run` com contexto (`$cwd`, `$selection`, `$file`) e lugar (`float`, `pane`, `tab`), e a view Plugins com formulários.
2. **Ações em todo lugar:** cada ação na busca, nas binds, nos passos de fluxo e no MCP.
3. **Teclas:** tradução e `passthrough` por ferramenta.
4. **Nível 2:** pacotes com scripts, fluxos, funções, binds sugeridas, modelos de config e o tema do noct passado à ferramenta.
5. **Passos de tela:** `send_keys` e `wait_screen` nos fluxos, e um seletor em TUI (gum, fzf, yazi) como entrada de fluxo.
6. **Nível 3:** o socket local com as operações do MCP e permissões por mod.
7. **Compartilhar:** importar plugins de pastas e repositórios git.

**Pronto quando:** lazygit, dante e uma ferramenta em Rust ou Python, instaladas pelo usuário, são ligadas e abertas pela view Plugins sem editar YAML; o `Ctrl+Space` do dante chega a ele pela tradução sem tirar o prefixo do noct; e uma ação do dante roda num fluxo e pelo MCP.

## Dívida técnica

O que a revisão de novembro de 2026 achou e não corrigiu, por pedir uma decisão de design ou mais que uma correção pontual. As correções feitas estão no `CHANGELOG.md`, no ADR-060 e no ADR-061.

**Segurança e correção**

1. **Params do `run` como texto no template.** Desde o ADR-060 o `run` com `params` pede aprovação, mas os valores ainda entram no comando renderizado para `sh -c`. Passá-los como variáveis de ambiente (`"$pattern"`) ou argumentos posicionais fecha a injeção sem depender da aprovação; muda o formato dos scripts e pede ADR próprio. O ADR-063 tratou só dos params lidos do ambiente (`from: env:`) e deixou essa mudança de formato fora; o `{{quote …}}` cobre quem precisa.
2. ~~**Saídas de passos em `run:`** entravam cruas no shell sem `{{quote …}}`.~~ Resolvido nos fluxos pelos ADR-073 e ADR-074: cada `$` sai escapado onde cai. Falta o mesmo nos scripts, junto com o item 1.

**Dependências**

3. **`golang.org/x/sys`** fica na v0.41.0, com o GO-2026-5024, que só afeta o Windows (o noct não compila para ele) e não é alcançável. A v0.44.0, a primeira corrigida, exige Go 1.25, e subir o `go 1.24.2` do `go.mod` só por ela tiraria quem instala com `go install` num Go 1.24. Sobe junto com a próxima mudança de versão do Go.

## Riscos

| Risco | Impacto | Mitigação |
|---|---|---|
| Emulação VT em Go insuficiente | Alto: bloqueia o projeto em Go | Fase 0a antes de tudo; plano B é Rust |
| Travamento com saída de alta vazão | Médio | Interpretar sempre, desenhar no máximo ~60 quadros/s e só o visível; contrapressão do PTY |
| Editor visual consumir o projeto | Alto | Fluxograma vertical estruturado, sem canvas livre; YAML continua sendo a fonte da verdade |
| Escopo grande demais | Alto | Cada fase entrega algo usável; regras de escopo em [CONTRIBUTING.md](../CONTRIBUTING.md) |
| Fluxos compartilhados rodando código inesperado | Médio | Triggers desligados por padrão; `noct check`; rascunhos da IA não rodam |
| Vazamento de segredos em logs ou para a IA | Alto | Segredos só por referência, mascarados, nunca enviados ao MCP |

## Questões em aberto

- Compartilhamento de scripts e fluxos entre times além do git.
