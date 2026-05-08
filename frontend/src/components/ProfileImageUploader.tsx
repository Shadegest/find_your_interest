import React, { useRef, useState } from "react";
import "./components.css";

type Props = {
  currentImage?: string;
  onUploaded?: (url: string) => void;
};

export default function AvatarUploader({ currentImage, onUploaded }: Props) {
  const inputRef = useRef<HTMLInputElement>(null);

  const [preview, setPreview] = useState<string | null>(currentImage || null);
  const [file, setFile] = useState<File | null>(null);
  const [progress, setProgress] = useState(0);
  const [uploading, setUploading] = useState(false);

  const selectFile = (f: File) => {
    setFile(f);
    setPreview(URL.createObjectURL(f));
    upload(f); // auto upload
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0];
    if (f) selectFile(f);
  };

  const handleDrop = (e: React.DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    const f = e.dataTransfer.files?.[0];
    if (f) selectFile(f);
  };

  const cancel = () => {
    setFile(null);
    setPreview(currentImage || null);
    setProgress(0);

    if (inputRef.current) inputRef.current.value = "";
  };

  const upload = (f: File) => {
    const formData = new FormData();
    formData.append("profile_pic", f);

    const xhr = new XMLHttpRequest();
    xhr.open("POST", "http://localhost:8080/me/upload-profile-picture");

    xhr.withCredentials = true;
    xhr.setRequestHeader(
      "Authorization",
      "Bearer " + localStorage.getItem("token")
    );

    setUploading(true);

    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) {
        setProgress(Math.round((e.loaded / e.total) * 100));
      }
    };

    xhr.onload = () => {
      setUploading(false);
      setProgress(0);

      if (xhr.status !== 200) return;

      const res = JSON.parse(xhr.responseText);

      if (res.url && onUploaded) {
        onUploaded(res.url);
      }

      setFile(null);
    };

    xhr.onerror = () => {
      setUploading(false);
      setProgress(0);
    };

    xhr.send(formData);
  };

  return (
<div className="image-uploader">
  <div
    className="image-upload-box"
    onClick={() => inputRef.current?.click()}
    onDrop={handleDrop}
    onDragOver={(e) => e.preventDefault()}
  >
    {preview ? (
      <img src={preview} alt="avatar" />
    ) : (
      <div className="image-placeholder">Add photo</div>
    )}

    {!uploading && (
      <div className="image-change">Change</div>
    )}
  </div>

  <input
    ref={inputRef}
    type="file"
    accept="image/*"
    onChange={handleChange}
  />

  {file && !uploading && (
    <button onClick={cancel}>Cancel</button>
  )}

  {uploading && (
    <div className="upload-progress">
      Uploading {progress}%
    </div>
  )}
</div>
  );
}
