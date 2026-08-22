# Protocolo de mensagens

Existem dois canais distintos: o **WebSocket de sinalização** (navegador ↔ servidor Go) e o **DataChannel WebRTC** (navegador ↔ navegador). Todas as mensagens são JSON em texto.

## 1. WebSocket de sinalização — `ws://<host>/ws`

O servidor só interpreta os campos `type` e `room_id`; qualquer outro `type` é **repassado sem alteração** para o outro participante da sala.

### Cliente → servidor

| `type` | Campos | Efeito |
|---|---|---|
| `create` | `room_id` | Cria/sobrescreve a sala e marca esta conexão como Host |
| `join` | `room_id` | Entra como Client se a sala existir e ainda não tiver Client |
| qualquer outro | livre | Encaminhado ao par (usado por `offer`, `answer`, `candidate`) |

Exemplo:

```json
{ "type": "create", "room_id": "arena-42" }
```

### Servidor → cliente

| Mensagem | Quando |
|---|---|
| `{"status":"room_created"}` | Resposta ao `create` |
| `{"status":"joined_success"}` | Resposta ao `join` bem-sucedido |
| `{"type":"peer_joined"}` | Enviada ao Host quando o Client entra |
| `{"error":"Sala cheia ou inexistente!"}` | `join` em sala inexistente ou já com dois jogadores |

O cliente exibe qualquer campo `error` em `#net-status`.

### Mensagens de negociação WebRTC (repassadas)

```json
{ "type": "offer",     "data": <RTCSessionDescription> }
{ "type": "answer",    "data": <RTCSessionDescription> }
{ "type": "candidate", "data": <RTCIceCandidate> }
```

Fluxo: o Host recebe `peer_joined` → envia `offer`; o Client responde `answer`; ambos trocam `candidate` enquanto o ICE coleta rotas.

## 2. DataChannel `arena` (P2P)

Criado pelo Host com `pc.createDataChannel("arena")`; o Client o recebe em `pc.ondatachannel`.

`syncGameState(fullState)` envia o estado completo da partida a cada mudança (início da rodada 1, acerto, fim de jogo). O formato é:

```json
{
  "round": 3,
  "currentProblem": { "n1": 7, "n2": 12, "op": "+", "answer": 19 },
  "isOver": false,
  "hostScore": 2,
  "clientScore": 1
}
```

Ao receber, o cliente copia `round`, `currentProblem` e `isOver`, e mapeia as pontuações conforme o papel:

- Host: `score = hostScore`, `rivalScore = clientScore`
- Client: `score = clientScore`, `rivalScore = hostScore`

Em seguida chama `renderGameUI()`.

Na direção do envio, `game.js` faz o mapeamento inverso ao montar o payload, sempre a partir da própria perspectiva:

```js
hostScore:   gameState.isHost ? gameState.score : gameState.rivalScore,
clientScore: gameState.isHost ? gameState.rivalScore : gameState.score
```

Não há confirmação nem número de sequência: o último estado recebido substitui o local.
