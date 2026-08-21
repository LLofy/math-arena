import { gameState, onGameConnected } from './orchestrator.js';
import { renderGameUI } from './game.js';

let ws;
let pc;
let dataChannel;

// Inicializa a conexão WebSocket com o servidor de sinalização
export function initNetwork() {
    // Lógica inteligente: detecta se está local ou na nuvem
    const isLocal = window.location.hostname === 'localhost' || window.location.hostname === '127.0.0.1';
    const wsProtocol = window.location.protocol === 'https:' ? 'wss://' : 'ws://';
    
    // Substitua abaixo pela URL real do Render.com quando hospedar o servidor Go
    const cloudServerUrl = "wss://seu-servidor-de-sinalizacao.onrender.com/ws"; 
    
    const wsUrl = isLocal ? (wsProtocol + window.location.host + "/ws") : cloudServerUrl;
    ws = new WebSocket(wsUrl);

    // Escuta as mensagens vindas do servidor de sinalização
    ws.onmessage = async (event) => {
        const msg = JSON.parse(event.data);

        if (msg.type === "peer_joined" && gameState.isHost) {
            // Oponente entrou na sala; o Host inicia a oferta WebRTC
            setupPeerConnection();
            const offer = await pc.createOffer();
            await pc.setLocalDescription(offer);
            ws.send(JSON.stringify({ type: "offer", data: pc.localDescription }));
        } else if (msg.type === "offer") {
            // Cliente recebe a oferta, configura e responde
            if (!pc) setupPeerConnection();
            await pc.setRemoteDescription(new RTCSessionDescription(msg.data));
            const answer = await pc.createAnswer();
            await pc.setLocalDescription(answer);
            ws.send(JSON.stringify({ type: "answer", data: pc.localDescription }));
        } else if (msg.type === "answer") {
            // Host recebe a resposta e finaliza o aperto de mãos
            await pc.setRemoteDescription(new RTCSessionDescription(msg.data));
        } else if (msg.type === "candidate") {
            // Adiciona rotas de rede ICE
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
}

// Envia comando para criar a sala no servidor Go
export function sendHostSignal(code) {
    gameState.roomCode = code;
    gameState.isHost = true;
    ws.send(JSON.stringify({ type: "create", room_id: code }));
    document.getElementById("net-status").style.color = "#38bdf8";
    document.getElementById("net-status").innerText = "Aguardando oponente entrar na sala...";
}

// Envia comando para entrar na sala no servidor Go
export function sendJoinSignal(code) {
    gameState.roomCode = code;
    gameState.isHost = false;
    ws.send(JSON.stringify({ type: "join", room_id: code }));
    document.getElementById("net-status").style.color = "#38bdf8";
    document.getElementById("net-status").innerText = "Conectando...";
}

// Configura os protocolos de rede P2P (WebRTC + STUN do Google)
function setupPeerConnection() {
    pc = new RTCPeerConnection({ iceServers: [{ urls: 'stun:stun.l.google.com:19302' }] });

    pc.onicecandidate = (event) => {
        if (event.candidate) {
            ws.send(JSON.stringify({ type: "candidate", data: event.candidate }));
        }
    };

    if (gameState.isHost) {
        dataChannel = pc.createDataChannel("arena");
        bindChannelEvents();
    } else {
        pc.ondatachannel = (e) => {
            dataChannel = e.channel;
            bindChannelEvents();
        };
    }
}

// Vincula os eventos do canal de dados direto entre os jogadores
function bindChannelEvents() {
    dataChannel.onopen = () => {
        // Conexão P2P aberta com sucesso! Chama o orquestrador para mudar para a tela de jogo
        onGameConnected();
    };

    dataChannel.onmessage = (e) => {
        // Recebe atualizações de estado enviadas pelo oponente em tempo real
        const receivedState = JSON.parse(e.data);
        
        gameState.round = receivedState.round;
        gameState.currentProblem = receivedState.currentProblem;
        gameState.isOver = receivedState.isOver;

        if (gameState.isHost) {
            gameState.score = receivedState.hostScore;
            gameState.rivalScore = receivedState.clientScore;
        } else {
            gameState.score = receivedState.clientScore;
            gameState.rivalScore = receivedState.hostScore;
        }

        renderGameUI();
    };
}

// Envia o estado atual do jogo diretamente para o oponente via P2P
export function syncGameState(fullState) {
    if (dataChannel && dataChannel.readyState === "open") {
        dataChannel.send(JSON.stringify(fullState));
    }
}