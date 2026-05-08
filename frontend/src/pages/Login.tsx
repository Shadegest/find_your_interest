import { useState, useEffect } from "react";
import { apiFetch } from "../api";
import { useNavigate, Link } from "react-router-dom";
import { connectWS } from "../components/ws";

import "../pages/pages.css";


export default function Login() {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);


  const login = async () => {
    try {
      const data = await apiFetch("/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });
      localStorage.setItem("token", data.token);
      localStorage.setItem("userId", data.userId); // ✅ now userId is stored

      connectWS(data.token); //  HERE CONNECT websocket
      alert("Logged in!");
      navigate("/connections"); // redirect to chat page
    } catch (err: any) {
      alert(err.message);
    }
  };
  useEffect(() => {
    const token = localStorage.getItem("token");

    if (token) {
      navigate("/connections", { replace: true }); // { replace: true } prevents users from clicking Back → Login again.
    }
  }, [navigate]);
return (
    <div className="auth-container">
      <div className="auth-card">
        <div className="auth-header">
          <h1>Welcome Back</h1>
        </div>

        <form
          className="auth-form"
          onSubmit={(e) => {
            e.preventDefault();
            login();
          }}
        >
          <div className="form-group">
            <label>Email Address</label>
            <input
              type="email"
              className="form-control"
              placeholder="you@example.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </div>

          <div className="form-group">
            <label>Password</label>
            <input
              type="password"
              className="form-control"
              placeholder="••••••••"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>

          <button
            type="submit"
            className="auth-button"
            disabled={loading}
          >
            {loading ? "Signing in..." : "Sign In"}
          </button>
        </form>

        <div className="auth-divider">or</div>

        <div className="auth-link">
          Don't have an account?{" "}
          <Link to="/register">Create one</Link>
        </div>
      </div>
    </div>
  );
}