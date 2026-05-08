import React from "react";
import "./ConfirmDialog.css"

type Props = {
  open: boolean;
  title?: string;
  message: string;
  onConfirm: () => void;
  onCancel: () => void;
};

export default function ConfirmDialog({
  open,
  title,
  message,
  onConfirm,
  onCancel
}: Props) {
  if (!open) return null;

  return (
 <div className="modal-overlay">
  <div className="modal-box">
    <h3 className="modal-title">Confirm Action</h3>
    <p className="modal-message">{message}</p>

    <div className="modal-actions">
      <button className="modal-btn cancel" onClick={onCancel}>
        Cancel
      </button>
      <button className="modal-btn delete" onClick={onConfirm}>
        Delete
      </button>
    </div>
  </div>
</div>
  );
}
