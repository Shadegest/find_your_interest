import React, { useState, useEffect, useRef } from "react";
import { apiFetch } from "../api";
import { photoApi, Photo } from "../api";
import { useParams, useNavigate } from "react-router-dom";
import "./profile.css";

const MAX_PHOTOS = 6;

export default function ProfilePages() {
  const { id } = useParams();
  const navigate = useNavigate();

  const [profile, setProfile] = useState<any>(null);
  const [user, setUser] = useState<any>(null);
  const [me, setMe] = useState<any>(null);
  const [loading, setLoading] = useState(true);

  const [photos, setPhotos] = useState<Photo[]>([]);
  const [selectedPhoto, setSelectedPhoto] = useState<Photo | null>(null);
  const [uploading, setUploading] = useState(false);
  const [photoError, setPhotoError] = useState("");
  const inputRef = useRef<HTMLInputElement>(null);

  const isOwnProfile = !id || Number(id) === me?.id;

  useEffect(() => {
    async function loadProfile() {
      try {
        const meData = await apiFetch("/me");
        setMe(meData);

        const base = id ? `/users/${id}` : "/me";

        const [u, p, b, fetchedPhotos] = await Promise.all([
          apiFetch(base),
          apiFetch(`${base}/profile`),
          apiFetch(`${base}/bio`),
           id ? photoApi.getUserPhotos(id) : photoApi.getAll(), 
        ]);

        setUser(u);
        setPhotos(fetchedPhotos);
        setProfile({
          aboutMe: p.aboutMe || "",
          lookingFor: p.lookingFor || "",
          age: b.age || 18,
          location: b.location || "",
          interests: Array.isArray(b.interests) ? b.interests.join(", ") : b.interests || "",
          favoriteFood: (b.favoriteFood || []).join(", "),
          favoriteMusic: (b.favoriteMusic || []).join(", "),
          favoriteSport: (b.favoriteSport || []).join(", "),
        });

      } catch {
        console.error("Failed loading profile");
      } finally {
        setLoading(false);
      }
    }

    loadProfile();
  }, [id]);

  const handleFiles = async (files: FileList | null) => {
    if (!files?.length) return;
    if (photos.length >= MAX_PHOTOS) {
      setPhotoError("Maximum 6 photos reached");
      return;
    }
    setUploading(true);
    setPhotoError("");
    try {
      const newPhoto = await photoApi.upload(files[0]);
      setPhotos((p) => [...p, newPhoto]);
    } catch (e: any) {
      setPhotoError(e.message);
    } finally {
      setUploading(false);
    }
  };

  const handleDelete = async (photoId: number) => {
    await photoApi.delete(photoId);
    setPhotos((p) => p.filter((x) => x.id !== photoId));
  };

  const handleSetPrimary = async (photoId: number) => {
    await photoApi.setPrimary(photoId);
    setPhotos((p) => p.map((x) => ({ ...x, is_primary: x.id === photoId })));
  };

  const goNext = () => {
    const i = photos.findIndex((p) => p.id === selectedPhoto?.id);
    setSelectedPhoto(photos[(i + 1) % photos.length]);
  };

  const goPrev = () => {
    const i = photos.findIndex((p) => p.id === selectedPhoto?.id);
    setSelectedPhoto(photos[(i - 1 + photos.length) % photos.length]);
  };

  if (loading) return <div>Loading...</div>;
  if (!user)
    return (
      <div className="profile-card-container">
        <p style={{ textAlign: "center", color: "blue" }}>
          User not found!
        </p>
      </div>
    );

  const slots = MAX_PHOTOS - photos.length;

  return (
    <div className="profile-view-container">

      <div className="profile-view-header">
        <h1>{user.name} Bio</h1>
        {isOwnProfile && (
          <button onClick={() => navigate("/profile/edit")}>Edit profile</button>
        )}
      </div>

      {/* Main profile picture */}
      <div className="profile-view-image">
        {user.profilePicture ? (
          <img src={`http://localhost:8080${user.profilePicture}`} alt="profile" />
        ) : (
          <div style={{ fontSize: 80 }}>👤</div>
        )}
      </div>

      {/* ── Photo Gallery ── */}
      <div className="gallery-section">
        <h3>Photos ({photos.length}/{MAX_PHOTOS})</h3>

        {isOwnProfile && (
          <>
            <div
              className="upload-zone"
              onDragOver={(e) => e.preventDefault()}
              onDrop={(e) => { e.preventDefault(); handleFiles(e.dataTransfer.files); }}
              onClick={() => inputRef.current?.click()}
            >
              {uploading ? "Uploading…" : "Drag photos here or click to browse"}
              <input
                ref={inputRef}
                type="file"
                hidden
                accept="image/jpeg,image/png,image/webp"
                onChange={(e) => handleFiles(e.target.files)}
              />
            </div>
            {photoError && <p className="error">{photoError}</p>}
          </>
        )}

        <div className="photo-grid">
          {photos.map((photo) => (
            <div key={photo.id} className="photo-card">
              <img
                src={`http://localhost:8080${photo.url}`}
                alt="gallery"
                onClick={() => setSelectedPhoto(photo)}
                style={{ cursor: "pointer" }}
              />
              {photo.is_primary && <span className="photo-badge">main</span>}
              {isOwnProfile && (
                <div className="photo-overlay">
                  <button
                    className="lightbox-view-btn"
                    onClick={() => setSelectedPhoto(photo)}
                  >
                    View
                  </button>
                  {!photo.is_primary && (
                    <button onClick={() => handleSetPrimary(photo.id)}>
                      Set as main
                    </button>
                  )}
                  <button onClick={() => handleDelete(photo.id)}>Remove</button>
                </div>
              )}
            </div>
          ))}

          {isOwnProfile && Array.from({ length: slots }).map((_, i) => (
            <div
              key={i}
              className="photo-slot-empty"
              onClick={() => inputRef.current?.click()}
            >
              + add
            </div>
          ))}
        </div>
      </div>

      {/* ── Lightbox ── */}
      {selectedPhoto && (
        <div className="lightbox-overlay" onClick={() => setSelectedPhoto(null)}>
          <div className="lightbox-box" onClick={(e) => e.stopPropagation()}>
            <button className="lightbox-close" onClick={() => setSelectedPhoto(null)}>✕</button>

            {photos.length > 1 && (
              <button className="lightbox-arrow left" onClick={goPrev}>‹</button>
            )}

            <img
              src={`http://localhost:8080${selectedPhoto.url}`}
              alt="full size"
              className="lightbox-img"
            />

            {photos.length > 1 && (
              <button className="lightbox-arrow right" onClick={goNext}>›</button>
            )}

            <div className="lightbox-counter">
              {photos.findIndex((p) => p.id === selectedPhoto.id) + 1} / {photos.length}
            </div>
          </div>
        </div>
      )}

      {/* Rest of profile info */}
      <h3>User name</h3>
      <p>{user.name}</p>

      <h3>About Me</h3>
      <p>{profile.aboutMe}</p>

      <h3>Looking For</h3>
      <p>{profile.lookingFor}</p>

      <h3>Bio Information</h3>
      <div className="profile-bio-info">
        <p><b>Age:</b> {profile.age}</p>
        <p><b>Location:</b> {profile.location}</p>
        <p><b>Interests:</b> {profile.interests}</p>
        <p><b>Favorite Food:</b> {profile.favoriteFood}</p>
        <p><b>Favorite Music:</b> {profile.favoriteMusic}</p>
        <p><b>Favorite Sport:</b> {profile.favoriteSport}</p>
      </div>
    </div>
  );
}