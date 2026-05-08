import React, { useEffect, useState, useRef } from "react";
import { Link, useParams, useNavigate } from "react-router-dom";
import { apiFetch } from "../api";
import ConfirmDialog from "../components/ConfirmDialog";
import ProfileImageUploader from "../components/ProfileImageUploader";
import "./profile.css";

export default function UserProfile() {
  const { id } = useParams();
  const navigate = useNavigate();

  const [me, setMe] = useState<any>(null);
  const [user, setUser] = useState<any>(null);
  const [profile, setProfile] = useState<any>(null);
  const [loading, setLoading] = useState(true);

  const isOwner = me && user && me.id === user.id;
  const isOwnProfile = me?.id === user?.id;

  const [confirmDelete, setConfirmDelete] = useState(false);

  // Online Offline
  const [onlineUsers, setOnlineUsers] = useState<number[]>([]);
  const token = localStorage.getItem("token");
  const ws = useRef<WebSocket | null>(null);

  async function deleteProfileImage() {
    try {
      await apiFetch("/me/profile-picture", {
        method: "DELETE"
      });

      setUser((prev: any) => ({
        ...prev,
        profilePicture: null
      }));

    } catch (err) {
      console.error("Failed to delete image", err);
    } finally {
      setConfirmDelete(false);
    }
  }

  useEffect(() => {
    loadData();
  }, [id]);

  // WebSocket connection for online status
  useEffect(() => {
    if (!token) return;

    const connect = () => {
      const socket = new WebSocket(`ws://localhost:8080/ws?token=${token}`);
      ws.current = socket;

      socket.onmessage = (event) => {
        const data = JSON.parse(event.data);
        if (data.type === "presence") {
          setOnlineUsers(data.users);
        }
      };

      socket.onclose = () => setTimeout(connect, 3000);
    };

    connect();
  }, [token]);

  async function loadData() {
    setLoading(true);

    try {
      const mePromise = apiFetch("/me");

      const userPromise = id
        ? apiFetch(`/users/${id}`)
        : apiFetch("/me");

      const profilePromise = id
        ? apiFetch(`/users/${id}/profile`)
        : apiFetch("/me/profile");

      const [meData, userData, profileData] = await Promise.all([
        mePromise,
        userPromise,
        profilePromise
      ]);

      setMe(meData);
      setUser(userData);
      setProfile(profileData);

    } catch {
      setUser(null);
    } finally {
      setLoading(false);
    }
  }

  // Loading state
  if (loading) return <div>Loading profile...</div>;

  // User not found
  if (!user)
    return (
      <div className="profile-card-container">
        <p style={{ textAlign: "center", color: "blue" }}>
          User not found!
        </p>
      </div>
    );

  const profileEmpty = !profile || (!profile.aboutMe && !profile.lookingFor);
  const base = id ? `/users/${user.id}` : "/me";  
  const isOnline = onlineUsers.includes(user.id);

  return (
    
    <div className="profile-overview-container">
  <div className="profile-overview-header">
    <h1>{user.name} Profile {isOwnProfile ? "" : isOnline ? "🟢":"⚫"}</h1>
    {isOwnProfile && <button onClick={() => navigate("/profile/edit")}>Edit Profile</button>}
  </div>

  <div className="profile-picture-section">
    {user.profilePicture ? (
      <ProfileImageUploader
        currentImage={user?.profilePicture ? `http://localhost:8080${user.profilePicture}` : undefined}
        onUploaded={(url) => setUser((prev: any) => ({ ...prev, profilePicture: url }))}
      />
    ) : (
      <div style={{ fontSize: 80 }}>👤</div>
    )}
    {isOwnProfile && user.profilePicture && (
      <button onClick={() => setConfirmDelete(true)}>Delete Picture</button>
    )}
  </div>

  {profileEmpty ? (
    <p>Profile not completed yet.</p>
  ) : (
    <>
      <h3>About Me</h3>
      <p>{profile.aboutMe}</p>

      <h3>Looking For</h3>
      <p>{profile.lookingFor}</p>
      <h3>Email</h3>
      <p>{isOwnProfile ? `User email: ${user.email}` :""}</p>
    </>
  )}
      <ConfirmDialog
        open={confirmDelete}
        title="Delete Profile Picture"
        message="Are you sure you want to remove your profile picture?"
        onConfirm={deleteProfileImage}
        onCancel={() => setConfirmDelete(false)}
      />
  <button className="bio-link-btn">
    <Link to={`${base}/bio`} className="profile-card-button">Bio</Link>
  </button>
</div>
    
  );
}
