package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Room representa uma sala de jogo na nuvem.
// Ela guarda a conexão WebSocket do Anfitrião (Host) e do Desafiante (Client).
type Room struct {
	Host   *websocket.Conn
	Client *websocket.Conn
}

var (
	mutex sync.Mutex               // Protege o mapa de salas para evitar conflitos quando múltiplos usuários entram ao mesmo tempo.
	rooms = make(map[string]*Room) // Armazena todas as salas ativas mapeadas pelo ID (ex: "1234" -> Room).
	up    = websocket.Upgrader{    // Configura o upgrader do WebSocket, liberando o acesso CORS para testes locais e externos.
		CheckOrigin: func(r *http.Request) bool { return true },
	}
)

// signalingServer gerencia a conexão WebSocket que serve como "ponto de encontro" (sinalização).
func signalingServer(w http.ResponseWriter, r *http.Request) {
	// Transforma a requisição HTTP comum em uma conexão WebSocket persistente.
	conn, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close() // Garante que a conexão será fechada ao encerrar a função.

	var activeRoom *string // Guarda o ID da sala em que este usuário está conectado.
	var isHost bool        // Identifica se este usuário é quem criou a sala.

	// Loop infinito para escutar mensagens vindas do cliente via WebSocket.
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break // Se o usuário cair ou fechar a aba, sai do loop.
		}

		// Estrutura básica para ler o tipo de comando enviado (create, join, etc.).
		var payload struct {
			Type   string `json:"type"`
			RoomID string `json:"room_id"`
		}

		// Se a mensagem não estiver no formato JSON esperado, ignora e continua.
		if json.Unmarshal(msg, &payload) != nil {
			continue
		}

		mutex.Lock() // Trava o mutex para alterar o mapa de salas com segurança.
		switch payload.Type {
		case "create":
			// O usuário quer criar uma sala.
			rooms[payload.RoomID] = &Room{Host: conn}
			rID := payload.RoomID
			activeRoom = &rID
			isHost = true
			conn.WriteMessage(websocket.TextMessage, []byte(`{"status":"room_created"}`))

		case "join":
			// O usuário quer entrar em uma sala existente.
			room, exists := rooms[payload.RoomID]
			if exists && room.Client == nil {
				room.Client = conn
				rID := payload.RoomID
				activeRoom = &rID
				isHost = false
				// Avisa o Host que o oponente chegou na sala.
				room.Host.WriteMessage(websocket.TextMessage, []byte(`{"type":"peer_joined"}`))
				conn.WriteMessage(websocket.TextMessage, []byte(`{"status":"joined_success"}`))
			} else {
				// Sala cheia ou não encontrada.
				conn.WriteMessage(websocket.TextMessage, []byte(`{"error":"Sala cheia ou inexistente!"}`))
			}

		default:
			// Qualquer outra mensagem (offer, answer, candidate) é repassada diretamente para o outro jogador da sala.
			if activeRoom != nil {
				room := rooms[*activeRoom]
				if room != nil {
					if isHost && room.Client != nil {
						room.Client.WriteMessage(websocket.TextMessage, msg)
					} else if !isHost && room.Host != nil {
						room.Host.WriteMessage(websocket.TextMessage, msg)
					}
				}
			}
		}
		mutex.Unlock() // Libera o mutex após processar a mensagem.
	}

	// Limpeza: quando o usuário desconecta, apaga a sala correspondente.
	mutex.Lock()
	if activeRoom != nil {
		delete(rooms, *activeRoom)
	}
	mutex.Unlock()
}

