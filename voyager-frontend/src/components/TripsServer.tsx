// src/components/TripsServer.tsx
"use client";

import { useEffect, useState } from "react";
import { apiFetch, getApiBaseUrl } from "../lib/api";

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
    // Fallback a una imagen de demo en el frontend
    return "/images/torres del paine.jpg";
  }

  // Si ya es URL absoluta
  if (path.startsWith("http://") || path.startsWith("https://")) {
    return path;
  }

  const base = getApiBaseUrl().replace(/\/+$/, "");
  return `${base}${path}`;
}

// Número de trips visibles en la home
const VISIBLE_TRIPS = 3;

export default function TripsServer() {
  const [trips, setTrips] = useState<Trip[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // tripId -> favoriteId (para saber si ESTE usuario ya dio like)
  const [favoritesByTrip, setFavoritesByTrip] = useState<Record<number, number>>(
    {}
  );
  const [likingId, setLikingId] = useState<number | null>(null);
  const [expandedId, setExpandedId] = useState<number | null>(null);

  // ---- Cargar trips ----
  async function loadTrips() {
    try {
      setError(null);
      const data = await apiFetch<Trip[]>("/api/trips?sort=popular", {
        auth: false, // público
      });
      setTrips(data);
    } catch (err) {
      if (err instanceof Error) setError(err.message);
      else setError("Error loading trips");
    } finally {
      setLoading(false);
    }
  }

  // ---- Cargar favoritos del usuario logueado ----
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
      // Si por alguna razón da 401 u otro, no truenes la UI
      console.error("Error loading favorites", err);
    }
  }

  useEffect(() => {
    loadTrips();
    loadFavorites();
  }, []);

  // ---- Toggle like/unlike ----
  async function handleLike(tripId: number) {
    const existingFavoriteId = favoritesByTrip[tripId];

    try {
      setLikingId(tripId);

      if (existingFavoriteId) {
        // Ya tenía like -> quitar
        await apiFetch(`/api/favorites/${existingFavoriteId}`, {
          method: "DELETE",
          auth: true,
        });

        // Actualizar mapa de favoritos
        setFavoritesByTrip((prev) => {
          const copy = { ...prev };
          delete copy[tripId];
          return copy;
        });

        // Bajar contador en trips (pero NUNCA abajo de 0)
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
        // No tenía like -> crear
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

        // Subir contador en trips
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

  // Trip expandido para ver detalles
  const expandedTrip = trips.find((t) => t.id === expandedId) ?? null;

  // Solo mostramos los primeros 3 en la home
  const visibleTrips = trips.slice(0, VISIBLE_TRIPS);

  return (
    <section id="trips" className="section alt">
      <div className="container">
        {/* Header de sección */}
        <div className="trips-head">
          <div>
            <h2>Recommended trips</h2>
            <p className="section-text">
              Curated by the community. Top itineraries from everyone.
            </p>
          </div>

          <a href="/trips/new" className="btn small">
            + Create new trip
          </a>
        </div>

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
            {/* WRAPPER HORIZONTAL */}
            <div className="trip-carousel">
              <ul className="trip-grid">
                {visibleTrips.map((t) => {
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

                          {/* ❤️ contador con toggle */}
                          <button
                            type="button"
                            onClick={() => handleLike(t.id)}
                            disabled={likingId === t.id}
                            className={`like-button ${
                              isLiked ? "liked" : ""
                            }`}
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
                          {t.duration_days
                            ? `${t.duration_days} days · `
                            : ""}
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

                            // si vamos a abrir el trip, hacemos scroll suave al panel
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
                          {expandedId === t.id ? "Hide details" : "View trip"}
                        </button>
                      </div>
                    </li>
                  );
                })}
              </ul>
            </div>

            {/* PANEL DE DETALLES, debajo de la tira horizontal */}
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
                        // Cerramos el panel
                        setExpandedId(null);

                        // Hacemos scroll suave de regreso a la sección de trips
                        setTimeout(() => {
                          const tripsSection = document.getElementById("trips");
                          if (tripsSection) {
                            tripsSection.scrollIntoView({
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

                  {expandedTrip.tags &&
                    expandedTrip.tags.trim() !== "" && (
                      <p className="it-panel-meta">
                        Tags:{" "}
                        {expandedTrip.tags
                          .split(",")
                          .map((t) => t.trim())
                          .join(" · ")}
                      </p>
                    )}

                  <p className="it-panel-notes">
                    {expandedTrip.description ||
                      "No description provided yet."}
                  </p>
                </div>
              </section>
            )}

            {/* Botón "View all trips" SIEMPRE que haya trips */}
            <div style={{ marginTop: "24px", textAlign: "center" }}>
              <a href="/trips" className="btn small">
                View all trips
              </a>
            </div>
          </>
        )}
      </div>
    </section>
  );
}
