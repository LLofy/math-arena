# Limitações e pontos em aberto

Levantamento do código atual. Não são instruções de correção — servem para documentar o comportamento real e orientar a evolução.

## Jogo

- **Sem autoridade sobre o estado.** Quem responde primeiro define o próximo estado e o oponente o aceita sem validação — um cliente modificado pode enviar qualquer placar.
- **Possível corrida em acertos simultâneos.** Se os dois respondem quase ao mesmo tempo, o último estado recebido sobrescreve o outro e um dos pontos pode se perder.
- **Reconexão não é tratada.** Se o DataChannel cai no meio da partida, não há aviso na tela nem tentativa de reconectar.
- **Sem cronômetro** por rodada ou por partida.
- **Dificuldade fixa:** rodadas 1–4 somas, 5–8 subtrações, operandos de 1 a 20; sem multiplicação/divisão nem níveis.

## Rede e servidor

- **Sem TURN.** Só STUN público; NAT simétrico pode impedir a conexão.
- **`CheckOrigin` aceita qualquer origem** — qualquer site pode abrir um WebSocket no servidor.
- **`create` sobrescreve sala existente**, expulsando silenciosamente uma partida em andamento com o mesmo código.
- **Desconexão apaga a sala inteira**, inclusive quando quem sai é o Client; o Host não recebe aviso de que ficou sozinho.
- **Sem heartbeat/ping-pong**, então conexões mortas só são percebidas na próxima leitura com erro.
- **Escritas no WebSocket sem tratamento de erro** e sem mutex por conexão (o `gorilla/websocket` não permite escritas concorrentes na mesma conexão).
- **Estado só em memória**: reiniciar o servidor derruba todas as salas.
- **Sem limite de salas ou rate limit** — o mapa pode crescer indefinidamente.

## Projeto

- Sem testes automatizados (nem Go nem frontend).
- `math_arena.exe` e `math_arena.zip` estão versionados no repositório (~15 MB); já existe `.gitignore` para novos artefatos, mas os arquivos atuais continuam no histórico até serem removidos com `git rm --cached`.
- Dois módulos Go convivem: `jogomatematica` na raiz (do protótipo `0.go`, que ainda declara `fyne` como dependência sem usá-la) e `jogomultiplayer` em `math_arena/`.
- `gorilla/websocket` aparece como `// indirect` no `go.mod`, embora seja dependência direta (`go mod tidy` corrige).
- CSS embutido no `index.html`; não há folha de estilos separada.
