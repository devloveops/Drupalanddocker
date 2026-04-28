import React, { useState, useEffect, useRef } from 'react';
import ReactDOM from 'react-dom/client';

const API_URL = 'http://localhost:8080/api';
const WS_URL = 'ws://localhost:8080/ws';

function App() {
    const [chats, setChats] = useState([]);
    const [selectedChat, setSelectedChat] = useState(null);
    const [messages, setMessages] = useState([]);
    const [newMessage, setNewMessage] = useState('');
    const [currentUser] = useState('user1');
    const wsRef = useRef(null);
    const messagesEndRef = useRef(null);

    useEffect(() => {
        fetchChats();
        connectWebSocket();

        return () => {
            if (wsRef.current) {
                wsRef.current.close();
            }
        };
    }, []);

    useEffect(() => {
        if (selectedChat) {
            fetchMessages(selectedChat.id);
        }
    }, [selectedChat]);

    useEffect(() => {
        scrollToBottom();
    }, [messages]);

    const scrollToBottom = () => {
        messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
    };

    const fetchChats = async () => {
        try {
            const response = await fetch(`${API_URL}/chats`);
            const data = await response.json();
            setChats(data);
        } catch (error) {
            console.error('Error fetching chats:', error);
        }
    };

    const fetchMessages = async (chatId) => {
        try {
            const response = await fetch(`${API_URL}/chats/${chatId}/messages`);
            const data = await response.json();
            setMessages(data);
        } catch (error) {
            console.error('Error fetching messages:', error);
        }
    };

    const connectWebSocket = () => {
        wsRef.current = new WebSocket(`${WS_URL}?user_id=${currentUser}`);

        wsRef.current.onopen = () => {
            console.log('WebSocket connected');
        };

        wsRef.current.onmessage = (event) => {
            const data = JSON.parse(event.data);
            if (data.type === 'new_message') {
                if (!selectedChat || data.message.chat_id === selectedChat.id) {
                    setMessages(prev => [...prev, data.message]);
                }
                fetchChats();
            }
        };

        wsRef.current.onclose = () => {
            console.log('WebSocket disconnected');
            setTimeout(connectWebSocket, 3000);
        };

        wsRef.current.onerror = (error) => {
            console.error('WebSocket error:', error);
        };
    };

    const sendMessage = async () => {
        if (!newMessage.trim() || !selectedChat) return;

        const messageData = {
            chat_id: selectedChat.id,
            content: newMessage
        };

        if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
            wsRef.current.send(JSON.stringify(messageData));
        }

        setNewMessage('');
    };

    const handleKeyPress = (e) => {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            sendMessage();
        }
    };

    const formatTime = (timestamp) => {
        const date = new Date(timestamp);
        return date.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });
    };

    const getLastMessage = (chat) => {
        if (chat.messages && chat.messages.length > 0) {
            return chat.messages[chat.messages.length - 1].content;
        }
        return 'Нет сообщений';
    };

    return (
        <div className="app">
            <div className="sidebar">
                <div className="sidebar-header">
                    <h2>Telegram Clone</h2>
                </div>
                <div className="chat-list">
                    {chats.map(chat => (
                        <div
                            key={chat.id}
                            className={`chat-item ${selectedChat?.id === chat.id ? 'active' : ''}`}
                            onClick={() => setSelectedChat(chat)}
                        >
                            <div className="chat-name">{chat.name}</div>
                            <div className="last-message">{getLastMessage(chat)}</div>
                        </div>
                    ))}
                </div>
            </div>

            <div className="main-chat">
                {selectedChat ? (
                    <>
                        <div className="chat-header">
                            <h3>{selectedChat.name}</h3>
                        </div>
                        <div className="messages-container">
                            {messages.map(msg => (
                                <div
                                    key={msg.id}
                                    className={`message ${msg.sender_id === currentUser ? 'sent' : 'received'}`}
                                >
                                    <div className="message-bubble">
                                        {msg.sender_id !== currentUser && (
                                            <div className="user-badge">
                                                {msg.sender_id === 'user1' ? 'Alice' : 'Bob'}
                                            </div>
                                        )}
                                        <div className="message-content">{msg.content}</div>
                                        <div className="message-time">{formatTime(msg.timestamp)}</div>
                                    </div>
                                </div>
                            ))}
                            <div ref={messagesEndRef} />
                        </div>
                        <div className="message-input-container">
                            <input
                                type="text"
                                className="message-input"
                                placeholder="Напишите сообщение..."
                                value={newMessage}
                                onChange={(e) => setNewMessage(e.target.value)}
                                onKeyPress={handleKeyPress}
                            />
                            <button className="send-button" onClick={sendMessage}>
                                Отправить
                            </button>
                        </div>
                    </>
                ) : (
                    <div className="no-chat-selected">
                        Выберите чат для начала общения
                    </div>
                )}
            </div>
        </div>
    );
}

const root = ReactDOM.createRoot(document.getElementById('root'));
root.render(<App />);
