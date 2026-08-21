# ⚡ Math Arena

Jogo de duelo matemático 1x1 no navegador. Dois jogadores se conectam **peer-to-peer** (WebRTC) e disputam 8 rodadas de contas; um pequeno servidor em **Go** existe apenas para intermediar o aperto de mãos inicial (sinalização) e servir os arquivos estáticos.

- **Backend:** Go 1.27 + [gorilla/websocket](https://github.com/gorilla/websocket)
- **Frontend:** HTML + JavaScript (ES Modules), sem framework nem build step
- **Transporte do jogo:** WebRTC DataChannel (STUN público do Google)

## Como rodar

Pré-requisito: Go 1.27+.

```bash
cd math_arena
go mod download
go run main.go
```

O servidor sobe em <http://localhost:8080>.

Para jogar localmente, abra duas abas:

1. Na primeira, digite um código de sala (ex. `teste`) e clique **Criar Sala**.
2. Na segunda, digite o **mesmo** código e clique **Entrar na Sala**.
3. Quando o canal P2P abrir, as duas telas vão para a arena e a rodada 1 começa.

Build de um binário:

```bash
cd math_arena
go build -o math_arena .
./math_arena     # precisa ser executado com a pasta ./static ao lado
```

## Estrutura do repositório

```
.
├── math_arena/              # versão atual, modularizada
│   ├── main.go              # servidor Go: sinalização WebSocket + arquivos estáticos
│   ├── go.mod / go.sum
│   └── static/
│       ├── index.html       # as três telas (menu, jogo, fim) e o CSS
│       └── js/
│           ├── orchestrator.js  # estado global, troca de telas, bootstrap
│           ├── menu.js          # ações de criar/entrar em sala
│           ├── network.js       # WebSocket de sinalização + WebRTC/DataChannel
│           └── game.js          # contas, pontuação, renderização e fim de jogo
├── 0.go                     # protótipo monolítico (servidor + HTML embutido) — legado
└── go.mod / go.sum          # módulo `jogomatematica` do protótipo
```

O protótipo `0.go` é a versão anterior a tudo estar separado em módulos; ele é mantido só como referência histórica e **não** é o alvo de novas mudanças.

## Documentação

| Documento | Conteúdo |
|---|---|
| [docs/arquitetura.md](docs/arquitetura.md) | Visão geral, componentes e fluxo de uma partida |
| [docs/protocolo.md](docs/protocolo.md) | Mensagens do WebSocket de sinalização e do DataChannel |
| [docs/modulos-frontend.md](docs/modulos-frontend.md) | Referência de cada módulo JS e suas funções exportadas |
| [docs/deploy.md](docs/deploy.md) | Publicação do servidor de sinalização e configuração de URL |
| [docs/limitacoes.md](docs/limitacoes.md) | Pontos em aberto e comportamentos conhecidos |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Como contribuir, padrões de código e checklist de PR |

## Regras do jogo

- 8 rodadas. Rodadas 1–4 são somas; 5–8 são subtrações (sem resultado negativo).
- Operandos aleatórios de 1 a 20.
- Rodada e conta são as mesmas para os dois jogadores: quem acerta primeiro pontua e sorteia a próxima.
- Resposta errada mostra feedback e não avança a rodada.
- No fim, vence quem tiver mais pontos; placares iguais dão empate.
