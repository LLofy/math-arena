---
name: testing-math-arena-p2p
description: How to run and end-to-end test the Math Arena P2P (WebRTC) duel locally, including the two-window browser setup needed to exercise host/client state sync.
---

# Testing Math Arena (P2P duel)

## Running the app
- Go may not be on PATH: `export PATH=$PATH:/usr/local/go/bin` (the repo blueprint also appends it to `$ENVRC`).
- Start the signaling + static server: `cd math_arena && go run main.go` → http://localhost:8080
  (serves `./static` and the WebSocket endpoint `/ws`).
- No database, no credentials, no login. **Devin Secrets Needed:** none.
- Frontend is plain HTML + ES Modules with no build step, so always hard reload
  (`ctrl+shift+r`) after editing `static/js/*.js` — module caching otherwise hides changes.

## Two-window setup (required for any gameplay test)
The game is peer-to-peer, so a single tab can never reach the arena. Open two independent
Chrome windows side by side (screen is 1600x1200 real / 1024x768 in the computer-tool space):

```
google-chrome --new-window --window-position=0,0 --window-size=800,1200 "http://localhost:8080/" &
wmctrl -i -r <id_left>  -e 0,0,0,800,1160
wmctrl -i -r <id_right> -e 0,800,0,800,1160   # get ids from `wmctrl -l -G`
```

Do not use `xdotool key super+Up` for window management; use `wmctrl` geometry as above.
Side-by-side windows are what makes the recording legible: the reviewer sees the sync happen.

## Flow to reach the arena
1. LEFT window: type a room code (e.g. `teste`) into "Código da Sala" → click **Criar Sala**.
   `#net-status` shows "Aguardando oponente entrar na sala..." and the window stays on the menu.
2. RIGHT window: type the SAME code → click **Entrar na Sala**. Both windows switch to the arena
   once the WebRTC DataChannel opens (STUN `stun.l.google.com:19302`; works fine on localhost).
3. Joining an unknown code makes the Go server reply `{"error":"Sala cheia ou inexistente!"}`
   (`math_arena/main.go`), rendered into `#net-status`. Hard reload afterwards to reset the socket.

## Gotchas found while testing
- Pressing Enter in `#player-input` did not reliably submit the form via synthetic typing —
  click the **Enviar** button instead.
- Wrong-answer feedback in `#game-feedback` auto-clears after ~1.2s (`setTimeout` in `game.js`),
  so screenshot IMMEDIATELY after clicking Enviar or you will miss it.
- Only the host generates problems (`onGameConnected` → `startPhase(1)` when `isHost`); the client
  shows "Aguardando o anfitrião..." until the first DataChannel message arrives. If the client is
  stuck on that text, the state sync (`syncGameState` / `renderGameUI`) is broken.
- Rounds 1-4 are `+`, rounds 5-8 are `-` with operands swapped so the result is never negative.
- A `favicon.ico` 404 is the only expected console error; anything else is a real regression.
- To force a non-tie ending, deliberately answer 5 rounds in one window and 3 in the other —
  otherwise a 4-4 tie hides the win/lose branches of `endGame()`.
