import { initMenu } from './menu.js';
import { initGame, startPhase } from './game.js';

// Estado global compartilhado do jogo
export const gameState = {
    roomCode: "",
    isHost: false,
    round: 1,
    score: 0,
    rivalScore: 0,
    currentProblem: null,
    isOver: false
};

// Gerenciador de telas (Router simples)
export function showScreen(screenId) {
    document.getElementById("screen-menu").classList.add("hidden");
    document.getElementById("screen-game").classList.add("hidden");
    document.getElementById("screen-end").classList.add("hidden");
    
    document.getElementById(screenId).classList.remove("hidden");
}

// Inicializa a aplicação chamando o menu
document.addEventListener("DOMContentLoaded", () => {
    initMenu();
    initGame();
});

// Função chamada quando a conexão P2P é estabelecida com sucesso
export function onGameConnected() {
    showScreen("screen-game");
    startPhase(1); // Inicia a fase 1
}