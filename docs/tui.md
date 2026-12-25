# TUI

## Views

| View | O que mostra | Fase |
|---|---|---|
| **Home** | Aparece quando não há tabs. Ao conectar, o título `noct` surge de `0`s e `1`s com o formato das letras, revelados da esquerda para a direita com um leve atraso aleatório por coluna, em 1 s. Passar o mouse sobre um caractere do título ou do corvo faz só esse caractere piscar entre `0` e `1` por 0,4 s; espaços vazios não reagem. Só na home o noct pede ao terminal todo movimento do mouse (modo 1003); fora dela, só o arrasto com botão pressionado. Depois: o título `noct` em blocos no topo, o corvo logo abaixo na cor das dicas e, embaixo, por 3 s depois de qualquer tecla, a tecla prefixo que abre os comandos. Some enquanto um menu está aberto. `Ctrl+D` duas vezes seguidas sai do noct. | 0 |
| **Workspace** | Tabs no topo, painéis em splits. Cada painel mostra uma *view*: um terminal real (shell, Claude, vim) ou um painel do próprio noct. | 0 |
| **Scripts panel** | Painel do noct onde terminam os recursos de multiplexador e começam os de automação. Lista os scripts (pessoais e do projeto) com a versão do programa ou `(not found)`; ao lado, descrição, linha `run` e notas. `Enter` abre o formulário de parâmetros e roda num painel ao lado (ver [scripts.md](scripts.md)). Os fluxos (fase 2) vêm para cá também. | 1 |
| **Busca** | `prefixo` + `Space`: busca fuzzy sobre scripts, ações do modo noct e tabs. | 1 |
| **Ajuda** | `prefixo` + `?`: a ajuda do programa em primeiro plano no terminal com foco (notas, `--help`, `man`), num painel com o pager. | 1 |
| **Inspect** | `prefixo` + `i`: a lista de fluxos, em pastas como a de scripts e com as funções em `ƒ functions`, e o fluxograma do selecionado (o último, ao abrir), que se monta passo a passo, se arrasta e tem zoom; roda o fluxo e mostra em cada bloco como foi a última execução; `p` abre o formulário de params (tipos, obrigatórios, últimos valores) e roda; `Enter` no cartão de params abre a tabela de params, e `a`/`e` o formulário do passo, os dois no lugar do fluxograma e sem travar o noct: `hjkl` andam pelas células, `Enter` ou um clique editam, as opções e as listas abrem embaixo da célula, com filtro, e uma linha só de dicas; `R` adiciona triggers e `o` os liga e desliga (ver [fluxos.md](fluxos.md)). | 2 |
| **Execuções** | O que está rodando agora, com status, duração e passo atual. Enter salta para o painel. | 2 |
| **Logs** | `prefixo` + `v`: o calendário do mês, cada dia marcado pelo que rodou nele e colorido pela quantidade de logs, e os logs do dia em colunas (última escrita, início, como a execução terminou, nome, sessão, barra de peso, tamanho e linhas); ver o log selecionado ao lado, acompanhando a seleção, em partes de 5 000 linhas, com lugar e tamanho que `p` e `+`/`-` mudam, sozinho (`z`) ou escondido (`v`), ordenar, filtrar (`f`: data, nome, status, peso ou linhas numa linha só), abrir uma execução de fluxo no fluxograma (`i`) e limpar (ver [fluxos.md](fluxos.md#logs-e-calendário)). | 2 |
| **Aprovações** | Pedidos pendentes da IA ou de triggers, com o comando completo; aprovar/negar. | 3 |

## Tabs e painéis

- O noct abre na **home**. `prefixo` + `t` cria uma tab já com um painel de terminal; `p` (terminal) e `s` (scripts) abrem mais painéis na tab atual; na home, abrem uma tab com o painel.
- Os painéis se organizam como no i3 com autotiling (ADR-022): um painel novo abre ao lado do painel com foco se ele é mais largo que alto (em proporção de célula), senão embaixo. Se o grupo do painel com foco já está nessa direção, o novo entra no grupo e todos dividem o espaço.
- Uma tab fecha junto com o último painel (a não ser com `close when empty` desligado no config, ADR-039), seja com `x`, saindo do shell com `Ctrl+D` ou movendo o painel para outra tab; a seleção vai para a tab que ocupa o lugar dela. Sem tabs, aparece a home (ADR-019).
- `Ctrl+D` fecha o scripts panel, como sai de um shell.
- Para sair do noct: `prefixo` + `q` e confirmar com `Enter`, `q` ou um clique em `[ enter / q yes ]`, ou `Ctrl+D` duas vezes na home (o segundo enquanto a dica `ctrl+d again to quit` está visível).
- Na home sem tabs, `p` e `s` abrem uma tab com o painel.
- Tabs e painéis ilimitados; um terminal novo, também o de uma tab nova, abre o shell do usuário (`$SHELL`) com a configuração dele, no diretório do painel com foco (numa tab nova, o da tab que se deixa): o atual do shell, ou onde a execução começou; ao lado de painéis sem diretório e na home, em `~`; e, onde o diretório de um shell não se lê (macOS), no diretório de onde se fez o attach (ADR-048).
- Mudar o foco pelas setas vai para o painel mais próximo naquela direção; entre painéis igualmente próximos (ex.: 2 sobre 3 à direita do 1), vai para o que está aberto numa pilha antes de um dobrado no título, depois para o que teve o foco por último, como no i3, e só sem histórico para o mais alinhado. Assim, ir e voltar retorna ao painel de onde se saiu, e entrar de lado numa pilha foca o painel que ela mostra.
- `prefixo` + `a` (ou `Alt+Shift` + setas ou `hjkl`) move o painel com foco pensando em **colunas** (ADR-045); painéis lado a lado, mesmo dentro de uma coluna, são colunas próprias. `←`/`→` tiram o painel da coluna dele e o põem no mesmo lugar da coluna vizinha (o primeiro continua primeiro); se ele estava sozinho na coluna, ou a vizinha tem menos lugares, vai para o fim dela. Numa pilha, entra do mesmo jeito e fica aberto. Não é uma troca: com 1 | 2, mover o 1 para a direita deixa 2 sobre 1. `↑`/`↓` andam com o painel pela coluna (uma fileira de painéis lado a lado conta como um lugar; numa pilha, ele entra pela ponta e fica aberto). Passando do primeiro ou do último lugar, ele sai da coluna e ocupa a largura do que fica acima ou abaixo dela, até a largura da tab, como no i3. Na borda esquerda ou direita da tab, um painel que divide a coluna vira uma coluna nova ali, e as colunas dividem a largura por igual (um painel de largura inteira sobre 2 | 3, movido para a direita, deixa três colunas de 1/3); um painel que já é uma coluna sozinho na borda vai para a tab anterior ou seguinte, ou para uma tab nova. A coluna de onde o painel sai e a em que ele entra voltam a se dividir por igual (1/2, 1/3...). Ex.: com o painel 1 à esquerda e 2 sobre 3 à direita, mover o 2 para a esquerda deixa 2 sobre 1 | 3, e mover o 3 deixa 1 sobre 3 | 2; mover o 1 para a direita deixa uma coluna só, 2 sobre 3 sobre 1.
- `prefixo` + `r` renomeia a tab; um nome vazio volta a seguir o título do painel com foco.
- Quando as tabs não cabem na barra, os nomes longos são cortados com `…` numa mesma largura, a maior que deixa todas visíveis; nomes curtos ficam inteiros. Se nem com nomes de 6 colunas cabem, a barra rola e mostra só um trecho de tabs, sempre com a tab selecionada visível; `‹` e `›` nas pontas indicam tabs escondidas, e clicar neles seleciona a tab escondida mais próxima. A barra só rola quando a tab selecionada sairia dela, e deixa espaço à direita para as mensagens.
- `prefixo` + `e` renomeia o painel com foco; um nome vazio volta ao título do programa.
- `prefixo` + `w` **empilha** (stacked) o painel com foco e os painéis abaixo dele na coluna, como no zellij e no i3; os de cima e as outras colunas ficam como estão, e o último painel da coluna não empilha. Em um painel da pilha, `prefixo` + `w` volta a dividi-la: o painel com foco ocupa quase toda a altura e cada um dos outros vira uma linha com o título (`▸ nome`). Mudar o foco pela pilha (`↑↓`/`jk`, ou clicar num título) abre o painel que recebe o foco; um painel novo aberto no grupo entra na pilha. Os painéis dobrados mantêm o tamanho, sem redimensionar o programa (ADR-030).
- Em todo lugar onde o noct move algo sem que se esteja digitando texto, `hjkl` valem como as setas: foco, mover, resize, rolagem, painéis e o inspect.
- As listas que rolam (scripts panel, logs, busca e config) mantêm até 4 itens visíveis acima e abaixo da seleção, como o `scrolloff` do vim: a seleção anda dentro da vista e a lista só rola quando chega a 4 da borda, então dá para ver o que vem antes de chegar lá.
- Cada painel tem título (definido pelo programa, ou o nome do shell e a pasta em que ele está, `zsh · ~/proj`, com a home como `~`; o nome da tab e a busca ficam só com o do shell) e, no futuro, indicador de estado: rodando, terminou ok, falhou, atividade não vista. Painéis de script já mostram `●`, `✓` ou `✗ <código>`.
- Rolagem do histórico com `prefixo` + `g` (ou `Alt+G`) ou com a roda do mouse; a posição aparece à direita na borda do painel (`↑ 120/2000`), e rolar de volta até o fim com a roda volta ao vivo. Rolando, valem as teclas do vim e as setas; qualquer outra tecla volta ao vivo sem chegar ao programa. Rolando, `f` filtra o painel: pede uma expressão regular (em minúsculas acha qualquer caixa; com uma maiúscula, só a dela) e o painel passa a mostrar só as últimas linhas do histórico e da tela que casam, ao vivo, enquanto o programa continua rodando, com `filter: …` na borda; `f` de novo, vazio, mostra tudo. O programa não para nem fica sabendo; com o filtro, o cursor dele some. Rolar o histórico com o filtro mostra tudo, para ver uma linha no lugar dela.
- Durante a rolagem, o prefixo, os atalhos diretos e um clique em outro painel encerram a rolagem e funcionam como sempre: dá para trocar de painel sem voltar ao fim antes.
- **Templates** (ADR-052, [templates.md](templates.md)): `prefixo` + `R` grava a tab como template (layout, tipos e nomes dos painéis, cores, e em cada terminal o comando com `run`, `ask` ou `none`), e `prefixo` + `T` abre um template como tab nova, escolhido numa lista com a miniatura do layout; os terminais abrem no diretório que um terminal novo teria.

- Fechar um painel devolve o foco ao painel usado antes dele, como no i3: rodar um script (que abre à direita) e fechar a execução volta para o scripts panel, não para o primeiro painel da tab. Num stack, o foco fica no stack: vai para o painel que ele mostra no lugar do que fechou, mesmo que o painel usado antes esteja em outra coluna, tanto com `prefixo` + `x` quanto quando o programa termina (`Ctrl+D`).
- `prefixo` + `n` liga o modo resize: `→`/`↓` aumentam o painel com foco e `←`/`↑` diminuem, movendo a borda com o vizinho (ou, se ele é o último do grupo, com o anterior); `Esc` ou `Enter` terminam.
- `prefixo` + `f` alterna o fullscreen: só o painel com foco aparece, ocupando a tab, e a borda mostra `⛶ fullscreen` à direita, junto com a posição da rolagem (`↑ 0/18`); o título do painel é cortado com `…` para dar lugar a eles. É só visual: o layout continua o mesmo, e as setas navegam por ele, mostrando em tela cheia o painel que recebe o foco. Para mostrar para onde dá para ir, o meio de cada lado da borda (um terço do lado, no mínimo 3 células) fica tracejado, alternando uma célula de linha e uma vazia (`─ ─ ─`, e `│` com vãos nos lados), com tamanho ímpar para começar e terminar em linha, quando há um painel naquela direção, o mesmo que as setas alcançariam; o título e o status ficam por cima do tracejado. `fullscreen hint` no config (Appearance) desliga o tracejado.
- `prefixo` + `u` abre um terminal num **painel flutuante**, centralizado sobre os outros. Setas chegam nele a partir do painel embaixo do meio dele, e saem dele para o painel mais próximo naquela direção. Mover (`a`) desloca o painel flutuante; resize (`n`) muda o tamanho. Com o mouse: botão esquerdo na borda arrasta, botão direito na borda redimensiona por aquele lado, e clique dentro dá foco e o traz para a frente. Se o último painel fixo fecha, um flutuante vira o painel da tab (ADR-023).

## Sessões

Uma sessão é um conjunto de tabs com nome (ADR-037). O daemon guarda várias; o terminal conectado mostra uma, e as outras continuam rodando por trás.

- `noct` volta à última sessão usada; `noct attach dev` (ou `a`, `att`, `-a`) entra na sessão `dev`, e `noct attach` sem nome lista as sessões, e `noct new [nome]` cria uma. Uma sessão que não existe é recusada, com a dica de `noct new`. `noct sessions` lista e `noct kill <nome>` apaga, com ou sem o noct rodando.
- Nomes não têm espaços, porque são digitados depois de `noct attach`; sem nome, a sessão ganha o primeiro número livre.
- Com mais de uma sessão, a barra de tabs mostra à direita a sessão na tela (`◆ dev`). A busca (`prefixo` + `Space`) também troca de sessão.
- Cada sessão tem o próprio tema (ADR-050): `Appearance → theme` muda o da sessão na tela, e uma sessão nova nasce com o tema da sessão de onde foi criada. No popup de sessões e na busca, a seleção numa sessão pinta a tela com o tema dela antes de abri-la; `Esc` volta ao tema da sessão na tela.
- **Fechar** uma sessão para os programas dela e guarda o layout; **reabrir** inicia de novo os shells, cada um no diretório em que estava, e os painéis do noct (scripts, inspect, logs), nos mesmos lugares, com os nomes de tabs e painéis, cada um como foi deixado: o filtro, o passo selecionado, o que estava escondido (`d`, `tab`, `s`) e os tamanhos das áreas, o editor aberto com o que foi digitado e não salvo (menos segredos), o dia e o log selecionados (ADR-075). Execuções e editores não voltam; o layout se fecha sobre eles. Uma execução fora de vista (ADR-077) não é da sessão: o workspace a guarda até o `noct quit`. Um programa que rodava dentro de um shell (`claude`, `ssh`, `htop`) também não volta sozinho: o shell reabre com uma caixa `run again?` no centro do painel: a linha de comando em negrito atrás de um `$` e os botões `[ enter run again ]` e `[ esc cancel ]`, com as teclas na cor de destaque. `Enter`, ou um clique no botão, digita o comando no shell, que fica no histórico dele e devolve o shell quando o programa termina; `Esc`, ou um clique em `cancel`, esquece o comando; outras teclas esperam a resposta. A caixa não segue a sessão de onde o programa parou (a conversa do claude, a senha do ssh): só roda de novo a mesma linha. Uma caixa sem resposta continua lá se a sessão fechar de novo. (ADR-046)
- Com `[logs] terminals` ligado, o shell reaberto mostra o fim do log do painel (até 256 KB) acima do prompt, com cores, separado por `── restored from the log ──`, e continua gravando no mesmo log. A sessão na tela, ao fechar, dá lugar à usada antes dela; a única sessão não fecha.
- `noct quit` (ou `prefixo` + `q`) grava todas as sessões, com o comando de cada shell, antes de parar: o próximo `noct` reabre a última como estava. As sessões também são gravadas ao trocar, desconectar e a cada 30 s.
- **Apagar** para os programas e esquece a sessão; apagar a da tela leva à usada antes dela, ou a uma nova.

## Atalhos: modo noct

A **tecla prefixo** (padrão `Ctrl+Space`, configurável) liga o **modo noct**. Um popup `commands` no centro da tela lista os comandos disponíveis. Nenhum modo (comandos, mover, redimensionar, confirmar, rolar) escreve seu nome na barra de tabs: o popup ou o título do painel já dizem qual é, e o canto direito da barra fica para mensagens, a versão do noct e o nome da sessão (ver [Atualizações](#atualizações)). Fora do modo, toda tecla vai direto para o painel, então programas como vim e Claude recebem todas as teclas.

No modo noct:

- **Navegação mantém o modo ligado**, para andar por painéis e tabs com um único prefixo. Segurar `→` percorre os painéis e, na borda da tab, passa para a próxima. Ao entrar numa tab, o foco vai para o painel que ela tinha ao ser deixada, se ele está na borda por onde se entra (o de cima de dois empilhados também); senão, para o último painel dessa borda.
- **Ações encerram o modo** depois de executadas.
- `Esc` ou o prefixo de novo cancelam o modo. Teclas desconhecidas são ignoradas.
- Na home, o popup mostra só os comandos que não precisam de uma tab.

| Tecla | Popup | O que faz | Modo depois | Fase |
|---|---|---|---|---|
| `←↑↓→` / `hjkl` | focus | Painel ao lado; em `←`/`→`, passa da borda para a tab anterior/seguinte | continua | 0 |
| `Tab` / `Shift+Tab` | tab: change | Próxima tab / tab anterior (circular) | continua | 0 |
| `1`–`9` | go to tab | Ir para a tab N | continua | 0 |
| `t` | new tab | Nova tab logo depois da atual, com o painel escolhido no config (terminal por padrão; ou vazia, ADR-039) | termina | 0 |
| `T` | open a template | Lista dos templates com a miniatura do layout: `Enter` abre como tab nova, `e` edita o arquivo, `r` renomeia, `d` apaga (ADR-052) | popup | 5 |
| `R` | save the tab as a template | Grava a tab como template: nome, e em cada terminal com comando `< ask >` (`run`, `ask`, `none`); um nome que existe pergunta antes | popup | 5 |
| `p` | new panel | Painel de terminal: divide o painel com foco; na home, abre uma tab | termina | 0 |
| `s` | scripts panel | Scripts panel, do mesmo jeito que `p` | termina | 0 |
| `i` | inspect flows | Inspect: fluxos e o fluxograma, do mesmo jeito que `p` | termina | 2 |
| `v` | logs and calendar | Logs por dia com o calendário, do mesmo jeito que `p` | termina | 2 |
| `a` | move | Modo mover: setas ou `hjkl` movem o painel; `Esc` ou `Enter` terminam | modo mover | 0 |
| `m` | move tab | Modo mover tab: `←`/`→` ou `h`/`l` levam a tab uma casa na barra, parando nas pontas; `Esc` ou `Enter` terminam | modo mover tab | 0 |
| `n` | resize | Modo resize: setas aumentam ou diminuem o painel | modo resize | 1 |
| `w` | stacked or split | Empilhar o painel com foco e os de baixo na coluna, ou dividir a pilha de novo | termina | 2 |
| `f` | fullscreen | Mostrar só o painel com foco, ou o layout de novo | termina | 1 |
| `u` | floating panel | Terminal num painel flutuante (antes `g`) | termina | 1 |
| `D` | duplicate the terminal | Terminal novo ao lado, na pasta do terminal com foco; se o shell dele roda um programa, a caixa `run again?` oferece o mesmo comando (ADR-046). Só num terminal | termina | 5 |
| `r` | rename tab | Renomear a tab: `Enter` salva, `Esc` cancela | prompt | 0 |
| `e` | rename panel | Renomear o painel com foco; vazio volta ao nome do programa | prompt | 2 |
| `P` | colors of the panel and tab | Cores próprias do painel com foco (bordas, títulos, fundo e texto) e da tab dele (nome e fundo, ativa e inativa), por cima do tema da sessão, com o palco ao lado e um aviso de contraste baixo; `Alt+Shift+P` com o atalho direto em `alt` (ADR-051) | popup | 5 |
| `x` | close | Fechar o painel; a tab fecha junto com o último | termina | 0 |
| `,` | config | Abrir o config (antes `c`; ADR-047); com o config aberto, o atalho direto (`shortcut` + `,`) o fecha | config | 0 |
| `c` | updates and changelog | Popup das atualizações: o que há de novo e o changelog de cada versão; ver [Atualizações](#atualizações) | atualizações | 5 |
| `q` | quit | Pergunta `quit noct?`: `Enter`, `q` de novo ou um clique em `yes` saem; `Esc`, `cancel` ou um clique fora cancelam | pergunta | 0a |
| `b` | lock shortcuts | Trava os atalhos, ou destrava: ver [Trava](#trava) | termina | 5 |
| `Esc` | cancel | Cancelar o modo noct | termina | 0 |
| `g` | scroll history | Rolar o histórico do terminal com foco (antes `u`), com as teclas do vim e as setas: `↑↓`/`jk`/`Ctrl+Y`/`Ctrl+E` linha, `Ctrl+U`/`Ctrl+D` meia página, `PgUp`/`PgDn`/`Ctrl+B`/`Ctrl+F` página, `g`/`Home` topo, `Shift+G`/`End` fim, `f` filtro; qualquer outra tecla, ou o atalho de novo, volta ao vivo sem chegar ao programa | rolagem | 0b |
| `d` | detach | Desconectar: o terminal volta ao shell e os programas continuam; `noct` reconecta à mesma sessão | — | 0b |
| `o` | sessions | Popup das sessões, da mais recente à mais antiga: aberta (`●`) ou fechada (`○`), tabs e último uso. `Enter` troca de sessão, `n` cria (vazio dá um número), `r` renomeia, `x` fecha (para os programas e guarda o layout), `d` apaga, `f` filtra pelo nome (sem diferenciar maiúsculas; `Esc` limpa o filtro antes de fechar o popup); ver [Sessões](#sessões) | sessões | 5 |
| `?` | program help | Ajuda do programa em primeiro plano no terminal com foco; só com o shell, avisa e mantém o popup | termina | 1 |
| `Space`, `'` | search | Busca fuzzy sobre scripts, ações, tabs e binds próprias | busca | 1 |
| `o` | | Execuções | | 2 |
| `y` | MCP | Popup do MCP: no topo as aprovações (o que uma IA pediu e espera a decisão; `y` aprova, `n` nega), depois os clientes de IA conectados agora, e o comando para adicionar o noct a cada cliente conhecido (Claude Code, Codex, Gemini CLI, VS Code, opencode, Cursor), com o caminho deste binário; `Enter` copia e fecha (ver [mcp.md](mcp.md#como-a-ia-se-conecta)) | MCP | 3 |

Scripts são abertos pelo scripts panel (`s`) ou pela busca (`Space`), e fluxos pelo inspect (`i`), não por teclas próprias no modo noct.

O scripts panel e o inspect acompanham o disco enquanto aparecem na tab atual: a cada segundo, o noct compara nomes, tamanhos e datas dos arquivos de scripts e fluxos e só os relê quando algo mudou. Um rascunho que a IA escreve pelo MCP, ou uma edição fora do noct, aparece sem fechar e abrir o painel (ADR-036).

## Atalhos diretos

Um segundo modificador, por padrão `Alt` (ADR-024), roda os comandos do modo noct sem o prefixo (ADR-020):

- `Alt` + uma tecla da tabela acima roda aquele comando e deixa o modo noct desligado: `Alt+→` muda o foco (e atravessa a borda da tab), `Alt+T` abre uma tab, `Alt+M` liga o modo mover, `Alt+X` fecha o painel.
- `Alt+Shift` + setas move o painel com foco direto, sem o modo mover.
- Com `Alt`, os comandos tiram do shell alguns atalhos de edição: `Alt+F` (avançar palavra) vira fullscreen, `Alt+D` (apagar palavra) vira detach, `Alt+.` não é afetado. Quem usa muito esses atalhos pode trocar para `Ctrl+Alt` no config.
- Com `Ctrl+Alt`, só valem combinações que o terminal distingue na codificação legada: `Ctrl+Alt+M` chega como `Alt+Enter`, `Ctrl+Alt+[` como `Alt+Esc` e `Ctrl+Alt`+dígito como `Alt`+dígito, e essas teclas continuam indo para o programa. Por isso mover direto usa `Shift` + setas.
- Teclas que não são comandos, com ou sem o modificador, vão para o programa.
- O ambiente gráfico pode capturar algumas combinações antes do terminal (`Ctrl+Alt+T` no GNOME, `Ctrl+Alt+L` no KDE). Nesse caso, troque o modificador no config ou desligue os dois.

## Trava

`prefixo` + `b` trava os atalhos, para um programa no painel receber as teclas que seriam do noct (`Alt+P` chega ao programa em vez de abrir um painel); `prefixo` + `b` de novo destrava. Travado:

- Andar continua respondendo: o prefixo, o foco (setas ou `hjkl`, depois do prefixo ou com `Alt`), `Tab`, os números das tabs, mover o painel com `Alt+Shift` e a busca (`prefixo` + `Space`, `Alt+Space`).
- Os outros comandos não rodam. O atalho direto vai para o programa; depois do prefixo, o modo noct se encerra. Nos dois casos, a barra de tabs mostra em destaque (fundo na cor de destaque) como destravar, `ctrl+space+b unlock`, até a próxima tecla.
- `Alt+B` não trava: só o prefixo trava, e `Alt+B` continua sendo do shell (voltar uma palavra).
- Travar e destravar avisam na barra de tabs. A trava vale até destravar ou o daemon fechar; não fica no config.

## Campos de texto

Todo lugar onde se digita (prompts de renomear e criar, formulário de parâmetros, busca, nome e programa do formulário do script, linhas de texto do config) é o mesmo campo, com as teclas de uma linha do shell (ADR-042):

O campo em que se digita mostra o texto na cor de destaque, sem mudar o fundo da linha, e o cursor é a célula sob ele com o fundo de destaque. Nada entra no meio do texto para marcar o cursor, então andar com ele não desloca o que se lê.

| Tecla | Faz |
|---|---|
| `←` `→` (`Ctrl+B` `Ctrl+F`) | move o cursor |
| `Ctrl+←` `Ctrl+→`, `Alt+←` `Alt+→`, `Alt+B` `Alt+F` | move por palavra |
| `Home` `End`, `Ctrl+A` `Ctrl+E` | começo e fim (na busca e no config, `Home`/`End` são da lista) |
| `Backspace`, `Delete` (`Ctrl+D`) | apaga antes e depois do cursor |
| `Ctrl+W`, `Ctrl+Backspace`, `Alt+Backspace` | apaga a palavra anterior |
| `Alt+D` | apaga a palavra seguinte |
| `Ctrl+U`, `Ctrl+K` | apaga até o começo, até o fim |
| `Ctrl+V`, `Ctrl+Shift+V`, `Shift+Insert` | cola (quebras de linha viram espaços) |
| `Ctrl+C`, `Ctrl+Shift+C` | copia o texto do campo (no `location` do config, o caminho completo) |

O cursor aparece como `▏` no meio do texto, e um texto longo rola para mantê-lo à vista.

## Trocar as teclas

Todas as teclas dos modos, painéis e popups do noct podem ser trocadas em `prefixo` + `,` → **Keys** → `binds of every screen` (ADR-041). A página lista, por contexto (`commands` depois do prefixo, `move`, `resize`, `scroll history`, `scripts panel`, `inspect flows`, `logs`, `run again after reopening`, `finished run`, `sessions`, `MCP`, perguntas, popups, escolhas, busca, prompts, formulários e o próprio config), cada ação com as teclas que a fazem; `•` marca as trocadas.

- `Enter` (ou clique no valor) e aperte a tecla. Numa ação com uma tecla, ela a substitui; com várias (`pgup  ctrl+b`), o primeiro `Enter` marca uma delas entre colchetes, `←`/`→` escolhem qual, e o segundo `Enter` pega a tecla nova no lugar dela, mostrando `[press a key…]` ali e, embaixo, qual está sendo substituída. Com o mouse, clicar numa das teclas já pega a tecla para ela. `a` acrescenta uma tecla, `Delete` volta a ação ao padrão. Como no prefixo, a tecla aparece como o terminal a mandou, `Enter` a usa e `esc` cancela.
- Uma tecla que outra ação do mesmo contexto já tem gera um aviso (`⚠ n is new script or directory; enter moves it here`); usá-la tira a tecla da outra ação. Contextos diferentes não conflitam.
- `f` (ou `/`) filtra as ações pelo nome, pela tela ou pela tecla, como o filtro do config; `?` lista as teclas da página.
- Recusadas: o prefixo, teclas que o noct não sabe ler de volta e, onde se digita texto (busca, prompts, formulários, config, escolhas), caracteres sem `ctrl` ou `alt`, que continuam digitando.
- Não mudam: `esc` (sempre cancela), os números de tab `1`–`9`, as letras de cada opção nos popups de escolha e tudo o que vai para programas nos painéis (terminais e execuções rodando). Uma tecla tirada de uma ação deixa de fazer aquilo; ela volta a valer se outra ação a pegar.
- As dicas no rodapé de cada tela, o popup de comandos, a busca e os rótulos como `terminal (alt+p)` mostram as teclas atuais. Os atalhos diretos seguem as teclas do contexto `commands`: trocar `new panel` para `b` faz `prefixo` + `b` e `Alt+B`.
- A última linha, `reset all keys to defaults`, pede `Enter` duas vezes em até 1000 ms, como o reset do config. O `reset all to defaults` do config também volta as teclas.
- No arquivo: `[keys.scripts]` com `edit = ["x"]`; uma lista vazia deixa a ação sem teclas. Só as ações trocadas aparecem.

**Binds próprias** (ADR-057, [instalador.md](instalador.md)): a seção **custom**, no fim da página, tem uma linha por bind (`tecla  nome  → o que roda`). `n` captura a tecla (o prefixo antes a põe depois do prefixo), `c`/`s`/`f` escolhem comando, script ou flow e depois se digita o que roda e o nome; `Enter` edita o que a bind roda, `Delete` a apaga, e uma bind que não se usa diz por quê. No arquivo, `[[custom_binds]]` com `key`, `name` e um de `command`, `script`, `flow`.

**Instalador:** `noct setup`, e o primeiro `noct` sem config, abrem o instalador por cima da sessão: teclas, temas, animações, demo, clientes de IA e atalhos próprios, com `create new shortcut` ([instalador.md](instalador.md), ADR-056).

## Mouse

Com `mouse` ligado no config (padrão), o noct pede ao terminal os relatórios de mouse:

- Clique na barra de tabs seleciona a tab; clique num painel dá foco a ele. A roda sobre a barra passa para a tab anterior (para cima ou para a esquerda) ou a seguinte (para baixo ou para a direita), parando na primeira e na última.
- Arrastar a linha entre dois painéis (as duas bordas que se encontram) redimensiona os dois; o tamanho mínimo de um painel é respeitado.
- Mensagens na barra de tabs seguem o tema: problemas na cor de atenção, avisos (`copied to the clipboard`, `opened …`) na cor de destaque.
- A roda rola o histórico do terminal sob o mouse, entrando e saindo da rolagem sozinha. Dá para selecionar e copiar texto também durante a rolagem.
- Programas que ligam o mouse (vim, htop, less com `--mouse`) recebem cliques, arrastes e a roda na posição dentro do painel; o noct só dá o foco.
- Um arraste termina onde o botão sobe, mesmo fora de onde começou: o painel em que o botão desceu (um programa com mouse, o fluxograma do inspect) recebe o movimento e o soltar em qualquer lugar da tela, e um programa os recebe na célula dele mais perto do ponteiro. O terminal não conta nada depois que o ponteiro sai da janela, então sair dela solta o arraste ali, onde o ponteiro estava por último dentro; voltar sem o botão também (quando o terminal relata o movimento sem botão). Um cartão do inspect solto fora do fluxograma fica onde estava.
- No scripts panel, como na lista do inspect, clique seleciona um script ou abre e fecha um diretório, a roda move a seleção, e arrastar um script até um diretório (ou para baixo das linhas, fora de todos) o move para lá.
- No popup de comandos do prefixo, clique numa linha roda o comando, como a tecla dela: `tab` troca de tab e mantém o popup, `esc` fecha. As linhas de foco (`←↓↑→ hjkl`) e de número de tab (`1-9`) valem por várias teclas e não fazem nada. Clique fora do popup o fecha. Setas e `hjkl` continuam movendo o foco, não uma seleção no popup.
- Arrastar sobre o texto de um painel (terminal ou painel do noct) seleciona, e soltar copia para a área de transferência (OSC 52; kitty e Ghostty aceitam). A seleção nunca passa para outro painel: arrastar para fora a prende na borda do painel onde começou. Nos popups (o config, perguntas, avisos, a busca e os outros), arrastar sobre o texto dentro da moldura seleciona e soltar copia do mesmo jeito. Um clique ou uma tecla limpa a seleção. Só bordas, tabs, divisórias e itens clicáveis, como a lista do scripts panel, recebem cliques.
- As respostas de uma pergunta (`quit noct?`, `delete …?` e as outras) e da caixa `run again?` são botões lado a lado, `[ tecla resposta ]`: um clique responde como a tecla, e o mouse sobre um botão o acende com a animação de `hover`, como a uma linha de lista. Na pergunta, um clique fora do popup cancela, como `Esc`; na caixa, um clique fora dela vai para o terminal.
- As teclas das dicas no rodapé de qualquer painel ou popup do noct (`enter run`, `e edit`, `esc cancel`, `r run again`) são clicáveis: um clique na tecla faz o que ela faz, no popup aberto ou no painel onde está, que ganha o foco antes. O mouse sobre uma tecla a acende com a animação de `hover`. Num grupo como `shift+↑↓`, cada seta é a sua tecla. Só a tecla recebe o clique, não a descrição ao lado.
- Um clique fora de qualquer popup o fecha, como `Esc` faz nele: um popup aberto de outro volta a ele, e um que pergunta antes de perder o que foi digitado pergunta.
- A seleção acompanha a rolagem, como num terminal: com o botão segurado, a roda rola o histórico e a seleção continua de onde começou, e arrastar para cima ou para baixo do painel rola uma linha por vez. O texto copiado inclui as linhas que saíram da tela.
- No painel de uma execução de script, a linha de estado (`✓ done  r run again  enter close`) não entra na seleção: só a saída do script é copiada.
- `Ctrl` + clique num painel abre o que está sob o mouse com `xdg-open` (ou `open` no macOS): o link que o programa marcou (OSC 8, como `ls --hyperlink` e o `gcc`), uma URL no texto (`http`, `https`, `ftp`, `file`), também quando a linha longa quebrou em várias, ou o caminho de um arquivo ou pasta que existe, a partir da pasta do terminal, sem o `:linha:coluna` que compiladores e `grep -n` põem depois. A pontuação no fim de uma frase e um parêntese que a URL não abriu ficam de fora. Como qualquer programa pode imprimir um link, o noct só abre `http`, `https`, `ftp` e `mailto`; `file://` e caminhos só para pastas (menos as que o macOS abre como programa, como um `.app`: com extensão ou com `Contents/MacOS`) e arquivos de tipos que só se mostram (texto, código, documentos, imagens, áudio e vídeo, pela extensão, depois de seguir links simbólicos) e sem o bit de executável, e nada que comece com `-`; o resto mostra por que não abriu. Um arquivo sem extensão ou de outro tipo pode ser um programa ou um lançador, que abrir rodaria. Conectado por ssh, ou sem o programa que abre, o noct copia em vez de abrir (abrir aconteceria na máquina de lá). Vale também com programas que ligam o mouse; alguns terminais de fora tomam `Ctrl` + clique para si, e aí o `Shift` + `Ctrl` + clique do próprio terminal abre a URL.
- `Shift` + arrastar ainda usa a seleção do próprio terminal de fora. Quem prefere só ela desliga o mouse no config.

## Config

`prefixo` + `,` (ou `Alt+,`) abre o painel **config**, gravado em `~/.config/noct/config.toml` (TOML legível, editável à mão). Cada mudança vale na hora e é salva. Com o mouse (ADR-040): passar sobre uma linha a destaca, clicar a seleciona, e clicar no valor o muda, como `←`/`→`: numa escolha, `<` volta e `>` avança, cada seta com uma célula de cada lado (` < `, ` > `), e o texto entre elas só seleciona; num valor sem setas (`on`/`off`, `defaults >`), qualquer ponto avança. Com o mouse onde o clique muda algo, isso fica em vídeo reverso: a seta, o valor sem setas inteiro, ou o campo de uma linha de texto; numa linha de texto, o clique só seleciona, para digitar. A roda move a seleção, e um clique fora fecha o painel.

**Filtro.** `f` (ou `/`) abre o filtro no topo do painel e na página das teclas: o que se digita deixa só as linhas que têm todas as palavras, em qualquer caixa, no nome, no valor, nas notas embaixo dela ou no título da seção (uma seção cujo título casa fica inteira), e diz quantas ficaram. Enquanto se digita, a linha do filtro mostra `enter` ao lado, e o rodapé continua o da lista; toda tecla vai para o filtro, menos as setas, que andam pelas linhas que ficaram; `Enter` mantém o filtro e devolve as teclas à lista, e `esc` o limpa (com o filtro mantido, o primeiro `esc` limpa e o segundo fecha). Sem nada que case, nenhuma tecla muda uma opção escondida. O mesmo filtro está na lista de scripts e na de fluxos.

**Textos inteiros.** As dicas de teclas no rodapé de cada painel e popup quebram em mais linhas em vez de serem cortadas, em qualquer largura de terminal; uma nota longa do config também continua nas linhas de baixo. Telas com muitas teclas mostram as principais e `?` (`all keys`) lista todas num popup que volta para a tela de onde saiu, como na página das teclas, nos scripts, no inspect e nos logs. Os editores do inspect (a tabela de params e os formulários de passo) são a exceção: as dicas ficam numa linha só, poucas (o que o `Enter` faz, como fechar e `? keys`), as que não cabem saem e `?` lista as teclas, sem as de editar texto, que são as de qualquer campo (ADR-071).

| Seção | Item | Valores |
|---|---|---|
| **Keys** | `binds of every screen` | Abre a página das teclas de cada tela (ver [Trocar as teclas](#trocar-as-teclas)); mostra quantas ações foram trocadas. (ADR-041) |
| **Keys** | `prefix` | `Enter` (ou clique) e aperte a combinação: quantos modificadores quiser (`ctrl`, `alt`, `shift`) com uma tecla (caractere, `space` ou `F1`–`F12`). Precisa ter `ctrl` ou `alt`, senão seria digitado como texto. A linha mostra a combinação como o terminal a mandou, e avisos em amarelo do que ela tomaria: um atalho direto do noct (`alt+p` com os atalhos em `alt`) ou uma tecla que programas usam (`ctrl+c`, `ctrl+r`, `ctrl+b` do tmux). `Enter` usa, `esc` cancela, outra combinação troca. `esc` não pode ser o prefixo. (ADR-040) |
| **Shortcut** | `ctrl`, `alt` | Modificadores dos atalhos diretos; padrão os dois. Com os dois desligados, os atalhos diretos ficam desligados. |
| **Appearance** | `theme` | O tema da sessão na tela, que também vale para as sessões sem tema (ADR-050): `noct`, `aurora`, `ember`, `rose`, `blood`, `frost`, `mono`, `tide`, `moss`, `pumpkin`, `neon`, `cobalt`, `sand`, `slate`, `amber`, `phosphor`, `paper` e `sakura` e, depois deles, os temas do usuário em `~/.config/noct/themes/` ([temas.md](temas.md)), relidos quando o arquivo muda; um tema com erro fica de fora, com a mensagem na barra de tabs (ADR-049). |
| | `new theme` | `Enter` pede o nome do tema novo e o tema de onde ele começa (a busca já mostra cada um na tela), grava o arquivo, põe o tema na sessão e abre o editor (ADR-049). |
| | `edit theme` | `Enter` abre o editor no tema da sessão; num tema embutido (`copy`), pede antes o nome da cópia. O editor lista os componentes por grupo ao lado do palco, que pisca o componente selecionado; `Enter` abre as 256 cores em três partes: as 16 do sistema, o cubo 6×6×6 em fatias de claridade desenhadas como triângulo (`,` e `.` escurecem e clareiam) e os 24 cinzas (setas ou `hjkl`, `#` digita um `#rrggbb`, `Esc` volta sem mudar), e a cor escolhida é gravada na hora. |
| | `mode` | `dark` (padrão) ou `light`: cada tema embutido tem cores para fundo escuro e para fundo claro, e o modo escolhe quais a tela mostra, em todas as sessões. Os temas do usuário têm um jogo de cores só, que vale nos dois modos (ADR-055). |
| | `background` | `terminal` mantém o fundo do terminal; `theme` pinta o fundo e o texto padrão com as cores do tema, inclusive dentro dos painéis. |
| | `animate intro` | Quando a intro do título roda ao abrir o noct: `empty` (padrão) só quando a home está à vista (sessão sem tabs ou tab vazia); `always` sempre, cobrindo os painéis durante a intro e mais 1000 ms antes de mostrar a sessão (uma tecla ou um clique pula); `never` nunca. |
| | `animations` | Liga (padrão) ou desliga todas as animações. Embaixo, uma linha por momento (`hover`, `open and close panels`, `open and close tabs`, `focus`, `move a panel`, `fullscreen`, `popups`, `activity`) com o efeito em `< >`: `none`, `01`, `fade`, `jitter`, `dissolve`, `wipe`, `grow`, `slide-left`, `slide-right` e `shine`; embaixo de cada uma, `time`, em ms (de 50 a 2000, de 50 em 50 com `←`/`→`, ou digitado). Com uma dessas linhas selecionada, o palco embaixo da lista (30% da altura, com o subtítulo `example · space repeats it`) toca o efeito uma vez, com o tempo dela; `space` toca de novo (ADR-053). |
| **Mouse** | `clicks and drag` (`mouse` no arquivo) | Liga os cliques, o arraste das divisórias e a roda; padrão ligado. |
| **Appearance** | `fullscreen hint` (`[appearance] fullscreen_hint` no arquivo) | Ligado (padrão): em fullscreen, o meio de cada lado da borda com um painel além dele fica tracejado (`─ ─ ─`), para mostrar onde há outros painéis. Desligado: a borda fica inteira. |
| **Tabs** | `new tab opens` (`new_tab` no arquivo) | O painel com que `t` abre uma tab: `empty`, `terminal` (padrão), `scripts`, `flows` ou `logs`, cada um mostrado com as teclas que o abrem (`terminal (alt+p)`). As opções vêm da lista de tipos de painel (`panelKinds`), então um tipo novo aparece aqui sozinho. Um nome desconhecido no arquivo abre um terminal. (ADR-039) |
| **Tabs** | `close when empty` (`close_empty_tabs` no arquivo) | Ligado (padrão): a tab fecha quando o último painel fecha. Desligado: a tab fica, vazia, mostrando a home; um painel aberto nela a ocupa, e `x` ou `Ctrl+D` a fecham. Mover o último painel para outra tab fecha a de origem de qualquer jeito. (ADR-039) |
| **Programs** | `editor` | O editor que abre cada parte do script (`Enter` no formulário do script) e scripts quebrados: `vim` (padrão), `nano`, os outros editores conhecidos instalados (`nvim`, `hx`, `micro`, `emacs`, `kak`, `vi`, `joe`, `mcedit`) e `custom`. |
| | `file manager` | Abre a pasta dos scripts (`Ctrl+O`): `terminal` (padrão, um painel de terminal na pasta), os gerenciadores instalados (yazi, ranger, lf, nnn, vifm, mc num painel; thunar, nautilus, dolphin, nemo, pcmanfm, caja numa janela) e `custom`. |
| | `command` | Aparece embaixo de `editor` ou `file manager` quando `custom` está escolhido: o comando digitado ali mesmo (pode ter argumentos, como `code -w`), com o aviso `command not found` se o programa não existir. Como o `location`, só aceita texto depois de `Enter`. |
| **Scripts** | `location` | A pasta dos scripts pessoais, já preenchida com a que está em uso (padrão `~/.local/share/noct/scripts`); aceita `~`. Selecionar a linha não começa a edição, então `j`/`k` passam por ela: `Enter` abre o texto para digitar, `Enter` de novo salva, `Esc` descarta e sair da linha (`↑`/`↓`) também salva. Com a linha selecionada, `Ctrl+C` (ou `Ctrl+Shift+C`) copia o caminho para a área de transferência; a dica `enter edit · ctrl+c copy` fica sempre embaixo (`enter saves · esc cancels · ctrl+c copy` enquanto digita) e muda para `copied to clipboard` ao copiar. Vale para a TUI e para `noct -s`. |
| | `sort` | Ordem da lista de scripts: `alphabetical` (padrão), `last edited` (o `script.yaml` alterado por último primeiro) ou `last run` (o rodado por último primeiro; os nunca rodados vêm depois, em ordem alfabética). A seleção fica no mesmo script quando a ordem muda. |
| | `hints in new scripts` | Liga (padrão) ou desliga o comentário de 4 linhas no topo de cada script novo, explicando `description`, `program`, `run` e `params`. |
| **Flows** | `when leaving a step's form` (`[flows] leave_form`) | O que o `esc` faz no formulário de um passo no inspect com o que mudou: `ask` (padrão) pergunta antes (`y` ou `Enter` salvam, `n` deixa o passo como estava), `save` salva, `discard` deixa o passo como estava. |
| **Flows** | `step output kept` (`[flows] output_kb` no arquivo) | Quanto da saída de cada passo o último resultado de um fluxo guarda: `all` (padrão, até 1 MB, o que os templates leem), 256, 64, 16 ou 4 KB. Testes de passos (`X` no inspect) guardam sempre 4 KB (ADR-031). |
| **Flows** | `default agent` (`agent` no arquivo) | O agente que um passo `agent:` pergunta com `use: default` ou sem `use`, mostrado com o modelo (`ollama · qwen3.5:4b`, `auto: claude · haiku`). `Enter` abre um popup com `auto` (padrão, o primeiro pronto nesta máquina), os agentes que esta máquina tem, cada um com o modelo, e `+ custom agent`; os que faltam não aparecem. Embaixo da lista fica o comando que o selecionado roda, com `< {prompt}` quando a pergunta vai como entrada. `Enter` torna o selecionado o padrão; `m` abre os modelos do agente (os nomes do claude, os do `ollama list`, os do `opencode models` e do `llm models`, lidos em segundo plano, com `f` para filtrar e `other model…` para digitar um) e grava em `[agent_models]`; `e` muda o comando, a partir do que roda agora, e grava em `[agents]`; `del` remove um agente do `[agents]`, ou devolve o comando do noct a um que ele conhece. Em `+ custom agent`, `Enter` pede o nome e o comando, grava em `[agents]` e o torna o padrão. Só há nota embaixo da linha quando o padrão não pode ser perguntado, com o motivo. |
| **Flows** | `tell when runs end` (`notify` no arquivo) | Como o noct avisa que uma execução terminou fora de vista: `system` (padrão), `bell` ou `off`; `space` manda um aviso de teste. Ver "Aviso ao fim de uma execução" em [fluxos.md](fluxos.md). |
| **Logs** | `keep`, `max size` (`[logs] keep_days`, `max_size_kb` no arquivo) | Por quantos dias sem escrita e até que tamanho os logs ficam (90 dias e 200 MB por padrão; ADR-059). `←`/`→` passam pelos valores prontos; `Enter` abre o valor para editar e um dígito começa um valor novo: dias (`99`) ou tamanho em KB, MB ou GB (`222 MB`, `20000 KB`, `2 GB`; sem unidade, MB). `Enter` salva, `Esc` descarta, e um valor que não se lê fica aberto com o problema embaixo. Sair da linha também descarta. Um limite novo que apagaria logs pergunta antes (`delete 12 logs (34.5 MB)?`); `Esc` ou `n` mantém o valor anterior e, se estava digitando, o texto. Embaixo, a mesma barra da view de logs mostra quanto os logs ocupam do tamanho máximo (`37% · 74 MB of 200 MB · 312 logs`). (ADR-044) |
| | `list columns`, `log`, `log size` (`[logs] columns`, `preview`, `preview_percent`) | As colunas da lista de logs, em ordem, digitadas como `edited started status name session bar size lines` (o padrão); `Enter` edita e salva, palavras que não são colunas aparecem como deixadas de fora. Onde fica o log selecionado (`below`, `right`, `above`, `left`) e quanto ocupa (20 a 80%, 50% por padrão), que `p` e `+`/`-` também mudam na view. (ADR-059) |
| | `terminals` (`[logs] terminals`) | Desligado (padrão): o que os painéis de terminal mostram não é gravado, para os logs não se encherem com o histórico do shell. Ligado: cada terminal novo grava a saída, como antes. Scripts, fluxos e comandos da IA são sempre gravados. (ADR-044) |
| **Updates** | `check for new versions` (`[update] check` no arquivo) | Ligado (padrão): o daemon procura releases novas no GitHub ao iniciar e uma vez por dia. Desligado, só procura quando o popup das atualizações pede (`c`). Instalar sempre espera o usuário. (ADR-047) |
| **Defaults** | `reset all to defaults` | Última linha: só `Enter`, duas vezes em até 1000 ms, volta todas as opções deste painel ao padrão, inclusive a pasta dos scripts e as teclas trocadas; setas, espaço e cliques não fazem nada nessa linha. Depois do primeiro `Enter` aparece `enter again to reset`, que some se o segundo não vier a tempo ou se a seleção sair da linha. As pastas de scripts extras e a política da IA, que não são editadas aqui, ficam. (ADR-040) |

O noct recebe as teclas na codificação legada, a mesma que o shell receberia direto do terminal. Nela, `Ctrl+Shift+A` chega igual a `Ctrl+A` e `Shift+Space` igual a `Space`, então `shift` só vale no prefixo como `Alt+Shift+letra` ou com F1–F12; o config recusa as demais combinações (ADR-012).

### Atalhos do terminal de fora

Atalhos do próprio terminal têm prioridade: se o kitty usa `Ctrl+L` para limpar a tela, a tecla nunca chega ao noct. Para esses casos, o noct define a variável de usuário `in_noct` enquanto roda, e o kitty pode deixar a tecla passar só quando o noct está em foco:

```conf
# kitty.conf: dentro do noct, Ctrl+L vai para o painel
map --when-focus-on var:in_noct ctrl+l
```

## Levar o config para outra máquina

`noct export` imprime uma linha só, `noct import <código>`, que traz para outra máquina o que foi exportado; num terminal, imprime antes um QR code dessa linha, para ler com o celular (`--no-qr` tira o QR). O código é o TOML comprimido (deflate) em base64 de URL depois de `noct1.`, então cabe numa linha e sobrevive a quebras de linha numa cópia.

- `noct export theme [nome]`: o tema (sem nome, o que está em uso), sobre a base dele quando ela vem com o noct, senão sobre `noct`, com as cores `[ansi]`.
- `noct export config`: só as configurações diferentes do padrão, sem as teclas. Importar muda só essas; as outras ficam como estão.
- `noct export keys` (ou `shortcuts`): as teclas trocadas (`[keys]`) e as binds próprias (`[[custom_binds]]`). Importar põe as do código no lugar das suas.

`noct import` mostra antes o que muda: cada configuração com o valor de agora e o novo (avisando quando muda o editor ou o gerenciador de arquivos, que são comandos), ou cada bind com o comando, script ou fluxo que ela roda. Só aplica com `y`; sem um terminal para perguntar, só com `--yes`. Um tema com o nome de um que já existe pergunta antes de substituir; com o nome de um embutido, pede outro com `--name`. O noct em execução lê o config novo quando começa de novo (`noct quit`, depois `noct`); temas novos aparecem na hora.

`noct import theme <arquivo>` lê um tema do kitty (`color0 #…`), do Ghostty (`palette = 0=#…`) ou do base16 (`base00: "…"`), e também um arquivo de tema do noct. O nome vem do arquivo (`Tokyo Night.conf` vira `tokyo-night`) ou de `--name`. As 16 cores vão para o `[ansi]`; o fundo e o texto, para `[background]`; o azul vira o destaque, o preto claro o texto apagado, o amarelo as mensagens, o magenta o corvo, o verde e o vermelho sucesso e erro ([temas.md](temas.md)). O ADR-064 tem os motivos.

## Atualizações

O noct mostra a versão que roda à direita da barra de tabs, antes do nome da sessão (`noct v0.1.0`; `noct dev` num build sem versão). Quando há uma release mais nova, ela aparece em seguida na cor de destaque (`↑ v0.2.0`), e depois de instalada, `v0.2.0 ready: restart`. (ADR-047)

`prefixo` + `c` (ou `Alt+C`) abre o popup **updates**. No topo, o que está acontecendo ou o que dá para fazer: procurando, `v0.2.0 is out: u installs it`, a versão já é a mais nova, ou o erro da última tentativa, e quando foi a última procura (`checked 2 h ago`). O popup mostra o que está guardado em `updates.json` e só pergunta ao GitHub quando nada foi procurado ainda ou com `c`. Embaixo, o changelog de cada release, da mais nova à mais antiga, com a data e o markdown formatado nas cores do tema (títulos em negrito, itens com `•`, `código` e links na cor de destaque do tema); as mais novas que esta levam `· new` e a que roda, `· this version`. `↑↓`/`jk` e a roda do mouse rolam, `PgUp`/`PgDn` e `Home`/`End` pulam. No rodapé, as ações que valem agora (`c check`, `u update`, `r restart`, `y copy`) aparecem com a tecla na cor de destaque e o nome na cor do texto, não apagadas como o resto das dicas.

| Tecla | O que faz |
|---|---|
| `c` | Procurar de novo; no máximo uma vez por minuto, e com o limite do GitHub esgotado, só depois da hora que ele informa (a dica some enquanto isso) |
| `u` | Instalar a mais nova, quando há uma: baixa o arquivo do sistema, confere o sha256 e troca o binário. Se a pasta do binário não é gravável pelo usuário, mostra o comando que instala com `sudo` |
| `y` | Copiar esse comando (OSC 52), para colar num terminal; depois é só reiniciar o noct |
| `r` | Depois de instalar: pergunta e reinicia o noct na versão nova. Os programas nos painéis param, e a sessão abre de novo como estava, como depois de um quit |
| `q` / `Esc` | Fechar |

Nada é instalado nem reiniciado sem uma tecla do usuário. Sem reiniciar, a versão nova vale no próximo `noct` depois de um quit. Um build `dev` não procura sozinho e não oferece instalar. Na linha de comando, `noct update` mostra o changelog das versões novas e pergunta antes de instalar, e `noct version` imprime a versão.

## Estética

- Tema definido por tokens (fundo, superfície, texto, acento, sucesso, erro, aviso) em `config.toml`; um tema escuro padrão com identidade própria e um claro.
- Bordas retas e discretas; o painel com foco destacado pela cor de acento. Um painel ou uma tab podem ter cores próprias (`prefixo` + `P`), que ficam na sessão; o fundo próprio de um painel funciona como o `background = theme`, só nele (ADR-051).
- Home com o título `noct` em blocos (cor de destaque) e o corvo de `internal/app/raven2.ascii` na cor das dicas, centralizados; o `raven.ascii` original, maior, fica na raiz do repositório.
- Suporte a truecolor com fallback para 256 cores.
- Em toda lista (config e binds, busca, scripts, logs, fluxos do inspect, sessões, MCP, escolhas), `PgUp`/`PgDn` andam uma página, deixando a última linha da página anterior à vista, e `Home`/`End` vão ao primeiro e ao último item (`listJump`); no popup de um passo, rolam o texto. Nos logs, com o calendário em foco, `PgUp`/`PgDn` mudam o mês.
- Listas que não cabem (config e binds, busca, scripts, logs) rolam deixando linhas visíveis em volta da seleção, acima e abaixo: 30% da altura da lista, pelo menos 4 e no máximo metade, para o próximo item aparecer antes de ser alcançado (`scrollMargin`).
- Animações por momento (abrir e fechar painel e tab, foco, mover, tela inteira, popup, hover, atividade), cada uma com um efeito (`01`, `fade`, `jitter`, `dissolve`, `wipe`, `grow`, `slide-left`, `slide-right`, `shine`) e um tempo, escolhidos em `Appearance → animations`; nunca redimensionam os programas e uma tecla as termina, menos as do foco ([animacoes.md](animacoes.md), ADR-053).

## Imagens

**Programas dentro dos painéis** (fastfetch, e qualquer programa que use o protocolo gráfico do kitty) mostram imagens quando o terminal de fora desenha os *Unicode placeholders* do kitty: kitty 0.28+ e Ghostty (ADR-014). O noct:

1. separa os comandos de imagem da saída do programa, na ordem em que chegam;
2. envia a imagem ao terminal de fora como posicionamento virtual (`U=1`), com um id único no noct;
3. escreve na grade do painel as células marcadoras (`U+10EEEE` + diacríticos), que o terminal troca pela imagem;
4. move o cursor como o kitty faria e responde às consultas do programa.

Como a imagem vira texto na grade, ela rola, é recortada pelas bordas do painel e some com `clear` junto com o resto. Em outros terminais os comandos de imagem são descartados, como antes. Não há suporte a animações, nem a apagar imagens por posição.

**As próprias views do noct.** As imagens das notas dos scripts aparecem no scripts panel ([scripts.md](scripts.md#na-tui)). No kitty e no Ghostty, em resolução cheia, pelo mesmo mecanismo dos painéis: a imagem vai uma vez para cada terminal conectado, como PNG, com um posicionamento virtual, e as células da nota levam os placeholders, então ela rola e é cortada como texto. Nos outros terminais, meios-blocos. Sixel e iTerm2 desenham na posição do cursor e não se encaixam no redesenho por células; ficam de fora, e os meios-blocos cobrem esses terminais.

## Qualidade de vida (lista viva)

- Feitos: aviso ao fim de uma execução fora de vista ([fluxos.md](fluxos.md)), `Ctrl` + clique em URLs e caminhos ([Mouse](#mouse)), horário por linha nos logs (`t`), busca e filtro no log (`/`, `n`, `N`, `f`) e filtro por regex num painel (`f` rolando).
- Re-executar o último fluxo com os mesmos parâmetros em uma tecla: fechado, `r` no inspect e na execução já fazem.
