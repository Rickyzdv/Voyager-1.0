// src/components/Community.tsx
"use client";

import { useEffect, useState } from "react";
import { apiFetch, getApiBaseUrl } from "../lib/api";

// ======================== TIPOS ========================

interface ExperienceUser {
  id: number;
  name: string;
  email: string;
}

interface ExperiencePlace {
  id: number;
  name: string;
  country?: string | null;
  city?: string | null;
  description?: string | null;
  image_path?: string | null;
}

interface Experience {
  id: number;
  user_id: number;
  place_id: number;
  title: string;
  content?: string | null;
  rating: number;
  visit_date: string;
  image_path?: string | null;
  tags?: string | null;
  favorites_count?: number | null;
  user: ExperienceUser;
  place: ExperiencePlace;
  created_at: string;
  updated_at: string;
}

type Favorite = {
  id: number;
  trip_id?: number | null;
  place_id?: number | null;
  experience_id?: number | null;
};

// ======================== HELPERS ========================

function buildImageUrl(path?: string | null): string {
  if (!path || path.trim() === "") {
    return getApiBaseUrl().replace(/\/+$/, "") + "/images/torres del paine.jpg";
  }

  if (path.startsWith("http://") || path.startsWith("https://")) {
    return path;
  }

  const base = getApiBaseUrl().replace(/\/+$/, "");
  return `${base}${path}`;
}

function resolveImagePath(exp: Experience): string {
  if (exp.image_path && exp.image_path.trim() !== "") {
    return exp.image_path;
  }
  return "/images/torres del paine.jpg";
}

function formatVisitDate(isoDate?: string): string {
  if (!isoDate) return "";
  const d = new Date(isoDate);
  if (Number.isNaN(d.getTime())) return "";
  return d.toLocaleDateString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
  });
}


// ======================== COMPONENTE HOME ========================

