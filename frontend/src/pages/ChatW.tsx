import { useEffect, useRef, useState } from "react";
import { useParams, useNavigate, Link } from "react-router-dom";
import "./chats.css"; 
import { apiFetch } from "../api";

interface Message {
  id: number;
  chat_id?: number;
  sender_id: number;
  content: string;
  create_at: string;
  status?: "sent" | "delivered" | "seen";
}

interface ChatsList {
  chat_id: number;
  user1_id: number;
  username: string;
  user2_id: number;
  count_unread: number;
  create_at: string;
}

interface User {
  userId: number;
  username: string;
  online?: boolean;
}


export default function ChatW() {
  const { recipientId } = useParams();
  const navigate = useNavigate();

  const numericRecipientId = Number(recipientId);

  const userId = Number(localStorage.getItem("userId") || 0);
  const token = localStorage.getItem("token");

  const [messages, setMessages] = useState<Message[]>([]);
  const [chatslist, setChatsList] = useState<ChatsList[]>([]);
  const [input, setInput] = useState("");
  const [typingUser, setTypingUser] = useState("");
  const [onlineUsers, setOnlineUsers] = useState<number[]>([]);
  const [page, setPage] = useState(0);
  const limit = 20;

  const ws = useRef<WebSocket | null>(null);
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);
  const messagesEndRef = useRef<HTMLDivElement | null>(null);
  const queue = useRef<any[]>([]);
  
  const [connections, setConnections] = useState<any[]>([]);
  
  // redirect if not logged in
  useEffect(() => {
    if (!token) navigate("/login");
  }, [token, navigate]);

  // WebSocket connection with reconnect + offline queue
  useEffect(() => {
    if (!token) return;

    // let isMounted = true;
    const connect = () => {

        const socket = new WebSocket(`ws://localhost:8080/ws?token=${token}`);
        ws.current = socket;

        socket.onopen = () => {
            socket.send(JSON.stringify({ type: "chat_list" }));

            queue.current.forEach((msg) =>
            socket.send(JSON.stringify(msg))
            );
            queue.current = [];
        };

        socket.onmessage = (event) => {
            const data = JSON.parse(event.data);

            switch (data.type) {
            case "chat_list":
                setChatsList(data.chats || []);
                break;
            case "history":
                const incoming = data.messages || [];

                if (incoming.length === 0) {
                    return;
                }

                setMessages((prev) => {
                    const existingIds = new Set(prev.map((m) => m.id));

                    const newMessages = incoming.filter(
                    (m: Message) => !existingIds.has(m.id)
                    );

                    return [...newMessages.reverse(), ...prev];
                });
                break;

            case "message":
            setMessages((prev) => {
                if (prev.some((m) => m.id === data.id)) return prev;
                return [...prev, data];
            });
            break;
            case "delivered":
                setMessages((prev) =>
                prev.map((m) =>
                    m.id === data.message_id ? { ...m, status: "delivered" } : m
                )
                );
                break;
            case "seen":
                setMessages((prev) =>
                prev.map((m) =>
                    m.chat_id === data.chat_id ? { ...m, status: "seen" } : m
                )
                );
                break;
            case "typing":
                setTypingUser("💬 Typing...");
                setTimeout(() => setTypingUser(""), 1500);
                break;
            case "presence":
                setOnlineUsers(data.users);
                break;
            case "connections_update":
                setConnections(data.connections || []);
                break;
            case "unread_update":
                setChatsList((prev) =>
                    prev.map((chat) =>
                    chat.chat_id === data.chat_id
                        ? { ...chat, count_unread: data.count_unread }
                        : chat
                    )
                );
                break;    
                }
            };
        socket.onclose = () => setTimeout(connect, 3000);
    };

    connect();

  }, [token]);

  useEffect(() => {
    fetchConnections(); // always load connections
  }, []);

  // Load history when chat changes (pagination)
  useEffect(() => {
    if (!numericRecipientId) return;
    setMessages([]);
    setPage(0);
    loadHistory(0);
  }, [numericRecipientId]);
  const fetchConnections = async () => {
      try {
        const data = await apiFetch("/connections");
        setConnections(Array.isArray(data?.connections) ? data.connections : []);
  
      } catch (err: any) {
        console.error(err);
        setConnections([]);
      }
    };
  const isConnected = connections.some(
    (conn) => conn.userId === numericRecipientId
  );  
  const loadHistory = (pageNum: number) => {
    sendSafe({
      type: "history",
      recipient_id: numericRecipientId,
      limit,
      offset: pageNum * limit,
    });
  };

  useEffect(() => {
    if (numericRecipientId && connections.length > 0 && !isConnected) {
      navigate("/chat"); // or show error page
    }
  }, [numericRecipientId, connections]);

  useEffect(() => {
    if (!numericRecipientId || numericRecipientId <= 0) return;
    sendSafe({ type: "seen", to: numericRecipientId });
  }, [messages, numericRecipientId]);

  // Safe send (offline queue)
  const sendSafe = (msg: any) => {
    if (ws.current?.readyState === WebSocket.OPEN) ws.current.send(JSON.stringify(msg));
    else queue.current.push(msg);
  };

