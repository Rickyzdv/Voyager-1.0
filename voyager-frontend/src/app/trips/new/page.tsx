// src/app/trips/new/page.tsx
"use client";

import { useState, useEffect, useMemo } from "react";
import { useRouter } from "next/navigation";
import { apiFetch, getToken, getApiBaseUrl } from "../../../lib/api";

type Trip = {
  id: number;
  title: string;
};

type Place = {
  id: number;
  name: string;
  country?: string;
  city?: string;
};

function toIsoDate(date: string): string | null {
  if (!date) return null;
  // HTML date → YYYY-MM-DDT00:00:00Z
  return `${date}T00:00:00Z`;
}

function calcDurationDays(start: string, end: string): number | null {
  if (!start || !end) return null;
  const s = new Date(start);
  const e = new Date(end);
  const diffMs = e.getTime() - s.getTime();
  if (isNaN(diffMs) || diffMs < 0) return null;
  return diffMs / (1000 * 60 * 60 * 24);
}

function labelForPlace(p: Place): string {
  let label = p.name;
  if (p.city) label += ` – ${p.city}`;
  if (p.country) label += `, ${p.country}`;
  return label;
}

export default function NewTripPage() {
  const router = useRouter();

  // ===== PLACES / DESTINATION (autocomplete) =====
  const [places, setPlaces] = useState<Place[]>([]);
  const [placeId, setPlaceId] = useState<string>("");          // id real
  const [placeQuery, setPlaceQuery] = useState<string>("");    // texto que escribe el usuario
  const [showPlaceSuggestions, setShowPlaceSuggestions] = useState(false);

  // ===== CAMPOS DEL FORM =====
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [startDate, setStartDate] = useState("");
  const [endDate, setEndDate] = useState("");
  const [tags, setTags] = useState("");
  const [budgetLevel, setBudgetLevel] = useState("$$");

  // Imagen: archivo subido + preview
  const [imageFile, setImageFile] = useState<File | null>(null);
  const [imagePreview, setImagePreview] = useState<string | null>(null);

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 1) Proteger ruta: si no hay token → /login
  useEffect(() => {
    const token = getToken();
    if (!token) {
      router.push("/login");
    }
  }, [router]);

  // 2) Cargar lugares desde el backend
  useEffect(() => {
    async function loadPlaces() {
      try {
        const data = await apiFetch<Place[]>("/api/places", { auth: false });
        setPlaces(data || []);

        if (data && data.length > 0) {
          const first = data[0];
          setPlaceId(String(first.id));
          setPlaceQuery(labelForPlace(first));
        }
      } catch (err) {
        console.error("Error loading places", err);
        setError("No se pudieron cargar los destinos para el trip.");
      }
    }

    loadPlaces();
  }, []);

  // Opciones preparadas para filtrar
  const placeOptions = useMemo(
    () =>
      places.map((p) => ({
        id: p.id,
        label: labelForPlace(p),
        searchText: (
          (p.name || "") +
          " " +
          (p.city || "") +
          " " +
          (p.country || "")
        ).toLowerCase(),
      })),
    [places]
  );

  const filteredPlaces = useMemo(() => {
    const q = placeQuery.trim().toLowerCase();
    if (!q) return placeOptions.slice(0, 8); // primeras 8 por defecto
    return placeOptions
      .filter((opt) => opt.searchText.includes(q))
      .slice(0, 10);
  }, [placeOptions, placeQuery]);

  // Cambiar archivo de imagen
  function handleImageChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (!file) {
      setImageFile(null);
      setImagePreview(null);
      return;
    }

    setImageFile(file);
    setImagePreview(URL.createObjectURL(file));
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError(null);

    try {
      // Si el usuario escribió algo pero no seleccionó nada,
      // intentamos tomar la primera coincidencia.
      let finalPlaceId = placeId;
      if (!finalPlaceId && filteredPlaces.length > 0) {
        finalPlaceId = String(filteredPlaces[0].id);
      }

      if (!finalPlaceId) {
        setError("Selecciona un destino para tu trip.");
        setLoading(false);
        return;
      }

      const startIso = toIsoDate(startDate);
      const endIso = toIsoDate(endDate);
      const duration =
        startIso && endIso ? calcDurationDays(startIso, endIso) : null;

      const payload: any = {
        title,
        description,
        start_date: startIso,
        end_date: endIso,
        tags,
        budget_level: budgetLevel || undefined,
        // NO mandamos cover_image_path aquí, lo actualiza el endpoint de imagen
        duration_days: duration ?? undefined,
        place_id: Number(finalPlaceId),
      };

      // 1) Crear el trip (JSON normal)
      const created = await apiFetch<Trip>("/api/trips", {
        method: "POST",
        auth: true,
        body: JSON.stringify(payload),
      });

      // 2) Si el usuario subió imagen, la mandamos a /api/trips/{id}/image
      if (imageFile) {
        const formData = new FormData();
        formData.append("image", imageFile);

        await apiFetch(`/api/trips/${created.id}/image`, {
          method: "POST",
          auth: true,
          body: formData,
        });
      }

      // Redirige al home y baja directo a la sección de trips
      router.push("/#trips");
    } catch (err) {
      console.error(err);
      if (err instanceof Error) {
        setError(err.message);
      } else {
        setError("Error creating trip");
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="section">
      <div className="container">
        <h2>Create a new trip</h2>
        <p className="section-text">Share your itinerary with the community.</p>

        <div className="contact-card" style={{ maxWidth: 800 }}>
          <form className="contact-form" onSubmit={handleSubmit}>
            {/* DESTINATION (PLACE) - AUTOCOMPLETE */}
            <div className="field">
              <label htmlFor="placeInput">Destination</label>

              <div className="combo">
                <input
                  id="placeInput"
                  className="input combo-input"
                  value={placeQuery}
                  onChange={(e) => {
                    setPlaceQuery(e.target.value);
                    setPlaceId(""); // limpiamos hasta que seleccione
                    setShowPlaceSuggestions(true);
                  }}
                  onFocus={() => setShowPlaceSuggestions(true)}
                  onBlur={() => {
                    // pequeño delay para permitir click en opción
                    setTimeout(() => setShowPlaceSuggestions(false), 150);
                  }}
                  placeholder="Tokyo – Shinjuku, Japan"
                  autoComplete="off"
                />

                {showPlaceSuggestions && filteredPlaces.length > 0 && (
                  <ul className="combo-list">
                    {filteredPlaces.map((opt) => (
                      <li
                        key={opt.id}
                        className="combo-option"
                        onMouseDown={(e) => {
                          e.preventDefault(); // evita blur antes
                          setPlaceId(String(opt.id));
                          setPlaceQuery(opt.label);
                          setShowPlaceSuggestions(false);
                        }}
                      >
                        <span className="combo-option-main">{opt.label}</span>
                      </li>
                    ))}
                  </ul>
                )}
              </div>

              <p className="hint">
                Este trip quedará ligado a ese destino para Explore y las
                estadísticas.
              </p>
            </div>

            <div className="field">
              <label htmlFor="title">Title</label>
              <input
                id="title"
                className="input"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                required
                placeholder="Spring in Kyoto and Tokyo"
              />
            </div>

            <div className="field">
              <label htmlFor="description">Description</label>
              <textarea
                id="description"
                className="textarea"
                rows={3}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="Short description of your route..."
              />
            </div>

            <div className="form-row">
              <div className="field">
                <label htmlFor="startDate">Start date</label>
                <input
                  id="startDate"
                  type="date"
                  className="input"
                  value={startDate}
                  onChange={(e) => setStartDate(e.target.value)}
                />
              </div>
              <div className="field">
                <label htmlFor="endDate">End date</label>
                <input
                  id="endDate"
                  type="date"
                  className="input"
                  value={endDate}
                  onChange={(e) => setEndDate(e.target.value)}
                />
              </div>
            </div>

            <div className="form-row">
              <div className="field">
                <label htmlFor="tags">Tags (comma-separated)</label>
                <input
                  id="tags"
                  className="input"
                  value={tags}
                  onChange={(e) => setTags(e.target.value)}
                  placeholder="Japan, Food, Sakura"
                />
              </div>

              <div className="field">
                <label htmlFor="budget">Budget</label>
                <select
                  id="budget"
                  className="input"
                  value={budgetLevel}
                  onChange={(e) => setBudgetLevel(e.target.value)}
                >
                  <option value="$">$ (Budget)</option>
                  <option value="$$">$$ (Standard)</option>
                  <option value="$$$">$$$ (Premium)</option>
                </select>
              </div>
            </div>

            {/* COVER IMAGE: upload real */}
            <div className="field">
              <label htmlFor="coverImage">Cover image</label>
              <div className="image-upload">
                <input
                  id="coverImage"
                  type="file"
                  accept="image/*"
                  onChange={handleImageChange}
                />

                {imagePreview && (
                  <div className="image-preview">
                    <img src={imagePreview} alt="Cover preview" />
                  </div>
                )}
              </div>
              <p className="hint">
                Upload a photo and we&apos;ll use it as the cover of your trip
                in Explore and Trips.
              </p>
            </div>

            {error && (
              <p style={{ color: "crimson", margin: 0, fontSize: 14 }}>
                {error}
              </p>
            )}

            <button className="btn" type="submit" disabled={loading}>
              {loading ? "Creating..." : "Create trip"}
            </button>
          </form>

          <aside className="contact-info">
            <div className="ci-block">
              <h4>Tips</h4>
              <p className="ci-note">
                The duration in days is calculated from the start and end dates.
              </p>
              <p className="ci-note">
                The destination links this trip to Explore and Community stats.
              </p>
            </div>
          </aside>
        </div>
      </div>
    </main>
  );
}
