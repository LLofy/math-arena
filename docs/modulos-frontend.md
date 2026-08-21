# Referência dos módulos do frontend

Arquivos em `math_arena/static/js/`. Todos são ES Modules carregados a partir de `orchestrator.js` (único `<script type="module">` do `index.html`).

## `orchestrator.js`

Ponto de entrada e dono do estado.

| Export | Assinatura | Descrição |
|---|---|---|
| `gameState` | objeto | Estado global compartilhado (ver [arquitetura.md](arquitetura.md#estado-do-jogo)) |
| `showScreen` | `(screenId: string) => void` | Esconde as três telas e mostra apenas a de id informado (`screen-menu`, `screen-game`, `screen-end`) |
| `onGameConnected` | `() => void` | Chamado por `network.js` quando o DataChannel abre: troca para a arena e, **só no Host**, inicia a rodada 1 |

No `DOMContentLoaded` chama `initMenu()` e `initGame()`.

## `menu.js`

| Export | Descrição |
|---|---|
| `initMenu()` | Abre o WebSocket via `initNetwork()` e registra os cliques em `#btn-host` e `#btn-join`, validando que o código da sala não está vazio |

## `network.js`

Toda a camada de rede. Mantém três variáveis de módulo: `ws` (WebSocket), `pc` (`RTCPeerConnection`) e `dataChannel`.

| Export | Descrição |
|---|---|
| `initNetwork()` | Decide a URL do WebSocket (local vs. nuvem) e registra o `onmessage` que trata `peer_joined`, `offer`, `answer`, `candidate` e `error` |
| `sendHostSignal(code)` | Marca `isHost = true`, envia `{type:"create"}` e atualiza `#net-status` |
| `sendJoinSignal(code)` | Marca `isHost = false`, envia `{type:"join"}` e atualiza `#net-status` |
| `syncGameState(fullState)` | Envia o estado completo pelo DataChannel, se ele estiver `open` |

Internas:

- `setupPeerConnection()` — cria a `RTCPeerConnection` com o STUN `stun:stun.l.google.com:19302`, propaga ICE candidates e cria (Host) ou recebe (Client) o canal `arena`.
- `bindChannelEvents()` — em `onopen` chama `onGameConnected()`; em `onmessage` aplica o estado recebido ao `gameState` e chama `renderGameUI()`.

Seleção de URL em `initNetwork()`:

```js
const isLocal = location.hostname === 'localhost' || location.hostname === '127.0.0.1';
const wsUrl = isLocal ? (wsProtocol + location.host + "/ws") : cloudServerUrl;
```

`cloudServerUrl` é uma constante que precisa ser editada antes de publicar — ver [deploy.md](deploy.md).

## `game.js`

| Export | Descrição |
|---|---|
| `initGame()` | Registra o `submit` de `#game-form`: compara a resposta com `gameState.currentProblem.answer`; acerto pontua, avança a rodada e publica o estado, erro mostra feedback |
| `startPhase(roundNum)` | Define a rodada, sorteia a conta e publica o estado |
| `renderGameUI()` | Redesenha rodada, conta e placar a partir do `gameState` — usado tanto pelo estado local quanto pelo recebido via P2P |

Internas:

- `generateProblem()` — dois operandos de 1 a 20, `+` nas rodadas 1–4 e `-` nas 5–8, trocando os operandos para evitar resultado negativo.
- `publishState()` — monta o payload, chama `syncGameState()` e em seguida `renderGameUI()`.
- `showFeedback(text)` — mensagem temporária (1,2s) em `#game-feedback`.
- `endGame()` — mostra `screen-end` comparando `score` com `rivalScore` (vitória, derrota ou empate).

> `game.js` e `network.js` se importam mutuamente (`syncGameState` ↔ `renderGameUI`). Isso funciona porque ES Modules içam as declarações `export function`; evite converter essas funções em `const`/arrow, que quebraria o ciclo.

## IDs do DOM usados

`screen-menu`, `screen-game`, `screen-end`, `room-code`, `btn-host`, `btn-join`, `net-status`, `round-num`, `math-problem`, `my-score`, `rival-score`, `game-form`, `player-input`, `game-feedback`, `winner-text`.

Renomear qualquer um deles exige atualizar `index.html` e os módulos correspondentes.
