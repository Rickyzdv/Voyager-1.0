"use client";

import { useEffect, useState } from "react";
import { apiFetch, getApiBaseUrl } from "../../lib/api";

type TripUser = {
  id: number;
  name: string;
  email: string;
};

type Trip = {
  id: number;
  title: string;
  description?: string | null;
  cover_image_path?: string | null;
  favorites_count?: number | null;
  tags?: string | null;
  duration_days?: number | null;
  budget_level?: string | null;
  user?: TripUser;
};

type Favorite = {
  id: number;
  trip_id?: number | null;
  place_id?: number | null;
  experience_id?: number | null;
};

function buildImageUrl(path?: string | null): string {
  if (!path) {
    return "/images/torres del paine.jpg";
  }

  if (path.startsWith("http://") || path.startsWith("https://")) {
    return path;
  }

  const base = getApiBaseUrl().replace(/\/+$/, "");
  return `${base}${path}`;
}

export default function TripsPage() {
  const [trips, setTrips] = useState<Trip[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [favoritesByTrip, setFavoritesByTrip] = useState<Record<number, number>>(
    {}
  );
  const [likingId, setLikingId] = useState<number | null>(null);

  // Para mostrar/ocultar descripción
  const [expandedId, setExpandedId] = useState<number | null>(null);

  async function loadTrips() {
    try {
      setError(null);
      const data = await apiFetch<Trip[]>("/api/trips?sort=popular", {
        auth: false,
      });
      setTrips(data);
    } catch (err) {
      if (err instanceof Error) setError(err.message);
      else setError("Error loading trips");
    } finally {
      setLoading(false);
    }
  }

  async function loadFavorites() {
    try {
      const data = await apiFetch<Favorite[]>("/api/favorites", {
        auth: true,
      });

      const map: Record<number, number> = {};
      for (const fav of data) {
        if (fav.trip_id != null) {
          map[fav.trip_id] = fav.id;
        }
      }
      setFavoritesByTrip(map);
    } catch (err) {
      console.error("Error loading favorites", err);
    }
  }

  useEffect(() => {
    loadTrips();
    loadFavorites();
  }, []);

  async function handleLike(tripId: number) {
    const existingFavoriteId = favoritesByTrip[tripId];

    try {
      setLikingId(tripId);

      if (existingFavoriteId) {
        await apiFetch(`/api/favorites/${existingFavoriteId}`, {
          method: "DELETE",
          auth: true,
        });

        setFavoritesByTrip((prev) => {
          const copy = { ...prev };
          delete copy[tripId];
          return copy;
        });

        setTrips((prev) =>
          prev.map((t) =>
            t.id === tripId
              ? {
                  ...t,
                  favorites_count: Math.max((t.favorites_count ?? 1) - 1, 0),
                }
              : t
          )
        );
      } else {
        const newFav = await apiFetch<Favorite>("/api/favorites", {
          method: "POST",
          auth: true,
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ trip_id: tripId }),
        });

        if (newFav.trip_id != null) {
          setFavoritesByTrip((prev) => ({
            ...prev,
            [newFav.trip_id as number]: newFav.id,
          }));
        }

        setTrips((prev) =>
          prev.map((t) =>
            t.id === tripId
              ? {
                  ...t,
                  favorites_count: (t.favorites_count ?? 0) + 1,
                }
              : t
          )
        );
      }
    } catch (err) {
      console.error("Error toggling favorite", err);
    } finally {
      setLikingId(null);
    }
  }

  const expandedTrip = trips.find((t) => t.id === expandedId) ?? null;

  return (
    <main className="section">
      <div className="container">
      <header
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          gap: "12px",
          marginBottom: "24px",
        }}
      >
        <div>
          <h1>All trips</h1>
          <p className="section-text">
            Explore every itinerary created by the Voyager community.
          </p>
        </div>

        {/* Botones de la derecha: Back + Create */}
        <div style={{ display: "flex", gap: "8px" }}>
          <a
            href="/"
            className="btn small"
            style={{
              backgroundColor: "#fff",
              color: "#111827",
              border: "1px solid #e5e7eb",
            }}
          >
            ← Back to home
          </a>

          <a href="/trips/new" className="btn small">
            + Create new trip
          </a>
        </div>
      </header>
        {loading && <p className="section-text">Loading trips...</p>}

        {error && !loading && (
          <p className="section-text" style={{ color: "crimson" }}>
            Could not load trips: {error}
          </p>
        )}

        {!loading && !error && trips.length === 0 && (
          <p className="section-text">No trips yet. Create the first one!</p>
        )}

        {!loading && !error && trips.length > 0 && (
          <>
            <ul className="trip-grid full-grid">
              {trips.map((t) => {
                const isLiked = Boolean(favoritesByTrip[t.id]);

                return (
                  <li key={t.id} className="itinerary-card">
                    <img
                      src={buildImageUrl(t.cover_image_path)}
                      alt={t.title}
                      className="it-img"
                    />

                    <div className="it-body">
                      <div className="it-row">
                        <h4 className="it-title">{t.title}</h4>

                        <button
                          type="button"
                          onClick={() => handleLike(t.id)}
                          disabled={likingId === t.id}
                          className={`like-button ${isLiked ? "liked" : ""}`}
                        >
                          {likingId === t.id ? "…" : "♥"}
                          <span>{t.favorites_count ?? 0}</span>
                        </button>
                      </div>

                      {t.user && (
                        <p className="it-meta">
                          by <strong>{t.user.name}</strong>
                        </p>
                      )}

                      <p className="it-meta">
                        {t.duration_days ? `${t.duration_days} days · ` : ""}
                        {t.budget_level && t.budget_level !== ""
                          ? t.budget_level
                          : "$$"}
                      </p>

                      {t.tags && t.tags.trim() !== "" && (
                        <p className="it-tags">
                          {t.tags.split(",").map((tag) => (
                            <span key={tag.trim()}>{tag.trim()}</span>
                          ))}
                        </p>
                      )}

                      <button
                        type="button"
                        className="btn small"
                        onClick={() => {
                          const nextId = expandedId === t.id ? null : t.id;
                          setExpandedId(nextId);

                          // Si vamos a abrir, hacemos scroll suave al panel
                          if (nextId !== null) {
                            setTimeout(() => {
                              const panel = document.getElementById(`trip-panel-${nextId}`);
                              if (panel) {
                                panel.scrollIntoView({
                                  behavior: "smooth",
                                  block: "start",
                                });
                              }
                            }, 100);
                          }
                        }}
                      >
                        {expandedId === t.id ? "Hide details" : "View details"}
                      </button>
                    </div>
                  </li>
                );
              })}
            </ul>

            {expandedTrip && (
              <section
                  id={`trip-panel-${expandedTrip.id}`}
                  className="itinerary-panel open"
                >
                <div className="it-panel-inner">
                  <div className="it-panel-head">
                    <h3>{expandedTrip.title}</h3>
                    <button
                      type="button"
                      className="close-link"
                      onClick={() => {
                        setExpandedId(null);

                        // Subir suavemente al header de la página "All trips"
                        setTimeout(() => {
                          const header = document.querySelector("main .container");
                          if (header) {
                            header.scrollIntoView({
                              behavior: "smooth",
                              block: "start",
                            });
                          }
                        }, 100);
                      }}
                    >
                      ✕
                    </button>
                  </div>
                  <p className="it-panel-meta">
                    {expandedTrip.duration_days
                      ? `${expandedTrip.duration_days} days · `
                      : ""}
                    {expandedTrip.budget_level &&
                    expandedTrip.budget_level !== ""
                      ? expandedTrip.budget_level
                      : "$$"}
                  </p>

                  {expandedTrip.tags && expandedTrip.tags.trim() !== "" && (
                    <p className="it-panel-meta">
                      Tags:{" "}
                      {expandedTrip.tags
                        .split(",")
                        .map((t) => t.trim())
                        .join(" · ")}
                    </p>
                  )}

                  <p className="it-panel-notes">
                    {expandedTrip.description || "No description provided yet."}
                  </p>
                </div>
              </section>
            )}
          </>
        )}
      </div>
    </main>
  );
}
