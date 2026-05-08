import { useEffect, useState } from "react";
import { apiFetch } from "../api";
import { Link, useNavigate } from "react-router-dom";
import "./Connections.css"; 

export default function Connections() {
  const [connections, setConnections] = useState<any[]>([]);
  const [pendingRequests, setPendingRequests] = useState<any[]>([]);
  const [error, setError] = useState<string | null>(null);
  const navigate = useNavigate();

  const token = localStorage.getItem("token");
  // redirect if not logged in
  useEffect(() => {
    if (!token) navigate("/login");
  }, [token, navigate]);


const fetchConnections = async () => {
  try {
    const data = await apiFetch("/connections");
    setConnections(Array.isArray(data?.connections) ? data.connections : []);
    setPendingRequests(Array.isArray(data?.pending) ? data.pending : []);

  } catch (err: any) {
    console.error(err);
    setConnections([]);
    setPendingRequests([]);
  }
};

  useEffect(() => {
    fetchConnections();
  }, []);


  const acceptConnection = async (id: number) => {
    try {
      await apiFetch(`/connections/${id}`, {
        method: "PATCH",
        body: JSON.stringify({status: "connected" }), //  id, 
      });
      fetchConnections(); // Refresh connections list
    } catch (err: any) {
      setError("Failed to accept connection. Please try again.");
      console.error(err);
    }
  };

  

  const dismissConnection = async (id: number) => {
    try {
      await apiFetch(`/connections/${id}`, {
        method: "PATCH",
        body: JSON.stringify({status: "dismissed" }), //  id, 
      });
      fetchConnections(); // Refresh connections list
    } catch (err: any) {
      setError("Failed to dismiss connection. Please try again.");
      console.error(err);
    }
  };
return (
  <div className="connections-container">
    <h1>Connections</h1>

    {error && <div className="error-text">{error}</div>}

    {/* ================= Pending ================= */}
    <div className="connections-section">
      <h2>Pending Requests</h2>

      <ul className="connections-list">
        {pendingRequests?.length === 0 ? (
          <li className="empty-text">No pending requests yet</li>
        ) : (
          pendingRequests.map((request) => (
            <li className="connection-card" key={request.userId}>
              
              {/* LEFT SIDE */}
              <div className="connection-info">
                <Link
                  to={`/users/${request.userId}`}
                  className="connection-name"
                >
                  User {request.userId}
                </Link>
              </div>

              {/* RIGHT SIDE */}
              <div className="connection-actions">
                <button
                  className="connection-btn accept"
                  onClick={() => acceptConnection(request.id)}
                >
                  Accept
                </button>

                <button
                  className="connection-btn reject"
                  onClick={() => dismissConnection(request.id)}
                >
                  Reject
                </button>
              </div>
            </li>
          ))
        )}
      </ul>
    </div>

    {/* ================= ACTIVE ================= */}
    <div className="connections-section">
      <h2>Active Connections</h2>

      <ul className="connections-list">
        {connections?.length === 0 ? (
          <li className="empty-text">No connections yet</li>
        ) : (
          connections.map((user) => (
            <li className="connection-card" key={user.userId}>
              
              <div className="connection-info">
                <Link
                  to={`/users/${user.userId}`}
                  className="connection-name"
                >
                  User ID {user.userId}
                </Link>
              </div>

            </li>
          ))
        )}
      </ul>
    </div>
  </div>
);
}