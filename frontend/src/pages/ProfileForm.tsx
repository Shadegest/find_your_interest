import React, { useState, useEffect } from "react";
import { apiFetch } from "../api";
import { useParams } from "react-router-dom";
import ProfileImageUploader from "../components/ProfileImageUploader";
import "./profile.css";

type City = {
  id: number;
  city: string;
};

type User = {
  id: number;
  name: string;
  profilePicture?: string;
};

type Profile = {
  id: number;
  aboutMe: string;
  lookingFor: string;
};

type Bio = {
  id: number;
  age: number;
  gender: string;
  location: string;
  interests: string[];
  favoriteFood: string[];
  favoriteMusic: string[];
  favoriteSport: string[];
};

export default function ProfileForm() {
  const [cities, setCities] = useState<City[]>([]);
  const { id } = useParams();

  const [name, setName] = useState("");
  const [aboutMe, setAboutMe] = useState("");
  const [lookingFor, setLookingFor] = useState("");

  const [age, setAge] = useState("");
  const [gender, setGender] = useState("");
  const [location, setLocation] = useState("");
  const [interests, setInterests] = useState("");

  const [favoriteFood, setFavoriteFood] = useState("");
  const [favoriteMusic, setFavoriteMusic] = useState("");
  const [favoriteSport, setFavoriteSport] = useState("");

  const [user, setUser] = useState<any>(null);
  const [profile, setProfile] = useState<any>(null);
  const [loading, setLoading] = useState(true);

  const [me, setMe] = useState<any>(null);
  const isOwnProfile = !id || Number(id) === me?.id;

  //  FIXED CITY FETCH
  useEffect(() => {
    const fetchCities = async () => {
      try {
        const data: City[] = await apiFetch("/locations");

        const uniqueCities = Array.from(
          new Map(
            data.map((c) => [
              c.city.trim().toLowerCase(), // normalize
              { ...c, city: c.city.trim() } // clean
            ])
          ).values()
        );

        setCities(uniqueCities);
      } catch (err) {
        console.error("Failed to load cities");
      }
    };

    fetchCities();
  }, []);

  useEffect(() => {
    loadProfile();
  }, [id]);

  async function loadProfile() {
    try {
      const meData = await apiFetch("/me");
      setMe(meData);

      let profile;
      let bio;
      let us;

      if (id) {
        const [u, p, b] = await Promise.all([
          apiFetch(`/users/${id}`),
          apiFetch(`/users/${id}/profile`),
          apiFetch(`/users/${id}/bio`)
        ]);

        setUser(u);
        us = u;
        profile = p;
        bio = b;
      } else {
        const [u, p, b] = await Promise.all([
          apiFetch("/me"),
          apiFetch("/me/profile"),
          apiFetch("/me/bio")
        ]);

        setUser(u);
        us = u;
        profile = p;
        bio = b;
      }

      setName(us.name || "");
      setAboutMe(profile?.aboutMe || "");
      setLookingFor(profile?.lookingFor || "");

      setAge(bio?.age ? String(bio.age) : "");
      setGender(bio?.gender || "");
      setLocation(bio?.location || "");
      setInterests(Array.isArray(bio?.interests) ? (bio.interests || []).join(", ") : "");

      setFavoriteFood(Array.isArray(bio?.favoriteFood) ? (bio.favoriteFood || []).join(", ") : "");
      setFavoriteMusic(Array.isArray(bio?.favoriteMusic) ? (bio.favoriteMusic || []).join(", ") : "");
      setFavoriteSport(Array.isArray(bio?.favoriteSport) ? (bio.favoriteSport || []).join(", ") : "");
      
      console.log("Loaded profile data:", { interests: bio?.interests, favoriteFood: bio?.favoriteFood, favoriteMusic: bio?.favoriteMusic, favoriteSport: bio?.favoriteSport });
    } catch {
      console.error("Failed loading profile");
    } finally {
      setLoading(false);
    }
  }

  async function saveProfile(e: React.FormEvent) {
    e.preventDefault();

    try {
      await apiFetch("/me/profile/edit", {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          name,
          aboutMe,
          lookingFor,
          age: age === "" ? null : Number(age),
          gender,
          location,
          interests: interests.split(",").map(s => s.trim()).filter(Boolean),
          favoriteFood: favoriteFood.split(",").map(s => s.trim()).filter(Boolean),
          favoriteMusic: favoriteMusic.split(",").map(s => s.trim()).filter(Boolean),
          favoriteSport: favoriteSport.split(",").map(s => s.trim()).filter(Boolean),
        }),
      });

      await loadProfile();
      alert("Profile updated!");
    } catch (err) {
      console.error("UPDATE ERROR:", err);
      alert("Failed to update profile");
    }
  }

  if (loading) return <div>Loading...</div>;
  if (!user && !isOwnProfile) return <div>User not found</div>;

  return (
    <form className="profile-container" onSubmit={saveProfile}>
      <div>
        <h1>{user?.name} Profile</h1>

        {user && (
          <div>
            <ProfileImageUploader
              currentImage={
                user?.profilePicture
                  ? `http://localhost:8080${user.profilePicture}`
                  : undefined
              }
              onUploaded={(url) =>
                setUser((prev: any) => ({ ...prev, profilePicture: url }))
              }
            />
          </div>
        )}

        <h3>User name</h3>
        <input
          className="formInput"
          value={name}
          disabled={!isOwnProfile}
          onChange={(e) => setName(e.target.value)}
          required
        />

        <h3>About Me</h3>
        <textarea
          value={aboutMe}
          disabled={!isOwnProfile}
          onChange={(e) => setAboutMe(e.target.value)}
          required
        />

        <h3>Looking For</h3>
        <input
          value={lookingFor}
          disabled={!isOwnProfile}
          onChange={(e) => setLookingFor(e.target.value)}
          required
        />

        <h3>Bio Information</h3>
        <div className="bio-info">
          <input
            type="number"
            value={age}
            min={18}
            max={120}
            disabled={!isOwnProfile}
            onChange={(e) => setAge(e.target.value)}
            placeholder="Age"
            required
          />

          <select
            value={gender}
            disabled={!isOwnProfile}
            onChange={(e) => setGender(e.target.value)}
            required
          >
            <option value="">Select gender</option>
            <option value="Male">Male</option>
            <option value="Female">Female</option>
            <option value="Not specified">Not specified</option>
          </select>

          {/*  FIXED SELECT */}
          <select
            value={location}
            disabled={!isOwnProfile}
            required
            onChange={(e) => setLocation(e.target.value)}
          >
            <option value="">Select city</option>
            {cities.map((c) => (
              <option key={c.id} value={c.city}>
                {c.city}
              </option>
            ))}
          </select>

          <input
            value={interests}
            disabled={!isOwnProfile}
            onChange={(e) => setInterests(e.target.value)}
            placeholder="Interests"
            required
          />

          <input
            value={favoriteFood}
            disabled={!isOwnProfile}
            onChange={(e) => setFavoriteFood(e.target.value)}
            placeholder="Favorite Food"
            required
          />

          <input
            value={favoriteMusic}
            disabled={!isOwnProfile}
            onChange={(e) => setFavoriteMusic(e.target.value)}
            placeholder="Favorite Music"
            required
          />

          <input
            value={favoriteSport}
            disabled={!isOwnProfile}
            onChange={(e) => setFavoriteSport(e.target.value)}
            placeholder="Favorite Sport"
            required
          />
        </div>

        {isOwnProfile && <button type="submit">Save Profile</button>}
      </div>
    </form>
  );
}