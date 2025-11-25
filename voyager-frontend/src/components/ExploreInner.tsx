// src/components/ExploreInner.tsx
"use client";

import { useEffect, useMemo, useState } from "react";
import { MapContainer, TileLayer, Marker, Popup } from "react-leaflet";
import "leaflet/dist/leaflet.css";
import L from "leaflet";

import { apiFetch, getApiBaseUrl } from "../lib/api";


import marker2x from "leaflet/dist/images/marker-icon-2x.png";
import marker from "leaflet/dist/images/marker-icon.png";
import markerShadow from "leaflet/dist/images/marker-shadow.png";

type Place = {
  id: number;
  name: string;
  country?: string;
  city?: string;
  description?: string;
  latitude: number;
  longitude: number;
  image_path?: string;
};

type Trip = {
  id: number;
  place_id: number;
  title: string;
  favorites_count?: number;
  cover_image_path?: string;
};

type Experience = {
  id: number;
  place_id: number;
  title: string;
  favorites_count?: number;
  image_path?: string;
};

type MarkerData = {
  place: Place;
  trips: Trip[];
  experiences: Experience[];
};

const MARKER_STYLE_VARIANT: 1 | 2 | 3 = 2;

const defaultIcon = L.icon({
  iconUrl: marker.src,
  iconRetinaUrl: marker2x.src,
  shadowUrl: markerShadow.src,
  iconSize: [25, 41],
  iconAnchor: [12, 41],
  popupAnchor: [1, -34],
  shadowSize: [41, 41],
});

// ===== Helpers para estilos de marker =====
function getMarkerEmoji(m: MarkerData): string {
  const hasTrips = m.trips.length > 0;
  const hasPhotos = m.experiences.length > 0;

  if (hasTrips && hasPhotos) return "📘📸";  // ambos tipos
  if (hasTrips) return "📘";               // sólo trips
  if (hasPhotos) return "📸";              // sólo fotos
  return "📍";                             // fallback raro
}

function createMarkerIcon(m: MarkerData): L.Icon | L.DivIcon {
  // Variante 3: usamos el marker default de Leaflet
  if (MARKER_STYLE_VARIANT === 3) {
    return defaultIcon;
  }

  // Variante 1: Emoji badge
  if (MARKER_STYLE_VARIANT === 1) {
    const emoji = getMarkerEmoji(m);

    return L.divIcon({
      className: "marker-emoji",      // se estiliza en CSS
      html: `<div class="marker-emoji-inner">${emoji}</div>`,
      iconSize: [34, 34],
      iconAnchor: [17, 34],
      popupAnchor: [0, -28],
    });
  }

  // Variante 2: Círculo con contador
  const tripsCount = m.trips.length;
  const photosCount = m.experiences.length;
  const total = tripsCount + photosCount;

  const hasTrips = tripsCount > 0;
  const hasPhotos = photosCount > 0;

  // Colores según contenido
  let bg = "#0a84ff"; // sólo trips → azul
  if (hasPhotos && !hasTrips) bg = "#f97316"; // sólo fotos → naranja
  if (hasTrips && hasPhotos) bg = "#8b5cf6";  // ambos → morado

  return L.divIcon({
    className: "marker-circle", // se estiliza en CSS
    html: `<div class="marker-circle-inner" style="background:${bg}">
             <span class="marker-circle-total">${total}</span>
           </div>`,
    iconSize: [32, 32],
    iconAnchor: [16, 32],
    popupAnchor: [0, -26],
  });
}


function formatPlaceTitle(p: Place) {
  if (p.city && p.country) return `${p.city}, ${p.country}`;
  if (p.country) return `${p.name}, ${p.country}`;
  return p.name;
}

function buildImageUrl(path?: string): string {
  if (!path) {
    // fallback genérico
    return "/images/kyoto.jpg";
  }

  // Si ya viene como URL absoluta (por ejemplo de otra fuente)
  if (path.startsWith("http://") || path.startsWith("https://")) {
    return path;
  }

  // Si es algo tipo /images/... o /uploads/...
  const base = getApiBaseUrl().replace(/\/+$/, "");
  return `${base}${path}`;
}


function pickImage(m: MarkerData): string {
  const tripWithImage = m.trips.find((t) => t.cover_image_path);
  if (tripWithImage?.cover_image_path) return tripWithImage.cover_image_path!;

  const expWithImage = m.experiences.find((e) => e.image_path);
  if (expWithImage?.image_path) return expWithImage.image_path!;

  if (m.place.image_path) return m.place.image_path;

  // Fallback simple; puedes cambiarlo por una imagen genérica tuya
  return "/images/kyoto.jpg";
}

