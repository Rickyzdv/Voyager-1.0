// src/app/community/new/page.tsx
"use client";

import { useState, useEffect, useMemo } from "react";
import { useRouter } from "next/navigation";
import { apiFetch, getToken } from "../../../lib/api";

type Place = {
  id: number;
  name: string;
  country?: string;
  city?: string;
};

type Experience = {
  id: number;
};

function formatPlace(p: Place): string {
  if (p.city && p.country) return `${p.name} - ${p.city}, ${p.country}`;
  if (p.country) return `${p.name} - ${p.country}`;
  return p.name;
}

export default function NewExperiencePage() {
  const router = useRouter();

  const [places, setPlaces] = useState<Place[]>([]);
  const [placeId, setPlaceId] = useState<string>("");

  const [destinationQuery, setDestinationQuery] = useState("");
  const [showPlaceDropdown, setShowPlaceDropdown] = useState(false);

  const [title, setTitle] = useState("");
  const [content, setContent] = useState("");
  const [visitDate, setVisitDate] = useState("");
  const [rating, setRating] = useState("5");
  const [tags, setTags] = useState("Japan, Kyoto, Sakura");

  const [imageFile, setImageFile] = useState<File | null>(null);
  const [imagePreviewUrl, setImagePreviewUrl] = useState<string | null>(null);

  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Proteger ruta
  useEffect(() => {
    const token = getToken();
    if (!token) {
      router.push("/login");
    }
  }, [router]);

  // Cargar places
  useEffect(() => {
    async function loadPlaces() {
      try {
        const data = await apiFetch<Place[]>("/api/places", { auth: false });
        setPlaces(data || []);

        if (data && data.length > 0) {
          const first = data[0];
          setPlaceId(String(first.id));
          setDestinationQuery(formatPlace(first));
        }
      } catch (err) {
        console.error("Error loading places for experiences", err);
        setError("No se pudieron cargar los destinos para la experiencia.");
      }
    }

    loadPlaces();
  }, []);

  const filteredPlaces = useMemo(() => {
    if (!destinationQuery.trim()) {
      return places.slice(0, 10);
    }
    const q = destinationQuery.toLowerCase();
    return places.filter((p) => formatPlace(p).toLowerCase().includes(q));
  }, [destinationQuery, places]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);

    try {
      if (!placeId) {
        setError("Selecciona un destino para tu foto.");
        setSubmitting(false);
        return;
      }

      // 1) Crear experiencia sin imagen
      const payload = {
        place_id: Number(placeId),
        title,
        content,
        rating: Number(rating) || 0,
        visit_date: visitDate ? new Date(visitDate).toISOString() : null,
        tags,
      };

      const created = await apiFetch<Experience>("/api/experiences", {
        method: "POST",
        auth: true,
        body: JSON.stringify(payload),
      });

      // 2) Upload de imagen si el usuario subió archivo
      if (imageFile && created?.id) {
        const formData = new FormData();
        formData.append("image", imageFile);

        await apiFetch(`/api/experiences/${created.id}/image`, {
          method: "POST",
          body: formData,
        });
      }

      router.push("/#community");
    } catch (err: any) {
      console.error("Error creating experience", err);
      setError(
        err?.message ||
          "No se pudo crear la experiencia. Revisa los datos e intenta de nuevo."
      );
    } finally {
      setSubmitting(false);
    }
  }

  function handleImageChange(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0] || null;
    setImageFile(file);

    if (file) {
      const url = URL.createObjectURL(file);
      setImagePreviewUrl(url);
    } else {
      setImagePreviewUrl(null);
    }
  }

  return (
    <section className="section">
      <div className="container">
        <h1>Create a new experience</h1>
        <p className="section-text">
          Share a travel photo and story with the community.
        </p>

        <div
          className="contact-card"
          style={{ maxWidth: "900px", marginTop: "16px" }}
        >
          {/* FORMULARIO */}
          <form className="contact-form" onSubmit={handleSubmit}>
            {/* DESTINATION (PLACE) - Autocomplete */}
            <div className="field">
              <label htmlFor="destinationInput">Destination</label>
              <div className="autocomplete">
                <input
                  id="destinationInput"
                  className="input"
                  type="text"
                  placeholder="Type a destination…"
                  value={destinationQuery}
                  onChange={(e) => {
                    setDestinationQuery(e.target.value);
                    setShowPlaceDropdown(true);
                  }}
                  onFocus={() => setShowPlaceDropdown(true)}
                  autoComplete="off"
                />
                {showPlaceDropdown && filteredPlaces.length > 0 && (
                  <ul className="autocomplete-list">
                    {filteredPlaces.map((p) => (
                      <li
                        key={p.id}
                        className="autocomplete-item"
                        onMouseDown={(ev) => {
                          ev.preventDefault();
                          setPlaceId(String(p.id));
                          setDestinationQuery(formatPlace(p));
                          setShowPlaceDropdown(false);
                        }}
                      >
                        {formatPlace(p)}
                      </li>
                    ))}
                  </ul>
                )}
              </div>
              <p className="hint">
                This experience will be linked to that destination for Explore
                and stats.
              </p>
            </div>

            <div className="field">
              <label htmlFor="title">Title</label>
              <input
                id="title"
                className="input"
                type="text"
                placeholder="Sunset in Kyoto"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                required
              />
            </div>

            <div className="field">
              <label htmlFor="content">Description</label>
              <textarea
                id="content"
                className="textarea"
                placeholder="Tell the story behind this photo..."
                value={content}
                onChange={(e) => setContent(e.target.value)}
                rows={4}
                required
              />
            </div>

            <div className="form-row">
              <div className="field">
                <label htmlFor="visitDate">Visit date</label>
                <input
                  id="visitDate"
                  className="input"
                  type="date"
                  value={visitDate}
                  onChange={(e) => setVisitDate(e.target.value)}
                />
              </div>

              <div className="field">
                <label htmlFor="rating">Rating</label>
                <select
                  id="rating"
                  className="input"
                  value={rating}
                  onChange={(e) => setRating(e.target.value)}
                >
                  <option value="5">5 - Amazing</option>
                  <option value="4">4 - Great</option>
                  <option value="3">3 - Good</option>
                  <option value="2">2 - Meh</option>
                  <option value="1">1 - Skip</option>
                </select>
              </div>
            </div>

            <div className="form-row">
              <div className="field">
                <label htmlFor="tags">Tags (comma-separated)</label>
                <input
                  id="tags"
                  className="input"
                  type="text"
                  placeholder="Japan, Food, Sakura"
                  value={tags}
                  onChange={(e) => setTags(e.target.value)}
                />
              </div>
            </div>

            {/* Imagen */}
            <div className="field">
              <label htmlFor="imageUpload">Image</label>
              <input
                id="imageUpload"
                className="input"
                type="file"
                accept="image/*"
                onChange={handleImageChange}
              />
              <p className="hint">
                Upload a .jpg or .png. The image will be stored in your backend
                and used in Explore and Community.
              </p>

              {imagePreviewUrl && (
                <div style={{ marginTop: "8px" }}>
                  <p className="hint" style={{ marginBottom: 4 }}>
                    Preview:
                  </p>
                  <img
                    src={imagePreviewUrl}
                    alt="Preview"
                    style={{
                      width: "100%",
                      maxHeight: "220px",
                      objectFit: "cover",
                      borderRadius: "8px",
                      border: "1px solid #e5e7eb",
                    }}
                  />
                </div>
              )}
            </div>

            {error && (
              <p style={{ color: "#dc2626", margin: "4px 0" }}>{error}</p>
            )}

            <button type="submit" className="btn" disabled={submitting}>
              {submitting ? "Creating..." : "Create experience"}
            </button>
          </form>

          {/* COLUMNA DERECHA: TIPS muy simples (como Trips) */}
          <aside className="contact-info">
            <div className="ci-block">
              <h4>Tips</h4>
              <p className="ci-note">
                The visit date and rating help order your history.
              </p>
              <p className="ci-note">
                The destination links this experience to Explore and Community
                stats.
              </p>
            </div>
          </aside>
        </div>
      </div>
    </section>
  );
}