// webUI serve a página HTML do jogo diretamente pelo servidor Go.
func webUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(`
<!DOCTYPE html>
<html lang="pt-BR">
<head>
    <meta charset="UTF-8">
    <title>Math Arena P2P</title>
    <style>
        /* Estilização moderna em modo escuro para o jogo */
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background: #090d16; color: #f8fafc; display: flex; justify-content: center; align-items: center; height: 100vh; margin: 0; }
        .box { background: #131d31; padding: 35px; border-radius: 16px; box-shadow: 0 20px 40px rgba(0,0,0,0.5); width: 420px; text-align: center; border: 1px solid #1e293b; }
        input { padding: 12px; width: 85%; font-size: 16px; margin: 12px 0; border-radius: 8px; border: 1px solid #334155; background: #090d16; color: #fff; text-align: center; outline: none; transition: 0.2s; }
        input:focus { border-color: #6366f1; }
        button { background: #6366f1; color: white; border: none; padding: 12px 24px; font-size: 16px; border-radius: 8px; cursor: pointer; width: 90%; font-weight: bold; transition: 0.2s; margin-top: 5px; }
        button:hover { background: #4f46e5; }
        .hidden { display: none !important; }
        .battle-grid { display: flex; justify-content: space-between; margin: 25px 0; background: #090d16; padding: 15px; border-radius: 10px; border: 1px solid #1e293b; }
        .player-card { width: 45%; }
        .score-val { font-size: 28px; font-weight: bold; color: #38bdf8; margin-top: 5px; }
        .math-display { font-size: 32px; color: #facc15; font-weight: bold; margin: 20px 0; letter-spacing: 2px; }
    </style>
</head>
<body>
    <div class="box">
        <!-- TELA 1: MENU INICIAL (CRIAR OU ENTRAR NA SALA) -->
        <div id="screen-menu">
            <h2>⚡ Math Arena P2P</h2>
            <p style="color: #94a3b8; font-size: 14px; margin-bottom: 20px;">Duelo matemático direto via WebRTC</p>
            <input type="text" id="room-code" placeholder="Código da Sala (ex: 9988)" autocomplete="off">
            <button onclick="hostGame()">Criar Sala</button>
            <button onclick="joinGame()" style="background: #10b981; margin-top: 10px;">Entrar na Sala</button>
            <p id="net-status" style="font-size: 13px; color: #f43f5e; margin-top: 15px;"></p>
        </div>

        <!-- TELA 2: ARENA DE JOGO (ONDE OS CÁLCULOS ACONTECEM) -->
        <div id="screen-game" class="hidden">
            <div style="font-size: 13px; color: #94a3b8; text-transform: uppercase; letter-spacing: 1px;">Rodada <span id="round-num">1</span> / 8</div>
            <div class="math-display" id="math-problem">Carregando...</div>
            
            <div class="battle-grid">
                <div class="player-card">
                    <div style="font-size: 12px; color: #94a3b8;">VOCÊ</div>
                    <div class="score-val" id="my-score">0</div>
                </div>
                <div style="border-left: 1px solid #1e293b;"></div>
                <div class="player-card">
                    <div style="font-size: 12px; color: #94a3b8;">OPONENTE</div>
                    <div class="score-val" id="rival-score">0</div>
                </div>
            </div>

            <form onsubmit="submitAnswer(event)">
                <input type="number" id="player-input" autofocus autocomplete="off" required placeholder="Sua resposta">
                <button type="submit">Enviar</button>
            </form>
            <p id="game-feedback" style="font-size: 13px; min-height: 20px; margin-top: 10px; color: #38bdf8;"></p>
        </div>

        <!-- TELA 3: TELA DE VITÓRIA / FIM DE JOGO -->
        <div id="screen-end" class="hidden">
            <h2>Fim de Batalha 🏆</h2>
            <h1 id="winner-text" style="color: #10b981; margin: 25px 0; font-size: 24px;">---</h1>
            <button onclick="location.reload()" style="background: #8b5cf6;">Jogar Novamente</button>
        </div>
    </div>

    <script>
        // LÓGICA DE CONEXÃO INTELIGENTE:
        // Detecta se está rodando localmente no PC ou se já foi compilado para aplicativo/nuvem.
        const isLocal = window.location.hostname === 'localhost' || window.location.hostname === '127.0.0.1';
        const wsProtocol = window.location.protocol === 'https:' ? 'wss://' : 'ws://';
        const cloudServerUrl = "wss://seu-servidor-de-sinalizacao.onrender.com/ws"; // URL de produção na nuvem (substituir depois)
        
        const wsUrl = isLocal ? (wsProtocol + window.location.host + "/ws") : cloudServerUrl;
        const ws = new WebSocket(wsUrl); // Abre a conexão WebSocket com o servidor de sinalização.

        let pc, dataChannel; // Variáveis do WebRTC (Conexão P2P e Canal de Dados)
        let isHost = false;  // Define se o jogador atual é o criador da sala
        
        // Estado centralizado do jogo compartilhado entre os jogadores
        let state = {
            n1: 0, n2: 0, op: '+', answer: 0,
            round: 1, hostScore: 0, clientScore: 0, isOver: false
        };

        // Gerencia todas as mensagens recebidas pelo WebSocket (Sinalização WebRTC)
        ws.onmessage = async (event) => {
            const msg = JSON.parse(event.data);

            if (msg.type === "peer_joined" && isHost) {
                // Se o oponente entrou na sala e nós somos o Host, iniciamos a oferta WebRTC.
                setupPeerConnection();
                const offer = await pc.createOffer();
                await pc.setLocalDescription(offer);
                ws.send(JSON.stringify({ type: "offer", data: pc.localDescription }));
            } else if (msg.type === "offer") {
                // Recebeu a oferta do Host; configura a conexão e envia uma resposta (answer).
                if (!pc) setupPeerConnection();
                await pc.setRemoteDescription(new RTCSessionDescription(msg.data));
                const answer = await pc.createAnswer();
                await pc.setLocalDescription(answer);
                ws.send(JSON.stringify({ type: "answer", data: pc.localDescription }));
            } else if (msg.type === "answer") {
                // O Host recebe a resposta da oferta do cliente e finaliza o aperto de mãos.
                await pc.setRemoteDescription(new RTCSessionDescription(msg.data));
            } else if (msg.type === "candidate") {
                // Adiciona rotas de rede (ICE Candidates) para achar o melhor caminho entre os dispositivos.
                if (pc) {
                    try {
                        await pc.addIceCandidate(new RTCIceCandidate(msg.data));
                    } catch (e) {
                        console.error("Erro ao adicionar ICE candidate:", e);
                    }
                }
            } else if (msg.error) {
                document.getElementById("net-status").innerText = msg.error;
            }
        };

        // Ação acionada ao clicar em "Criar Sala"
        function hostGame() {
            const code = document.getElementById("room-code").value.trim();
            if(!code) { alert("Insira o código da sala!"); return; }
            isHost = true;
            ws.send(JSON.stringify({ type: "create", room_id: code }));
            document.getElementById("net-status").style.color = "#38bdf8";
            document.getElementById("net-status").innerText = "Aguardando oponente entrar na sala...";
        }

        // Ação acionada ao clicar em "Entrar na Sala"
        function joinGame() {
            const code = document.getElementById("room-code").value.trim();
            if(!code) { alert("Insira o código da sala!"); return; }
            isHost = false;
            ws.send(JSON.stringify({ type: "join", room_id: code }));
            document.getElementById("net-status").style.color = "#38bdf8";
            document.getElementById("net-status").innerText = "Conectando...";
        }

        // Configura o objeto principal do WebRTC e servidores STUN para travessia de NAT
        function setupPeerConnection() {
            pc = new RTCPeerConnection({ iceServers: [{ urls: 'stun:stun.l.google.com:19302' }] });

            // Envia os candidatos de rede descobertos para o oponente via WebSocket
            pc.onicecandidate = (event) => {
                if (event.candidate) {
                    ws.send(JSON.stringify({ type: "candidate", data: event.candidate }));
                }
            };

            if (isHost) {
                // Host cria o canal de dados P2P direto
                dataChannel = pc.createDataChannel("arena");
                bindChannelEvents();
            } else {
                // Cliente escuta e captura o canal de dados criado pelo Host
                pc.ondatachannel = (e) => {
                    dataChannel = e.channel;
                    bindChannelEvents();
                };
            }
        }

        // Configura os eventos do canal de dados direto entre os jogadores
        function bindChannelEvents() {
            dataChannel.onopen = () => {
                // Quando a conexão P2P for estabelecida, esconde o menu e mostra o jogo!
                document.getElementById("screen-menu").classList.add("hidden");
                document.getElementById("screen-game").classList.remove("hidden");
                if (isHost) {
                    generateProblem(); // Host gera a primeira continha
                    syncState();       // Sincroniza com o oponente
                }
            };

            // Recebe atualizações de estado do jogo enviadas diretamente pelo oponente
            dataChannel.onmessage = (e) => {
                state = JSON.parse(e.data);
                renderUI();
            };
        }

        // Gera uma operação matemática aleatória de soma ou subtração (valores de 1 a 25)
        function generateProblem() {
            state.n1 = Math.floor(Math.random() * 25) + 1;
            state.n2 = Math.floor(Math.random() * 25) + 1;
            if (Math.random() > 0.5) {
                state.op = "+";
                state.answer = state.n1 + state.n2;
            } else {
                if (state.n1 < state.n2) { let t = state.n1; state.n1 = state.n2; state.n2 = t; }
                state.op = "-";
                state.answer = state.n1 - state.n2;
            }
        }

        // Envia o estado atual do jogo diretamente para o oponente via P2P e atualiza a tela
        function syncState() {
            if (dataChannel && dataChannel.readyState === "open") {
                dataChannel.send(JSON.stringify(state));
            }
            renderUI();
        }

        // Atualiza os elementos visuais da interface (placar, rodada, expressão matemática)
        function renderUI() {
            if (state.isOver) {
                // Se o jogo acabou (passou de 8 rodadas), mostra a tela de vitória/derrota
                document.getElementById("screen-game").classList.add("hidden");
                document.getElementById("screen-end").classList.remove("hidden");
                
                let res = "Empate Técnico!";
                if (state.hostScore > state.clientScore) res = isHost ? "Você Venceu a Batalha! 🏆" : "Oponente Venceu! 😢";
                else if (state.clientScore > state.hostScore) res = !isHost ? "Você Venceu a Batalha! 🏆" : "Oponente Venceu! 😢";
                
                document.getElementById("winner-text").innerText = res;
                return;
            }

            document.getElementById("round-num").innerText = state.round;
            document.getElementById("math-problem").innerText = state.n1 + " " + state.op + " " + state.n2 + " = ?";
            
            // Define corretamente a visualização da pontuação dependendo de quem está jogando
            if (isHost) {
                document.getElementById("my-score").innerText = state.hostScore;
                document.getElementById("rival-score").innerText = state.clientScore;
            } else {
                document.getElementById("my-score").innerText = state.clientScore;
                document.getElementById("rival-score").innerText = state.hostScore;
            }

            document.getElementById("player-input").value = "";
            document.getElementById("player-input").focus();
        }

        // Valida a resposta enviada pelo usuário no formulário de cálculo
        function submitAnswer(e) {
            e.preventDefault();
            const val = parseInt(document.getElementById("player-input").value);

            if (val === state.answer) {
                // Se acertou, incrementa a pontuação
                if (isHost) state.hostScore++;
                else state.clientScore++;

                state.round++;
                if (state.round > 8) {
                    state.isOver = true; // Acabou o limite de rodadas
                } else {
                    generateProblem();   // Gera o próximo desafio matemático
                }
                syncState(); // Sincroniza a mudança com o oponente
            } else {
                // Feedback visual rápido de erro
                document.getElementById("game-feedback").innerText = "❌ Resposta incorreta!";
                setTimeout(() => document.getElementById("game-feedback").innerText = "", 1200);
            }
        }
    </script>
</body>
</html>
    `))
}

// Função principal que inicializa o servidor web na porta 8080
func main() {
	http.HandleFunc("/", webUI)             // Rota padrão para carregar a interface do jogo
	http.HandleFunc("/ws", signalingServer) // Rota WebSocket para gerenciamento das salas

	fmt.Println("🚀 Servidor pronto para testes locais e preparado para nuvem na porta 8080...")
	http.ListenAndServe(":8080", nil)
}
