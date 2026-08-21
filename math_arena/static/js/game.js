import { gameState, showScreen } from './orchestrator.js';

export function initGame() {
    document.getElementById("game-form").addEventListener("submit", (e) => {
        e.preventDefault();
        const val = parseInt(document.getElementById("player-input").value);
        
        if (val === gameState.currentProblem.answer) {
            gameState.score++;
            gameState.round++;
            
            if (gameState.round > 8) {
                endGame();
            } else {
                // Volta para o orquestrador/controlador preparar a próxima fase/rodada
                startPhase(gameState.round);
            }
        }
    });
}

export function startPhase(roundNum) {
    gameState.round = roundNum;
    document.getElementById("round-num").innerText = gameState.round;
    
    // Lógica para gerar a fase/conta matemática
    const n1 = Math.floor(Math.random() * 20) + 1;
    const n2 = Math.floor(Math.random() * 20) + 1;
    const op = roundNum > 4 ? "-" : "+"; // Exemplo: fases mais avançadas usam subtração
    
    const answer = op === "+" ? (n1 + n2) : (n1 - n2);
    gameState.currentProblem = { n1, n2, op, answer };
    
    document.getElementById("math-problem").innerText = `${n1} ${op} ${n2} = ?`;
    document.getElementById("player-input").value = "";
    document.getElementById("player-input").focus();
    document.getElementById("my-score").innerText = gameState.score;
}

function endGame() {
    showScreen("screen-end");
    document.getElementById("winner-text").innerText = gameState.score >= 5 ? "Você Venceu! 🏆" : "Fim de Jogo!";
}