export default function Community() {
  const [experiences, setExperiences] = useState<Experience[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [favoritesByExperience, setFavoritesByExperience] = useState<
    Record<number, number>
  >({});
  const [likingId, setLikingId] = useState<number | null>(null);

  // Cargar SOLO TOP 5
  useEffect(() => {
    let ignore = false;

    async function load() {
      try {
        setLoading(true);
        setError(null);

        const data = await apiFetch<Experience[]>(
          "/api/experiences?sort=popular",
          { auth: false }
        );

        if (!ignore) {
          const sorted = (data || []).sort(
            (a, b) => (b.favorites_count ?? 0) - (a.favorites_count ?? 0)
          );
          setExperiences(sorted.slice(0, 5));
        }
      } catch (err) {
        console.error("Error loading experiences", err);
        if (!ignore)
          setError("No se pudieron cargar las fotos de la comunidad.");
      } finally {
        if (!ignore) setLoading(false);
      }
    }

    load();
    return () => {
      ignore = true;
    };
  }, []);

  // Favoritos del usuario
  async function loadFavorites() {
    try {
      const data = await apiFetch<Favorite[]>("/api/favorites", {
        auth: true,
      });

      const map: Record<number, number> = {};
      for (const fav of data) {
        if (fav.experience_id != null) {
          map[fav.experience_id] = fav.id;
        }
      }
      setFavoritesByExperience(map);
    } catch (err) {
      console.error("Error loading favorites for experiences", err);
    }
  }

  useEffect(() => {
    loadFavorites();
  }, []);

  // Like / unlike (solo afecta al top 5 local)
  async function handleLike(experienceId: number) {
    const existingFavoriteId = favoritesByExperience[experienceId];

    try {
      setLikingId(experienceId);

      if (existingFavoriteId) {
        // quitar like
        await apiFetch(`/api/favorites/${existingFavoriteId}`, {
          method: "DELETE",
          auth: true,
        });

        setFavoritesByExperience((prev) => {
          const copy = { ...prev };
          delete copy[experienceId];
          return copy;
        });

        setExperiences((prev) =>
          [...prev]
            .map((e) =>
              e.id === experienceId
                ? {
                    ...e,
                    favorites_count: Math.max((e.favorites_count ?? 1) - 1, 0),
                  }
                : e
            )
            .sort(
              (a, b) => (b.favorites_count ?? 0) - (a.favorites_count ?? 0)
            )
        );
      } else {
        // dar like
        const newFav = await apiFetch<Favorite>("/api/favorites", {
          method: "POST",
          auth: true,
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ experience_id: experienceId }),
        });

        if (newFav.experience_id != null) {
          setFavoritesByExperience((prev) => ({
            ...prev,
            [newFav.experience_id as number]: newFav.id,
          }));
        }

        setExperiences((prev) =>
          [...prev]
            .map((e) =>
              e.id === experienceId
                ? {
                    ...e,
                    favorites_count: (e.favorites_count ?? 0) + 1,
                  }
                : e
            )
            .sort(
              (a, b) => (b.favorites_count ?? 0) - (a.favorites_count ?? 0)
            )
        );
      }
    } catch (err) {
      console.error("Error toggling favorite", err);
    } finally {
      setLikingId(null);
    }
  }

  // ======================== RENDER HOME ========================

  return (
    <section id="community" className="section community-bg">
      <div className="container">
        {/* Header */}
        <div
          style={{
            display: "flex",
            justifyContent: "space-between",
            alignItems: "center",
            gap: "12px",
          }}
        >
          <div>
            <h2>Community</h2>
            <p className="section-text">
              Top 5 trending photos from recent posts.
            </p>
          </div>

          <a href="/community/new" className="btn small">
            + Share a photo
          </a>
        </div>

        {loading && (
          <p className="section-text">Cargando fotos de la comunidad...</p>
        )}

        {error && (
          <p className="section-text" style={{ color: "#dc2626" }}>
            {error}
          </p>
        )}

        {!loading && !error && experiences.length === 0 && (
          <p className="section-text">
            Todavía no hay experiencias compartidas. ¡Pronto verás aquí fotos de
            la comunidad!
          </p>
        )}

        {!loading && !error && experiences.length > 0 && (
          <>
            {/* GRID TOP 5 */}
            <ul className="gallery">
              {experiences.map((exp, index) => {
                const featured = index === 0;
                const img = resolveImagePath(exp);
                const lightboxId = `exp-home-${exp.id}`;
                const isLiked = Boolean(favoritesByExperience[exp.id]);

                return (
                  <li
                    key={exp.id}
                    className={`photo-card ${featured ? "featured" : ""}`}
                  >
                    <a href={`#${lightboxId}`}>
                      <img
                        src={buildImageUrl(img)}
                        alt={exp.title}
                        onError={(e) => {
                          e.currentTarget.src = buildImageUrl(
                            "/images/torres del paine.jpg"
                          );
                        }}
                      />

                      <div className="p-badge">🔥 Trending #{index + 1}</div>

                      <div className="p-overlay">
                        <h4>{exp.title}</h4>

                        <div
                          style={{
                            display: "flex",
                            justifyContent: "space-between",
                            alignItems: "center",
                            gap: "8px",
                          }}
                        >
                          <p style={{ margin: 0, fontSize: "13px" }}>
                            by @{exp.user?.name} · {exp.place?.name}
                            {exp.place?.country ? ` · ${exp.place.country}` : ""}
                          </p>

                          <button
                            type="button"
                            className={`like-button ${isLiked ? "liked" : ""}`}
                            onClick={(ev) => {
                              ev.preventDefault();
                              ev.stopPropagation();
                              handleLike(exp.id);
                            }}
                            disabled={likingId === exp.id}
                          >
                            {likingId === exp.id ? "…" : "♥"}
                            <span>{exp.favorites_count ?? 0}</span>
                          </button>
                        </div>
                      </div>
                    </a>
                  </li>
                );
              })}
            </ul>

            {/* LIGHTBOXES HOME (TOP 5) */}
            {experiences.map((exp) => {
              const img = resolveImagePath(exp);
              const isLiked = Boolean(favoritesByExperience[exp.id]);
              const id = `exp-home-${exp.id}`;

              const tagList =
                (exp.tags || "")
                  .split(",")
                  .map((t) => t.trim())
                  .filter(Boolean) || [];

              return (
                <div key={`lb-home-${exp.id}`} id={id} className="lightbox">
                  <a href="#community" className="lb-close" aria-label="Close lightbox">
                    ✕
                  </a>

                  <div
                    style={{
                      maxWidth: "960px",
                      width: "100%",
                      margin: "0 16px",
                      background: "#ffffff",
                      borderRadius: "18px",
                      overflow: "hidden",
                      boxShadow: "0 24px 48px rgba(15,23,42,0.45)",
                      display: "grid",
                      gridTemplateColumns: "minmax(0, 3fr) minmax(0, 2fr)",
                    }}
                  >
                    <div style={{ position: "relative" }}>
                      <img
                        src={buildImageUrl(img)}
                        alt={exp.title}
                        onError={(e) => {
                          e.currentTarget.src = buildImageUrl(
                            "/images/torres del paine.jpg"
                          );
                        }}
                        style={{
                          width: "100%",
                          height: "100%",
                          objectFit: "cover",
                        }}
                      />
                    </div>

                    <div
                      style={{
                        padding: "20px 24px",
                        display: "flex",
                        flexDirection: "column",
                        gap: "8px",
                      }}
                    >
                      <h3 style={{ margin: 0 }}>{exp.title}</h3>

                      <p
                        style={{
                          margin: "4px 0 0",
                          fontSize: "14px",
                          color: "#4b5563",
                        }}
                      >
                        by <strong>@{exp.user?.name}</strong>
                        {exp.place?.name && <> · {exp.place.name}</>}
                        {exp.place?.country && <> · {exp.place.country}</>}
                      </p>

                      {exp.visit_date && (
                        <p
                          style={{
                            margin: "4px 0 0",
                            fontSize: "13px",
                            color: "#6b7280",
                          }}
                        >
                          Visited on{" "}
                          <strong>{formatVisitDate(exp.visit_date)}</strong>
                        </p>
                      )}

                      <p style={{ margin: "10px 0 0", fontSize: "14px" }}>
                        {exp.content || "No description yet."}
                      </p>

                      <div
                        style={{
                          display: "flex",
                          alignItems: "center",
                          justifyContent: "space-between",
                          marginTop: "12px",
                          gap: "12px",
                        }}
                      >
                        {exp.rating && (
                          <p style={{ margin: 0, fontSize: "14px" }}>
                            Rating:{" "}
                            <strong>
                              {exp.rating}/5{" "}
                              {"★".repeat(exp.rating).padEnd(5, "☆")}
                            </strong>
                          </p>
                        )}

                        <button
                          type="button"
                          className={`like-button ${isLiked ? "liked" : ""}`}
                          onClick={() => handleLike(exp.id)}
                          disabled={likingId === exp.id}
                        >
                          {likingId === exp.id ? "…" : "♥"}
                          <span>{exp.favorites_count ?? 0}</span>
                        </button>
                      </div>

                      {tagList.length > 0 && (
                        <div
                          style={{
                            marginTop: "10px",
                            display: "flex",
                            flexWrap: "wrap",
                            gap: "6px",
                          }}
                        >
                          {tagList.map((tag) => (
                            <span
                              key={tag}
                              style={{
                                fontSize: "11px",
                                padding: "4px 10px",
                                borderRadius: "999px",
                                background: "#eff6ff",
                                color: "#1d4ed8",
                                border: "1px solid #dbeafe",
                              }}
                            >
                              {tag}
                            </span>
                          ))}
                        </div>
                      )}
                    </div>
                  </div>
                </div>
              );
            })}
            {/* Botón para ir a la página completa */}
            <div style={{ marginTop: "24px", textAlign: "center" }}>
              <a href="/community" className="btn small">
                View all photos
              </a>
            </div>
          </>
        )}
      </div>
    </section>
  );
}
