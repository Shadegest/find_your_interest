import { useEffect, useState } from "react";
import { apiFetch } from "../api";
import "./profile.css";

export default function Profile() {
    const [profile, setProfile] = useState<any>(null);
    const [loading, setLoading] = useState(true);

    const [firstName, setFirstName] = useState("");
    const [lastName, setLastName] = useState("");
    const [city, setCity] = useState("");

    useEffect(() => {
        apiFetch("/me")
            .then((data) => {
                setProfile(data);
                setFirstName(data.firstName || "");
                setLastName(data.lastName || "");
                setCity(data.city || "");
            })
            .finally(() => setLoading(false));
    }, []);

    const saveProfile = async () => {
        try {
            await apiFetch("/me/profile", {
                method: "PUT",
                body: JSON.stringify({
                    firstName,
                    lastName,
                    city,
                }),
            });
            alert("Prfoile saved!");
        } catch (err: any) {
            alert(err.message);
        }
    };

    if (loading) return <div>Loading...</div>;

    return (
        <div className="profile-container">
            <h1>My Profile</h1>

            <input
                placeholder="First name"
                value={firstName}
                onChange={(e) => setFirstName(e.target.value)}
            />

            <input
                placeholder="Last name"
                value={lastName}
                onChange={(e) => setLastName(e.target.value)}
            />

            <input
                placeholder="City"
                value={city}
                onChange={(e) => setCity(e.target.value)}
            />

            <button onClick={saveProfile}>Save</button>
        </div>
    );
}