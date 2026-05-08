import { useState, useEffect } from "react";
import { apiFetch } from "../api";
import { useNavigate, Link } from "react-router-dom";

import "../pages/pages.css";

export default function Register() {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
   const [confirmPassword, setConfirmPassword] = useState("");
    const [loading, setLoading] = useState(false);


  const register = async () => {
    if (!email.trim() || !password.trim()) {
        alert("Email and password are required");
        return;
    }

      if (password !== confirmPassword) {
      alert("Passwords do not match");
      return;
    }

    if (password.length < 6) {
      alert("Password must be at least 6 characters");
      return;
    }

    setLoading(true);

    try {
        await apiFetch("/register", {
        method: "POST",
        body: JSON.stringify({
            email: email.trim(),
            password
        }),
        });

        alert("Registered! Please login.");
        navigate("/login");
    } catch (err: any) {
        alert(err.message);
    } finally {
       setLoading(false);
    }
   
    };
  useEffect(() => {
    const token = localStorage.getItem("token");

    if (token) {
      navigate("/connections");
    }
  }, [navigate]);

   return (
    <div className="auth-container">
      <div className="auth-card">
        <div className="auth-header">
          <h1>Join Match-Me</h1>
          <p>Create your account and start connecting</p>
        </div>

        <form
          className="auth-form"
          onSubmit={(e) => {
            e.preventDefault();
            register();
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

          <div className="form-group">
            <label>Confirm Password</label>
            <input
              type="password"
              className="form-control"
              placeholder="••••••••"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
            />
          </div>

          <button
            type="submit"
            className="auth-button"
            disabled={loading}
          >
            {loading ? "Creating account..." : "Create Account"}
          </button>
        </form>

        <div className="auth-divider">or</div>

        <div className="auth-link">
          Already have an account?{" "}
          <Link to="/login">Sign in</Link>
        </div>
      </div>
    </div>
  );
}