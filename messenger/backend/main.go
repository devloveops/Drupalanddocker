package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

type Message struct {
	ID        int       `json:"id"`
	ChatID    string    `json:"chat_id"`
	SenderID  string    `json:"sender_id"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

type Chat struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Messages []Message `json:"messages"`
}

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

var (
	messages   = make(map[string][]Message)
	chats      = make(map[string]Chat)
	users      = make(map[string]User)
	clients    = make(map[*websocket.Conn]string)
	clientsMux sync.RWMutex
	messageID  = 0
	upgrader   = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
)

func init() {
	// Создадим тестовые данные
	users["user1"] = User{ID: "user1", Username: "alice"}
	users["user2"] = User{ID: "user2", Username: "bob"}
	
	chats["chat1"] = Chat{
		ID:   "chat1",
		Name: "Alice & Bob",
		Messages: []Message{
			{ID: 1, ChatID: "chat1", SenderID: "user1", Content: "Привет!", Timestamp: time.Now()},
			{ID: 2, ChatID: "chat1", SenderID: "user2", Content: "Как дела?", Timestamp: time.Now()},
		},
	}
	messages["chat1"] = chats["chat1"].Messages
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	clientsMux.Lock()
	clients[conn] = userID
	clientsMux.Unlock()

	defer func() {
		clientsMux.Lock()
		delete(clients, conn)
		clientsMux.Unlock()
		conn.Close()
	}()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var messageData struct {
			ChatID  string `json:"chat_id"`
			Content string `json:"content"`
		}

		if err := json.Unmarshal(msg, &messageData); err != nil {
			continue
		}

		messageID++
		newMessage := Message{
			ID:        messageID,
			ChatID:    messageData.ChatID,
			SenderID:  userID,
			Content:   messageData.Content,
			Timestamp: time.Now(),
		}

		messages[messageData.ChatID] = append(messages[messageData.ChatID], newMessage)
		
		// Отправим сообщение всем подключенным клиентам
		broadcastMessage(newMessage)
	}
}

func broadcastMessage(msg Message) {
	clientsMux.RLock()
	defer clientsMux.RUnlock()

	msgJSON, _ := json.Marshal(map[string]interface{}{
		"type":    "new_message",
		"message": msg,
	})

	for client := range clients {
		client.WriteMessage(websocket.TextMessage, msgJSON)
	}
}

func getChats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	chatList := make([]Chat, 0, len(chats))
	for _, chat := range chats {
		chatList = append(chatList, chat)
	}
	json.NewEncoder(w).Encode(chatList)
}

func getMessages(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID := vars["chat_id"]

	w.Header().Set("Content-Type", "application/json")
	if chatMessages, ok := messages[chatID]; ok {
		json.NewEncoder(w).Encode(chatMessages)
	} else {
		json.NewEncoder(w).Encode([]Message{})
	}
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userList := make([]User, 0, len(users))
	for _, user := range users {
		userList = append(userList, user)
	}
	json.NewEncoder(w).Encode(userList)
}

func createChat(w http.ResponseWriter, r *http.Request) {
	var chatData struct {
		Name   string   `json:"name"`
		UserIDs []string `json:"user_ids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&chatData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	chatID := fmt.Sprintf("chat%d", len(chats)+1)
	newChat := Chat{
		ID:       chatID,
		Name:     chatData.Name,
		Messages: []Message{},
	}

	chats[chatID] = newChat
	messages[chatID] = []Message{}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newChat)
}

func main() {
	r := mux.NewRouter()

	// API маршруты
	r.HandleFunc("/api/chats", getChats).Methods("GET")
	r.HandleFunc("/api/chats", createChat).Methods("POST")
	r.HandleFunc("/api/chats/{chat_id}/messages", getMessages).Methods("GET")
	r.HandleFunc("/api/users", getUsers).Methods("GET")

	// WebSocket маршрут
	r.HandleFunc("/ws", handleWebSocket)

	// CORS middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	})

	fmt.Println("Сервер запущен на порту 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}
