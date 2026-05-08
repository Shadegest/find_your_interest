import React, { useEffect,useState } from "react";
import { useNavigate } from "react-router-dom";
import { apiFetch } from "../api";
import { disconnectWS } from "../components/ws";
import "../components/components.css";

const Navbar: React.FC = () => {
// export default function Navbar() {
  const navigate = useNavigate();
  const userId = Number(localStorage.getItem("userId") || 0);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);


  const handleLogout = async (): Promise<void> => {
    const token = localStorage.getItem("token");

    try {
      await apiFetch("/logout", { //http://localhost:8080
        method: "POST",
        headers: {
          Authorization: token || "",
        },
      });
    } catch (error) {
      console.error("Logout error:", error);
    }

    disconnectWS(); // IMPORTANT for disconnect websocket
    // remove token from storage
    localStorage.removeItem("token");
    localStorage.removeItem("userId");

    // redirect to login page
    navigate("/login");
  };

  const token = localStorage.getItem("token");
  const [darkMode, setDarkMode] = useState<boolean>(false);
  const isLoggedIn = Boolean(token);

  // load saved theme
  useEffect(() => {
    const savedTheme = localStorage.getItem("theme");

    if (savedTheme === "dark") {
      setDarkMode(true);
      document.body.classList.add("dark-mode");
    }
  }, []);

  // toggle theme
  const toggleDarkMode = (): void => {
    const newMode = !darkMode;
    setDarkMode(newMode);

    if (newMode) {
      document.body.classList.add("dark-mode");
      localStorage.setItem("theme", "dark");
    } else {
      document.body.classList.remove("dark-mode");
      localStorage.setItem("theme", "light");
    }
};

  const toggleMobileMenu = () => {
    setMobileMenuOpen(!mobileMenuOpen);
  };

  const handleNavClick = (path: string) => {
    navigate(path);
    setMobileMenuOpen(false);
  };

  return (
    <nav className="navbar">
      <div className="navbar-brand" onClick={() => {
        handleNavClick("/");
      }}>
        💝 Match-Me
      </div>

      {/* Hamburger Menu Button */}
      {isLoggedIn && (
        <button
          className={`navbar-hamburger ${mobileMenuOpen ? 'active' : ''}`}
          onClick={toggleMobileMenu}
          aria-label="Toggle menu"
        >
          <span></span>
          <span></span>
          <span></span>
        </button>
      )}

      <ul className={`navbar-nav ${mobileMenuOpen ? 'active' : ''}`}>
        {isLoggedIn && (
          <>
            <li>
              <a
                className="navbar-link"
                onClick={() => handleNavClick("/recommendations")}
                style={{ cursor: 'pointer' }}
              >
                Discover
              </a>
            </li>
            <li>
              <a
                className="navbar-link"
                onClick={() => handleNavClick("/connections")}
                style={{ cursor: 'pointer' }}
              >
                Connections
              </a>
            </li>
            <li>
              <a
                className="navbar-link"
                onClick={() => handleNavClick("/chat")}
                style={{ cursor: 'pointer' }}
              >
                Messages
              </a>
            </li>
            <li>
              <a
                className="navbar-link"
                onClick={() => handleNavClick(`/me`)}
                style={{ cursor: 'pointer' }}
              >
                Profile
              </a>
            </li>
          </>
        )}
      </ul>

      <div className="navbar-actions">
        {!isLoggedIn && (
          <>
            <button
              className="navbar-btn secondary"
              onClick={() => navigate("/login")}
            >
              Sign In
            </button>
            <button
              className="navbar-btn primary"
              onClick={() => navigate("/register")}
            >
              Join Now
            </button>
          </>
        )}

        {isLoggedIn && (
          <button
            className="navbar-btn secondary"
            onClick={handleLogout}
          >
            Logout
          </button>
        )}
         <button onClick={toggleDarkMode} className="navbar-btn secondary">
      {darkMode ? "☀️" : "🌙"}
    </button>
      </div>
      
    </nav>
  );
};

export default Navbar;