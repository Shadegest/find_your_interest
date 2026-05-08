import { useNavigate } from "react-router-dom";
import "./pages.css";

export default function Home() {
  const navigate = useNavigate();
  const token = localStorage.getItem("token");

  return (
    <div className="auth-container">
      <div className="auth-card">
        <div className="auth-header">
          <h1>Welcome to match-me app</h1>
          <p>
            Where you can find a friend, a colleague or even a date!
          </p>
        </div>

        {!token ? (
          <div className="auth-form">
            <button
              className="auth-button"
              onClick={() => navigate("/register")}
            >
              Join Now
            </button>
            <button
              className="auth-button"
              style={{ background: "#6b7280" }}
              onClick={() => navigate("/login")}
            >
              Sign In
            </button>
          </div>
        ) : (
          <p style={{ color: "#4b5563", marginTop: "1.5rem" }}>
            You are already signed in. Use the menu to continue.
          </p>
        )}
      </div>
    </div>
  );
}
