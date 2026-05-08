import React, { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { apiFetch } from "../api";
import "./chat-interface.css";

interface Chat {
  id: number;
  otherUser: {
    id: number;
    name: string;
  };
  lastMessage: {
    content: string;
    timestamp: string;
  };
  unreadCount: number;
}

export default function Chats() {
  const [chats, setChats] = useState<Chat[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadChats();
  }, []);

  async function loadChats() {
    try {
      const data = await apiFetch("/chats");
      // Sort chats by most recent first
      const sortedChats = data.sort((a: Chat, b: Chat) => 
        new Date(b.lastMessage.timestamp).getTime() - new Date(a.lastMessage.timestamp).getTime()
      );
      setChats(sortedChats);
    } catch (error) {
      console.error("Failed to load chats:", error);
    } finally {
      setLoading(false);
    }
  }

  if (loading) return <div>Loading chats...</div>;

 
return (
  <div className="chats-container">
    <h1>Your Chats</h1>
    {chats.length === 0 ? (
      <p>No chats yet.</p>
    ) : (
      <ul className="chats-list">
        {chats.map((chat) => (
          <li key={chat.id} className="chat-item">
            <Link to={`/chat/${chat.id}`} className="chat-link">
              <div className="chat-info">
                <strong>{chat.otherUser.name}</strong>
                <p>{chat.lastMessage.content}</p>
                <small>{new Date(chat.lastMessage.timestamp).toLocaleString()}</small>
              </div>
              {chat.unreadCount > 0 && (
                <div className="unread-badge">{chat.unreadCount}</div>
              )}
            </Link>
          </li>
        ))}
      </ul>
    )}
  </div>
);
}