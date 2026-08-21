# Arquitetura

## Visão geral

O Math Arena tem duas partes com responsabilidades bem separadas:

| Parte | Onde vive | Responsabilidade |
|---|---|---|
| Servidor de sinalização | `math_arena/main.go` | Manter um registro em memória de salas e repassar mensagens entre os dois navegadores até o P2P existir |
| Cliente do jogo | `math_arena/static/` | Toda a lógica de partida: telas, geração das contas, pontuação e sincronização via DataChannel |

Depois que a conexão WebRTC é estabelecida, **o servidor Go deixa de participar da partida**: os dados trafegam direto entre os navegadores. O servidor só continua servindo os arquivos estáticos.

```
Navegador A (Host)                Servidor Go                Navegador B (Client)
      |                          (/ws WebSocket)                     |
      |-- create room_id ------------->|                             |
      |                                |<--------- join room_id -----|
      |<-- peer_joined ----------------|---- joined_success -------->|
      |-- offer (SDP) ---------------->|---- offer ----------------->|
      |<-- answer (SDP) ---------------|<--- answer -----------------|
      |<-> candidate (ICE) ----------->|<-> candidate (ICE) <------->|
      |                                                              |
      |=========== RTCDataChannel "arena" (P2P direto) ==============|
```

## Componentes do servidor (`math_arena/main.go`)

- **`Room`** — struct com `Host` e `Client`, cada um um `*websocket.Conn`.
- **`rooms map[string]*Room`** — registro global de salas, protegido por `mutex sync.Mutex`.
- **`signalingServer`** — handler de `/ws`. Faz upgrade para WebSocket e entra num laço de leitura. Cada conexão guarda localmente `activeRoom` e `isHost`, o que define para quem repassar as mensagens.
- **`up` (Upgrader)** — `CheckOrigin` sempre retorna `true`, ou seja, aceita qualquer origem.
- **Rotas** — `/ws` (sinalização) e `/` (FileServer sobre `./static`).

Ao sair do laço (desconexão), o handler remove a sala do mapa.

## Componentes do cliente (`math_arena/static/js/`)

- **`orchestrator.js`** — dono do `gameState` compartilhado e do "router" de telas (`showScreen`). É o único script carregado pelo HTML (`type="module"`), e no `DOMContentLoaded` chama `initMenu()` e `initGame()`.
- **`menu.js`** — liga os botões *Criar Sala* / *Entrar na Sala* às funções de sinalização.
- **`network.js`** — WebSocket de sinalização, negociação WebRTC (offer/answer/ICE), criação do DataChannel `arena` e serialização do estado recebido para dentro do `gameState`.
- **`game.js`** — gera a conta da rodada, valida a resposta, incrementa pontuação, redesenha a tela (`renderGameUI`) e encerra a partida.

## Estado do jogo

`gameState` (exportado por `orchestrator.js`) é um objeto único compartilhado por todos os módulos:

| Campo | Tipo | Significado |
|---|---|---|
| `roomCode` | string | Código digitado no menu |
| `isHost` | boolean | Se este navegador criou a sala |
| `round` | number | Rodada atual (1–8) |
| `score` | number | Pontuação deste jogador |
| `rivalScore` | number | Pontuação do oponente |
| `currentProblem` | `{n1, n2, op, answer}` | Conta em exibição |
| `isOver` | boolean | Marca fim de partida |

Como `isHost` muda a perspectiva, `network.js` traduz os campos `hostScore`/`clientScore` recebidos para `score`/`rivalScore` locais.

## Ciclo de vida de uma partida

1. `DOMContentLoaded` → `initMenu()` abre o WebSocket, `initGame()` registra o submit do formulário.
2. Jogador cria ou entra numa sala; o servidor confirma e avisa o host.
3. O host cria a `RTCPeerConnection` e o DataChannel; segue offer/answer/ICE.
4. `dataChannel.onopen` → `onGameConnected()` → tela de jogo. Só o **Host** chama `startPhase(1)`; o Client apenas renderiza e espera o primeiro estado chegar.
5. A cada acerto, quem respondeu incrementa o próprio `score`, avança a rodada, sorteia a próxima conta e publica o estado completo pelo DataChannel — o oponente aplica o estado recebido e redesenha.
6. Passando da rodada 8, `isOver` vira `true` e os dois lados caem na tela final, comparando `score` com `rivalScore`.

> A autoridade é de quem responde primeiro (último estado enviado vence). É suficiente para um duelo 1x1, mas não impede trapaça: um cliente modificado pode enviar qualquer placar.
