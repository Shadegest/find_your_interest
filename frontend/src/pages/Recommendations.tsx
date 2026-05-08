import { useEffect, useState } from "react";
import { apiFetch } from "../api";
import { Link, useNavigate } from "react-router-dom";
import "./Recommendations.css";

type Recommendation = number;

interface City {
    id: number;
    city: string;
}



export default function Recommendations() {
    const [cities, setCities] = useState<{ id: number; city: string }[]>([]);
    const [recs, setRecs] = useState<Recommendation[]>([]);
    const [useGeo, setUseGeo] = useState(false);
    const [latitude, setLatitude] = useState<number | null>(null);
    const [longitude, setLongitude] = useState<number | null>(null);
    const [radius, setRadius] = useState<number | "">(10);
    const [geoError, setGeoError] = useState("");
    const navigate = useNavigate();

    const token = localStorage.getItem("token");
    // redirect if not logged in
    useEffect(() => {
        if (!token) navigate("/login");
    }, [token, navigate]);


useEffect(() => {
    const fetchCities = async () => {
        try {
            const data: City[] = await apiFetch("/locations");
            const uniqueCities = Array.from(new Set(data.map((c: City) => c.city)))
                .map(cityName => data.find((c: City) => c.city === cityName)!);
            setCities(uniqueCities);
        } catch (err) {
            console.error("Failed to load cities");
        }
    };
    fetchCities();
}, []);

    const [filters, setFilters] = useState({
        fields: {
            age: true,
            lookingFor: true,
            interests: true,
            music: true,
            food: true,
            sport: true,
        },
        matchBy: "location",
        city: "",
        distance: "" as number | "",
        });
    const fetchRecs = async () => {
        try {
            const payload = {
                ...filters,
                city: filters.matchBy === "location" && !useGeo ? filters.city : "",
                distance: filters.matchBy === "distance"
                    ? (filters.distance === "" ? 0 : filters.distance)
                    : 0,
                latitude: useGeo && latitude !== null ? latitude : 0,
                longitude: useGeo && longitude !== null ? longitude : 0,
                radius: useGeo && radius !== "" ? radius : 0,
            };
            const data = await apiFetch("/recommendations", {
                method: "POST",
                body: JSON.stringify(payload),
            });

            setRecs(data);
        } catch (err: any) {
            alert(err.message);
        }
    };

    const handleUseLocation = () => {
        if (!navigator.geolocation) {
            setGeoError("Geolocation is not supported by your browser.");
            return;
        }
        setGeoError("");
        navigator.geolocation.getCurrentPosition(
            (position) => {
                setLatitude(position.coords.latitude);
                setLongitude(position.coords.longitude);
            },
            (error) => {
                setGeoError(error.message || "Unable to get location.");
            },
            { enableHighAccuracy: true, timeout: 10000 }
        );
    };

const connect = async (id: number) => {
  try {
    await apiFetch("/connections", {
      method: "POST",
      body: JSON.stringify({ userId: id }),
    });
    alert("Connection request sent!");
    fetchRecs();
  } catch (err: any) {
    alert(err.message);
  }
};

    const dismiss = async (id: number) => {
        if (!window.confirm("Dismiss this recommendation?")) return;

        try {
            await apiFetch(`/recommendations/${id}`, {
            method: "DELETE",
            });

            // update UI instantly (better UX)
            setRecs((prev) => prev.filter((r) => r !== id));

        } catch (err: any) {
            alert(err.message || "Failed to dismiss");
        }
        };

    const handleCheckboxChange = (field: keyof typeof filters.fields) => {
        setFilters(prev => ({
            ...prev,
            fields: {
            ...prev.fields,
            [field]: !prev.fields[field],
            },
        }));
    };
    

    return (
        <>
      <div className="recommendations-container">
        <div>
      <form
    onSubmit={(e) => {
        e.preventDefault();
        fetchRecs();
    }}
>
            <p>Target biographical data points</p>

            <label><input 
                type="checkbox" 
                checked={filters.fields.age}
                onChange={() => handleCheckboxChange("age")}
            /> Age</label>
            <label><input 
                type="checkbox" 
                checked={filters.fields.lookingFor}
                onChange={() => handleCheckboxChange("lookingFor")}
            /> Looking For</label>
            <label><input 
                type="checkbox" 
                checked={filters.fields.interests}
                onChange={() => handleCheckboxChange("interests")}
            /> Interests</label>
            <label><input 
                type="checkbox" 
                checked={filters.fields.music}
                onChange={() => handleCheckboxChange("music")}
            /> Favorite Music</label>
            <label><input 
                type="checkbox" 
                checked={filters.fields.food}
                onChange={() => handleCheckboxChange("food")}
            /> Favorite Food</label>
            <label><input 
                type="checkbox" 
                checked={filters.fields.sport}
                onChange={() => handleCheckboxChange("sport")}
            /> Favorite Sport</label>

            <p>Select Location or Distance</p>
            <label>
            <input
                type="radio"
                name="matchBy"
                value="location"
                checked={filters.matchBy === "location"}
                disabled={useGeo}
                onChange={(e) =>
                setFilters((prev) => ({
                    ...prev,
                    matchBy: e.target.value,
                }))
                }
            />
            Location
            </label>

            <label>
            <input
                type="radio"
                name="matchBy"
                value="distance"
                checked={filters.matchBy === "distance"}
                disabled={useGeo}
                onChange={(e) =>
                setFilters((prev) => ({
                    ...prev,
                    matchBy: e.target.value,
                }))
                }
            />
            Distance
            </label>

            <label>
                <input
                    type="checkbox"
                    checked={useGeo}
                    onChange={() => setUseGeo((prev) => !prev)}
                />
                Use my current location
            </label>

            {useGeo && (
                <div>
                    <button type="button" onClick={handleUseLocation}>
                        Get current location
                    </button>
                    <div>
                        {latitude !== null && longitude !== null
                            ? `Lat: ${latitude.toFixed(5)}, Lon: ${longitude.toFixed(5)}`
                            : "Location not set yet"}
                    </div>
                    <input
                        type="number"
                        placeholder="Radius (km)"
                        min={1}
                        value={radius}
                        onChange={(e) => {
                            const val = e.target.value;
                            if (val === "") {
                                setRadius("");
                                return;
                            }
                            const num = Number(val);
                            if (num > 0) {
                                setRadius(num);
                            }
                        }}
                    />
                    {geoError && <div className="error">{geoError}</div>}
                </div>
            )}

            {filters.matchBy === "location" && !useGeo && (
            <select
                value={filters.city}
                onChange={(e) =>
                setFilters((prev) => ({
                    ...prev,
                    city: e.target.value,
                }))
                }
            >
                <option value="">Select city</option>

                {cities.map((c) => (
                    <option key={c.id} value={c.city}>
                        {c.city}
                    </option>
                ))}
            </select>
            )}

            {filters.matchBy === "distance" && !useGeo && (
                <input
                    type="number"
                    placeholder="Enter distance (km)"
                    min={1}
                    value={filters.distance}
                    onChange={(e) => {
                        const val = e.target.value;

                        if (val === "") {
                        setFilters(prev => ({ ...prev, distance: "" }));
                        return;
                        }

                        const num = Number(val);
                        if (num > 0 ) {
                        setFilters(prev => ({ ...prev, distance: num }));
                        }
                    }}
                />
            )}

            <button type="submit">Match Recommendation</button>
        </form>
        </div>

        <div>
        <h1>Recommendations</h1>
        <ul>
            {!recs || recs.length === 0 ? (
            <li>No recommendation yet</li>
            ) : (
            recs.map((r) => (
              <li className="recommendation-card" key={r}>
                <Link to={`/users/${r}`}>User ID: {r}</Link>
                <div>
                <button onClick={() => connect(r)}>Connect</button>
                    <button onClick={() => dismiss(r)}>Dismiss</button>
                </div>
              </li>
            ))
            )}
        </ul>
        </div>
    </div>
    </>
    );
}
