import { useEffect, useState } from "react";
import { Navigate } from "react-router-dom";
import { apiFetch } from "../api";

type Props = {
  children: React.ReactNode;
};

export default function ProtectedRoute({ children }: Props) {
  const [isValid, setIsValid] = useState<boolean | null>(null);

  useEffect(() => {
    const checkToken = async () => {
      const token = localStorage.getItem("token");

      if (!token) {
        setIsValid(false);
        return;
      }

      try {
        await apiFetch("/valid"); //  backend validation
        setIsValid(true);
      } catch {
        localStorage.removeItem("token");
        localStorage.removeItem("userId");
        setIsValid(false);
      }
    };

    checkToken();
  }, []);

  //  While checking
  if (isValid === null) {
    return <div>Loading...</div>;
  }

  //  Not valid → redirect
  if (!isValid) {
    return <Navigate to="/login" replace />;
  }

  //  Valid → allow access
  return <>{children}</>;
}