//   // Send new message
  const sendMessage = () => {
    if (!input.trim()) return;
    sendSafe({ type: "message", to: numericRecipientId, content: normalizeWhitespace(input) });
    setInput("");
    if (textareaRef.current) textareaRef.current.style.height = "auto";
  };


  // Typing indicator
  const handleTyping = () => {
    sendSafe({ type: "typing", to: numericRecipientId });
  };

  // Scroll to bottom
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  const formatTime = (date: string) =>
    new Date(date).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false });

  const recipientOnline = onlineUsers.includes(numericRecipientId);
  // For phone use interface 
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const toggleSidebar = () => {
    setSidebarOpen(prev => !prev);
  };

  const closeSidebar = () => {
    setSidebarOpen(false);
  };
  if (numericRecipientId && !isConnected) {
    return <div>This user is not in your connections</div>;
  }
  function normalizeWhitespace(s: string): string {
    if (!s) return "";

    // Normalize line endings
    s = s.replace(/\r\n/g, "\n"); // The g flag means “global” => Replace ALL matches in the string, not just the first one.
    s = s.replace(/[\v\f\r]/g, "\n");

    const lines = s.split("\n");

    let result: string[] = [];
    let blankCount = 0;

    for (let line of lines) {
      //  collapse multiple spaces into one
      line = line.replace(/[ \t]+/g, " ").trim();

      if (line === "") {
        blankCount++;
      } else {
        blankCount = 0;
      }

      if (blankCount > 1) continue;

      result.push(line);
    }

    return result.join("\n");
  }
      // Date label function
  const getDateLabel = (date: string | number | Date) => {
    const d = new Date(date);
    const today = new Date();
    const yesterday = new Date();

    yesterday.setDate(today.getDate() - 1);

    const isSameDay = (a: Date, b: Date) =>
      a.getFullYear() === b.getFullYear() &&
      a.getMonth() === b.getMonth() &&
      a.getDate() === b.getDate();

    if (isSameDay(d, today)) return "Today";
    if (isSameDay(d, yesterday)) return "Yesterday";

    return d.toLocaleDateString([], {
      day: "2-digit",
      month: "2-digit",
      year: "2-digit",
    });
  };
  return (
    <div className="container">
      {sidebarOpen && (
        <div className="overlay" onClick={closeSidebar}></div>
      )}
      <div className={`chatlist ${sidebarOpen ? "active" : ""}`}>
        <h2>Chats List</h2>
        <ul>

          {chatslist
            .filter((chat) => {
              const otherUser =
                chat.user1_id === userId ? chat.user2_id : chat.user1_id;

              return connections.some(
                (conn) => conn.userId === otherUser
              );
            })
            .map((chat) => {
              const otherUser =
                chat.user1_id === userId ? chat.user2_id : chat.user1_id;

              const isOnline = onlineUsers.includes(otherUser);

              return (
                <li key={chat.chat_id}>
                  <Link to={`/chat/${otherUser}`}>
                    {chat.username} {isOnline ? "🟢" : "⚫"}
                    {chat.count_unread > 0 && (
                      <span className="badge">{chat.count_unread}</span>
                    )}
                  </Link>
                </li>
              );
            })}
        </ul>
      </div>

      <div className="chat-wrapper">
        <button className="select-user-btn" onClick={toggleSidebar}>
          ☰ Select User
        </button>
        <div className="chat-header">
            {numericRecipientId ?
            `Chat with ${numericRecipientId} ${recipientOnline ? "🟢 Online" : "⚫ Offline"}`
            : "Select a user to start chatting"}        
        </div>

        <div
          className="chat-messages"
          onScroll={(e) => {
            if ((e.currentTarget.scrollTop as number) === 0) {
              const nextPage = page + 1;
              loadHistory(nextPage);
              setPage(nextPage);
            }
          }}
        >
          {numericRecipientId && messages.map((msg, index) => {
            const isMine = msg.sender_id === userId;
            const prev = messages[index - 1];
            const showDate =
              !prev ||
              getDateLabel(prev.create_at) !== getDateLabel(msg.create_at);
            return (
              <div key={msg.id} className="message-group">
                    {showDate && (
                      <div className="date-separator">
                        {getDateLabel(msg.create_at)}
                      </div>
                    )}

              <div key={msg.id} className={`message-row ${isMine ? "mine" : ""}`}>
                <div className="message-bubble">
                  {msg.content}
                  <div className="meta">
                    {formatTime(msg.create_at)}

                  </div>
                </div>
              </div>
              </div>
            );
          })}

          {typingUser && <div className="typing">{typingUser}</div>}
          <div ref={messagesEndRef} />
        </div>

        <div className="chat-input">
          <textarea
            ref={textareaRef}
            value={input}
            onChange={(e) => {
              setInput(e.target.value);
              handleTyping();
            }}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                sendMessage();
              }
            }}
            placeholder="Type a message..."
          />
          <button onClick={sendMessage} disabled={!input.trim()}>
            Send
          </button> 
        </div>
      </div>
    </div>
  );
}