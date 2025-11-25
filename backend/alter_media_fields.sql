-- 1) Places: imagen
ALTER TABLE places
  ADD COLUMN IF NOT EXISTS image_path TEXT;

-- 2) Experiences: imagen + tags
ALTER TABLE experiences
  ADD COLUMN IF NOT EXISTS image_path TEXT;

ALTER TABLE experiences
  ADD COLUMN IF NOT EXISTS tags TEXT;

-- 3) Trips: portada + tags + duración + presupuesto
ALTER TABLE trips
  ADD COLUMN IF NOT EXISTS cover_image_path TEXT;

ALTER TABLE trips
  ADD COLUMN IF NOT EXISTS tags TEXT;

ALTER TABLE trips
  ADD COLUMN IF NOT EXISTS duration_days INTEGER;

ALTER TABLE trips
  ADD COLUMN IF NOT EXISTS budget_level TEXT;

-- 4) Favorites: trip_id (para guardar itinerarios)
ALTER TABLE favorites
  ADD COLUMN IF NOT EXISTS trip_id INTEGER;

-- (Opcional) foreign key; asume que solo lo ejecutarás una vez.
ALTER TABLE favorites
  ADD CONSTRAINT favorites_trip_id_fkey
  FOREIGN KEY (trip_id) REFERENCES trips(id)
  ON DELETE CASCADE;
