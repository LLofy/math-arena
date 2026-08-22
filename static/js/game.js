import { gameState, showScreen } from './orchestrator.js';
import { syncGameState } from './network.js';

const TOTAL_ROUNDS = 8;

export function initGame() {
    document.getElementById("game-form").addEventListener("submit", (e) => {
        e.preventDefault();

        if (gameState.isOver || !gameState.currentProblem) return;

        const val = Number.parseInt(document.getElementById("player-input").value, 10);
        if (Number.isNaN(val)) return;

        if (val !== gameState.currentProblem.answer) {
            showFeedback("❌ Resposta incorreta!");
            return;
        }

        gameState.score++;
        gameState.round++;

        if (gameState.round > TOTAL_ROUNDS) {
            gameState.isOver = true;
        } else {
            generateProblem();
        }

        publishState();
    });
}

export function startPhase(roundNum) {
    gameState.round = roundNum;
    generateProblem();
    publishState();
}

// Atualiza a tela com o estado atual, seja ele local ou recebido do oponente
export function renderGameUI() {
    if (gameState.isOver) {
        endGame();
        return;
    }

    document.getElementById("round-num").innerText = gameState.round;
    document.getElementById("my-score").innerText = gameState.score;
    document.getElementById("rival-score").innerText = gameState.rivalScore;

    const problem = gameState.currentProblem;
    document.getElementById("math-problem").innerText = problem
        ? `${problem.n1} ${problem.op} ${problem.n2} = ?`
        : "Aguardando o anfitrião...";

    document.getElementById("player-input").value = "";
    document.getElementById("player-input").focus();
}

// Sorteia a conta da rodada; subtração nunca resulta em número negativo
function generateProblem() {
    let n1 = Math.floor(Math.random() * 20) + 1;
    let n2 = Math.floor(Math.random() * 20) + 1;
    const op = gameState.round > 4 ? "-" : "+";

    if (op === "-" && n1 < n2) {
        [n1, n2] = [n2, n1];
    }

    gameState.currentProblem = { n1, n2, op, answer: op === "+" ? n1 + n2 : n1 - n2 };
}

// Envia o estado para o oponente e redesenha a própria tela
function publishState() {
    syncGameState({
        round: gameState.round,
        currentProblem: gameState.currentProblem,
        isOver: gameState.isOver,
        hostScore: gameState.isHost ? gameState.score : gameState.rivalScore,
        clientScore: gameState.isHost ? gameState.rivalScore : gameState.score
    });
    renderGameUI();
}

function showFeedback(text) {
    const el = document.getElementById("game-feedback");
    el.innerText = text;
    setTimeout(() => { el.innerText = ""; }, 1200);
}

function endGame() {
    showScreen("screen-end");

    let result = "Empate Técnico!";
    if (gameState.score > gameState.rivalScore) result = "Você Venceu! 🏆";
    else if (gameState.score < gameState.rivalScore) result = "Oponente Venceu! 😢";

    document.getElementById("winner-text").innerText = result;
}
