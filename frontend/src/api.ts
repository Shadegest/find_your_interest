const API_URL = process.env.REACT_APP_API_URL || "http://localhost:8080";

export interface Photo {
  id: number;
  url: string;
  is_primary: boolean;
  order_index: number;
}


export async function apiFetch(
  path: string,
  options: RequestInit = {}
): Promise<any> {
  const token = localStorage.getItem("token");
  const headers: HeadersInit = {
    "Content-Type": "application/json",
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  };

  const res = await fetch(`${API_URL}${path}`, { 
    ...options, 
    headers,
    credentials: "include", // send cookies for session-based auth
  });
  if (res.status === 401) {
    //  TOKEN EXPIRED OR INVALID
    localStorage.removeItem("token");
    localStorage.removeItem("userId");

    window.location.href = "/login"; // force redirect
    //throw new Error("Session expired");
  }
  return res.json().catch(() => null);
}



// File upload needs its own fetch — apiFetch sets Content-Type: application/json
// which conflicts with multipart/form-data
async function uploadFile(path: string, file: File): Promise<Photo> {
  const token = localStorage.getItem("token");
  const form = new FormData();
  form.append("photo", file);

  const res = await fetch(`${process.env.REACT_APP_API_URL || "http://localhost:8080"}${path}`, {
    method: "POST",
    headers: token ? { Authorization: `Bearer ${token}` } : {},
    credentials: "include",
    body: form,
  });

  if (!res.ok) throw new Error(await res.text());
  return res.json();
}

export const photoApi = {
  getAll: (): Promise<Photo[]>                          => apiFetch("/me/photos"),
  getUserPhotos: (id: number | string): Promise<Photo[]> => apiFetch(`/users/${id}/photos`), // 👈 add this
  upload: (file: File)                                  => uploadFile("/me/photos", file),
  delete: (id: number)                                  => apiFetch(`/me/photos/${id}`, { method: "DELETE" }),
  setPrimary: (id: number)                              => apiFetch(`/me/photos/${id}/primary`, { method: "PATCH" }),
  reorder: (ids: number[])                              => apiFetch("/me/photos/reorder", {
                                                             method: "PUT",
                                                             body: JSON.stringify(ids),
                                                           }),
};



// const API_URL = process.env.REACT_APP_API_URL || "http://localhost:8080";

// export async function apiFetch(
//   path: string,
//   options: RequestInit = {}
// ): Promise<any> {
//   const token = localStorage.getItem("token");
//   const headers: HeadersInit = {
//     "Content-Type": "application/json",
//     ...(token ? { Authorization: `Bearer ${token}` } : {}),
//   };

//   const res = await fetch(`${API_URL}${path}`, {
//     ...options,
//     headers,
//     credentials: "include", // send cookies for session-based auth
//   });
//   if (!res.ok) {
//     if (res.status === 401) {
//       localStorage.removeItem("token"); //if otken expired throw to login page
//       window.location.href = "/login";
//     }
//     throw new Error(await res.text());
//   }
//   return res.json().catch(() => null);
// }


// export async function logout() {
//   const token = localStorage.getItem("token");

//   await fetch("http://localhost:8080/logout", {
//     method: "POST",
//     headers: {
//       Authorization: `Bearer ${token}`,
//     },
//   });

//   localStorage.removeItem("token");
//   localStorage.removeItem("userId");
// }