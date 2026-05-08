import { useState, useRef, useEffect } from "react";
import { photoApi, Photo } from "../api";

const MAX_PHOTOS = 6;

// ─── Page wrapper (handles data fetching) ───────────────────────────────────
export function PhotoGalleryPage() {
  const [photos, setPhotos] = useState<Photo[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    photoApi.getAll()
      .then(setPhotos)
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p>Loading photos…</p>;
  return <PhotoGallery photos={photos} />;
}

// ─── Gallery UI ──────────────────────────────────────────────────────────────
export function PhotoGallery({ photos: initial }: { photos: Photo[] }) {
  const [photos, setPhotos] = useState<Photo[]>(initial);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState("");
  const inputRef = useRef<HTMLInputElement>(null);

  const handleFiles = async (files: FileList | null) => {
    if (!files?.length) return;
    if (photos.length >= MAX_PHOTOS) {
      setError("Maximum 6 photos reached");
      return;
    }
    setUploading(true);
    setError("");
    try {
      const newPhoto = await photoApi.upload(files[0]);
      setPhotos((p) => [...p, newPhoto]);
    } catch (e: any) {
      setError(e.message);
    } finally {
      setUploading(false);
    }
  };

  const handleDelete = async (id: number) => {
    await photoApi.delete(id);
    setPhotos((p) => p.filter((x) => x.id !== id));
  };

  const handleSetPrimary = async (id: number) => {
    await photoApi.setPrimary(id);
    setPhotos((p) =>
      p.map((x) => ({ ...x, is_primary: x.id === id }))
    );
  };

  const slots = MAX_PHOTOS - photos.length;

  return (
    <div>
      {/* Drop zone */}
      <div
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => { e.preventDefault(); handleFiles(e.dataTransfer.files); }}
        onClick={() => inputRef.current?.click()}
        className="upload-zone"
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

      {error && <p className="error">{error}</p>}

      {/* Grid */}
      <div className="grid">
        {photos.map((photo) => (
          <div key={photo.id} className="photo-card">
            <img src={photo.url} alt="profile" />
            {photo.is_primary && <span className="badge">main</span>}
            <div className="overlay">
              {!photo.is_primary && (
                <button onClick={() => handleSetPrimary(photo.id)}>
                  Set as main
                </button>
              )}
              <button onClick={() => handleDelete(photo.id)}>Remove</button>
            </div>
          </div>
        ))}
        {Array.from({ length: slots }).map((_, i) => (
          <div key={i} className="add-slot" onClick={() => inputRef.current?.click()}>
            + add photo
          </div>
        ))}
      </div>
    </div>
  );
}