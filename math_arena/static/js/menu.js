import { gameState } from './orchestrator.js';
import { initNetwork, sendHostSignal, sendJoinSignal } from './network.js';

export function initMenu() {
    // Inicializa a escuta do WebSocket assim que o menu carrega
    initNetwork();

    document.getElementById("btn-host").addEventListener("click", () => {
        const code = document.getElementById("room-code").value.trim();
        if(!code) { alert("Insira o código da sala!"); return; }
        sendHostSignal(code);
    });

    document.getElementById("btn-join").addEventListener("click", () => {
        const code = document.getElementById("room-code").value.trim();
        if(!code) { alert("Insira o código da sala!"); return; }
        sendJoinSignal(code);
    });
}