	import React, { useEffect, useState } from "react";
import { useParams, Link, useNavigate } from "react-router-dom";
import { apiFetch } from "../api";
import "./profile.css";

export default function Users() {
  const { id } = useParams();

  const [user, setUser] = useState<any>(null);
  const [profile, setProfile] = useState<any>(null);
  const [loading, setLoading] = useState(true);

  const [me, setMe] = useState<any>(null);
  const isOwnProfile = !id || Number(id) === me?.id;
  const navigate = useNavigate();

  useEffect(() => {
    loadUser();
    fetchConnections(); 
  }, [id]);

  async function loadUser() {
    try {
      if (!id) {
        const [u, p] = await Promise.all([
          apiFetch("/me"),
          apiFetch("/me/profile")
        ]);

        setUser(u);
        setMe(u);
        setProfile(p);
      } else {
        const [u, p] = await Promise.all([
          apiFetch(`/users/${id}`),
          apiFetch(`/users/${id}/profile`)
        ]);

        setUser(u);
        setProfile(p);
      }
    } catch {
      setUser(null);
      setProfile(null);
    }

    setLoading(false);
  }

    // fetch connection list which help check user connected
  const [connections, setConnections] = useState<any[]>([]);
  const fetchConnections = async () => {
    try {
      const data = await apiFetch("/connections");

      setConnections(Array.isArray(data?.connections) ? data.connections : []);
    } catch (err: any) {
      console.error(err);
      setConnections([]);
    }
  };
  async function handleDisconnect() {
    if (!user) return;

    if (!window.confirm("Disconnect this user?")) return;

    try {
      await apiFetch(`/connections/${user.id}`, {
        method: "DELETE",
      });
      await fetchConnections(); //  refresh connections
      navigate("/recommendations");
      // update UI
      alert("Disconnected");
    } catch (err: any) {
      alert("You are not connected to this user");
    }
  }


  if (loading) return <div>Loading...</div>;
  if (!user)
    return (
      <div className="profile-card-container">
        <p style={{ textAlign: "center", color: "blue" }}>
          User not found!
        </p>
      </div>
    );

  const base = id ? `/users/${user.id}` : "/me";
  const isConnected =
    user &&
    connections?.some(
      (c: any) =>
        (c.userId === me?.id && c.connectedUserId === user.id) ||
        (c.connectedUserId === me?.id && c.userId === user.id)
    );

  return (
    <div className="profile-card-container profile-page">
  {profile?.length === 0 ? (
    <div className="profile-card-empty">
      <p>Not complete profile yet!!!</p>
      {isOwnProfile && (
        <button
          className="profile-card-button"
          onClick={() => navigate("/profile/edit")}
        >
           Edit Profile
        </button>
      )}
    </div>
  ) : (
    <>
      <div className="profile-card-header">
        <h2>{user.name}</h2>
        {!isOwnProfile && isConnected && (
          <button className="disconnect-btn" onClick={handleDisconnect}>
            Disconnect
          </button>
        )}
      </div>

      <div style={{ display: "flex", gap: "10px", flexWrap: "wrap" }}>
        <Link to={`${base}/profile`} className="profile-card-button">
          Profile
        </Link>
        <Link to={`${base}/bio`} className="profile-card-button">
          Bio
        </Link>
      </div>
    </>
  )}
</div>
  );
}