export default function ExploreInner() {
  const [places, setPlaces] = useState<Place[]>([]);
  const [trips, setTrips] = useState<Trip[]>([]);
  const [experiences, setExperiences] = useState<Experience[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Cargar data del backend
  useEffect(() => {
    async function loadData() {
      setLoading(true);
      setError(null);
      try {
        const [placesRes, tripsRes, expsRes] = await Promise.all([
          apiFetch<Place[]>("/api/places", { auth: false }),
          apiFetch<Trip[]>("/api/trips?sort=popular", { auth: false }),
          apiFetch<Experience[]>("/api/experiences?sort=popular", {
            auth: false,
          }),
        ]);

        setPlaces(placesRes || []);
        setTrips(tripsRes || []);
        setExperiences(expsRes || []);
      } catch (err) {
        console.error("Error loading explore data", err);
        setError("Could not load map data.");
      } finally {
        setLoading(false);
      }
    }

    loadData();
  }, []);

  // Construir markers: un marker por place con contenido
  const markers: MarkerData[] = useMemo(() => {
    if (!places.length) return [];

    const byPlace = new Map<number, MarkerData>();

    for (const place of places) {
      // ignorar lugares sin coords reales
      if (!place.latitude && !place.longitude) continue;

      byPlace.set(place.id, { place, trips: [], experiences: [] });
    }

    for (const t of trips) {
      const entry = byPlace.get(t.place_id);
      if (entry) {
        entry.trips.push(t);
      }
    }

    for (const e of experiences) {
      const entry = byPlace.get(e.place_id);
      if (entry) {
        entry.experiences.push(e);
      }
    }

    // Solo markers que tengan al menos un trip o una experience
    return Array.from(byPlace.values()).filter(
      (m) => m.trips.length > 0 || m.experiences.length > 0
    );
  }, [places, trips, experiences]);

  // Top destinos "Popular now"
  const popular = useMemo(() => {
    if (!markers.length) return [];

    const scored = markers.map((m) => {
      const favTrips = m.trips.reduce(
        (sum, t) => sum + (t.favorites_count || 0),
        0
      );
      const favExps = m.experiences.reduce(
        (sum, e) => sum + (e.favorites_count || 0),
        0
      );
      const totalFavs = favTrips + favExps;

      const totalPosts = m.trips.length + m.experiences.length;

      return {
        ...m,
        totalFavs,
        totalPosts,
      };
    });

    // Primero por favoritos, luego por cantidad de posts
    scored.sort((a, b) => {
      if (b.totalFavs !== a.totalFavs) return b.totalFavs - a.totalFavs;
      return b.totalPosts - a.totalPosts;
    });

    return scored.slice(0, 3);
  }, [markers]);

  return (
    <section id="explore" className="section">
      <div className="container">
        <h2>Explore by map</h2>
        <p className="section-text">
          Move around the map and click a marker to jump to guides and photos
          from the community.
        </p>

        <div className="map-frame">
          <MapContainer
            center={[25, 0]}
            zoom={2}
            style={{ height: 420, width: "100%" }}
          >
            <TileLayer
              attribution='&copy; <a href="https://www.openstreetmap.org/">OpenStreetMap</a> contributors'
              url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
            />

            {!loading &&
              markers.map((m) => (
                <Marker
                  key={m.place.id}
                  position={[m.place.latitude, m.place.longitude]}
                  icon={createMarkerIcon(m)}
                >
                  <Popup>
                    <strong>{formatPlaceTitle(m.place)}</strong>
                    <br />

                    <div className="popup-counts">
                      {m.trips.length > 0 && (
                        <span className="popup-badge trips">
                          {m.trips.length} trip{m.trips.length !== 1 ? "s" : ""}
                        </span>
                      )}

                      {m.experiences.length > 0 && (
                        <span className="popup-badge photos">
                          {m.experiences.length} photo{m.experiences.length !== 1 ? "s" : ""}
                        </span>
                      )}
                    </div>

                    <div style={{ marginTop: 8, display: "flex", gap: 8 }}>
                      {m.trips.length > 0 && (
                        <a className="btn small" href="#trips">
                          View trips
                        </a>
                      )}
                      {m.experiences.length > 0 && (
                        <a
                          className="btn small"
                          style={{ background: "var(--gray-200)", color: "#111" }}
                          href="#community"
                        >
                          View photos
                        </a>
                      )}
                    </div>
                  </Popup>
                </Marker>
              ))}
          </MapContainer>
        </div>

        <h3 className="subhead">Popular now</h3>

        {loading && <p>Loading popular destinations…</p>}

        {!loading && popular.length === 0 && (
          <p>
            No popular destinations yet. Create a trip or share a photo in the
            community!
          </p>
        )}

        {!loading && popular.length > 0 && (
          <ul className="strip">
            {popular.map((m, index) => {
              const imgPath = pickImage(m);
              const subtitle =
                m.place.country && m.place.city
                  ? `${m.place.country} · ${m.place.city}`
                  : m.place.country || "Destination";

              const rank = index + 1;

              return (
                <li key={m.place.id} className="tile">
                  <div className="tile-image-wrap">
                    <span className="tile-rank">#{rank}</span>
                    <img
                      src={buildImageUrl(imgPath)}
                      alt={m.place.name}
                      onError={(e) => {
                        e.currentTarget.src = buildImageUrl("/images/kyoto.jpg");
                      }}
                    />
                  </div>

                  <div className="tile-body">
                    <h4>{m.place.name}</h4>
                    <p className="tile-subtitle">{subtitle}</p>
                    <p className="tile-meta">
                      {m.totalFavs ?? 0} favorites · {m.totalPosts ?? 0} posts
                    </p>
                  </div>
                </li>
              );
            })}
          </ul>
        )}

        {error && (
          <p style={{ color: "crimson", marginTop: 12, fontSize: 14 }}>
            {error}
          </p>
        )}
      </div>
    </section>
  );
}
