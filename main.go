package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"

	"github.com/gorilla/websocket"
)

// Estrutura para gerenciar as salas de sinalização
type Room struct {
	Host   *websocket.Conn
	Client *websocket.Conn
}

var (
	mutex sync.Mutex
	rooms = make(map[string]*Room)
	up    = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
)

// Servidor WebSocket de Sinalização
func signalingServer(w http.ResponseWriter, r *http.Request) {
	conn, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	var activeRoom *string
	var isHost bool

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var payload struct {
			Type   string `json:"type"`
			RoomID string `json:"room_id"`
		}

		if json.Unmarshal(msg, &payload) != nil {
			continue
		}

		mutex.Lock()
		switch payload.Type {
		case "create":
			rooms[payload.RoomID] = &Room{Host: conn}
			rID := payload.RoomID
			activeRoom = &rID
			isHost = true
			conn.WriteMessage(websocket.TextMessage, []byte(`{"status":"room_created"}`))

		case "join":
			room, exists := rooms[payload.RoomID]
			if exists && room.Client == nil {
				room.Client = conn
				rID := payload.RoomID
				activeRoom = &rID
				isHost = false
				room.Host.WriteMessage(websocket.TextMessage, []byte(`{"type":"peer_joined"}`))
				conn.WriteMessage(websocket.TextMessage, []byte(`{"status":"joined_success"}`))
			} else {
				conn.WriteMessage(websocket.TextMessage, []byte(`{"error":"Sala cheia ou inexistente!"}`))
			}

		default:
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
		mutex.Unlock()
	}

	mutex.Lock()
	if activeRoom != nil {
		delete(rooms, *activeRoom)
	}
	mutex.Unlock()
}

func main() {
	// Rota para a sinalização WebRTC
	http.HandleFunc("/ws", signalingServer)

	// Rota para servir a interface limpa da pasta "static"
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("🚀 Servidor modular pronto em http://localhost:%s...\n", port)
	http.ListenAndServe(":"+port, nil)
}
