-- =========================================================
-- SEED DEMO VOYAGER: trips, experiences, favorites
-- Usa los places existentes de seed_places_global.sql
-- Usuario dueño: Ricky (ricky@example.com, id = 1)
-- =========================================================

BEGIN;

-- Limpia solo contenido dinámico (NO toca users ni places)
TRUNCATE TABLE
  favorites,
  comments,
  experiences,
  trips
RESTART IDENTITY CASCADE;

-- =========================================================
-- TRIPS DE DEMO
-- =========================================================
INSERT INTO trips (
  user_id, place_id, title, description,
  start_date, end_date,
  created_at, updated_at,
  cover_image_path, tags, duration_days, budget_level
)
VALUES
-- 1. Tokyo
(
  1,
  (SELECT id FROM places
   WHERE name = 'Tokyo - Shinjuku'
     AND country = 'Japan'
   LIMIT 1),
  'Tokyo night lights',
  'One week exploring Shinjuku, Shibuya and Akihabara with ramen, arcades and city views.',
  '2025-03-10 00:00:00+00',
  '2025-03-17 00:00:00+00',
  NOW(), NOW(),
  '/images/tokyo.jpg',
  'City,Food,Culture',
  7,
  '$$'
),

-- 2. Kyoto
(
  1,
  (SELECT id FROM places
   WHERE name = 'Kyoto - Fushimi Inari Taisha'
     AND country = 'Japan'
   LIMIT 1),
  'Kyoto temples & torii gates',
  'Three days in Kyoto visiting Fushimi Inari, Kiyomizudera and traditional streets.',
  '2025-04-01 00:00:00+00',
  '2025-04-04 00:00:00+00',
  NOW(), NOW(),
  '/images/kyoto.jpg',
  'Culture,Temples,Walks',
  3,
  '$$'
),

-- 3. Osaka
(
  1,
  (SELECT id FROM places
   WHERE name = 'Osaka - Namba & Dotonbori'
     AND country = 'Japan'
   LIMIT 1),
  'Osaka food crawl',
  'Street food, neon lights and day trip to Osaka Castle.',
  '2025-05-10 00:00:00+00',
  '2025-05-14 00:00:00+00',
  NOW(), NOW(),
  '/images/tulum1.jpg',       -- usamos tulum1 como foto colorida
  'Food,Nightlife,City',
  4,
  '$$'
),

-- 4. Paris
(
  1,
  (SELECT id FROM places
   WHERE name = 'Paris - Eiffel Tower'
     AND country = 'France'
   LIMIT 1),
  'Paris classics',
  'Louvre, Eiffel Tower sunset picnic and walks along the Seine.',
  '2025-06-05 00:00:00+00',
  '2025-06-10 00:00:00+00',
  NOW(), NOW(),
  '/images/paris.jpg',
  'Culture,Museums,City',
  5,
  '$$$'
),

-- 5. Rome
(
  1,
  (SELECT id FROM places
   WHERE name = 'Rome - Colosseum'
     AND country = 'Italy'
   LIMIT 1),
  'Rome & the Colosseum',
  'Ancient Rome, Vatican Museums and a lot of gelato.',
  '2025-09-01 00:00:00+00',
  '2025-09-07 00:00:00+00',
  NOW(), NOW(),
  '/images/coliseo.jpg',
  'History,Food,City',
  6,
  '$$'
),

-- 6. Edinburgh
(
  1,
  (SELECT id FROM places
   WHERE name = 'Edinburgh - Old Town'
     AND country = 'United Kingdom'
   LIMIT 1),
  'Edinburgh old town escape',
  'Stone streets, Edinburgh Castle and Arthur’s Seat hike.',
  '2025-08-15 00:00:00+00',
  '2025-08-20 00:00:00+00',
  NOW(), NOW(),
  '/images/edinburgo.jpg',
  'History,Hike,Scenic',
  5,
  '$$'
),

-- 7. Cancún
(
  1,
  (SELECT id FROM places
   WHERE name = 'Cancún - Hotel Zone'
     AND country = 'Mexico'
   LIMIT 1),
  'Cancún beaches & cenotes',
  'Relax days at the beach plus a day trip to cenotes and Isla Mujeres.',
  '2025-07-10 00:00:00+00',
  '2025-07-15 00:00:00+00',
  NOW(), NOW(),
  '/images/waterfall.jpg',
  'Beach,Relax,Swimming',
  5,
  '$$'
);

-- =========================================================
-- EXPERIENCES DE DEMO
-- =========================================================
INSERT INTO experiences (
  user_id, place_id, title, content,
  rating, visit_date,
  created_at, updated_at,
  image_path, tags
)
VALUES
-- Tokyo
(
  1,
  (SELECT id FROM places
   WHERE name = 'Tokyo - Shinjuku'
     AND country = 'Japan'
   LIMIT 1),
  'Shinjuku night view',
  'View from the Tokyo Metropolitan Government Building. Free and amazing city lights.',
  5,
  '2024-03-12 00:00:00+00',
  NOW(), NOW(),
  '/images/tokyo.jpg',
  'City,Night,Viewpoint'
),

-- Kyoto
(
  1,
  (SELECT id FROM places
   WHERE name = 'Kyoto - Fushimi Inari Taisha'
     AND country = 'Japan'
   LIMIT 1),
  'Thousand torii gates walk',
  'Hike starting at sunrise through the red gates with almost no people around.',
  5,
  '2024-04-03 00:00:00+00',
  NOW(), NOW(),
  '/images/kyoto.jpg',
  'Hike,Temples,Sunrise'
),

-- Osaka
(
  1,
  (SELECT id FROM places
   WHERE name = 'Osaka - Namba & Dotonbori'
     AND country = 'Japan'
   LIMIT 1),
  'Takoyaki in Dotonbori',
  'Street food everywhere, perfect to try takoyaki and okonomiyaki.',
  4,
  '2024-04-05 00:00:00+00',
  NOW(), NOW(),
  '/images/fjords.jpg',
  'Food,Street,City'
),

-- Paris
(
  1,
  (SELECT id FROM places
   WHERE name = 'Paris - Eiffel Tower'
     AND country = 'France'
   LIMIT 1),
  'Picnic under the Eiffel Tower',
  'We waited for the first sparkle at night with cheese, baguette and friends.',
  5,
  '2023-06-08 00:00:00+00',
  NOW(), NOW(),
  '/images/paris.jpg',
  'Picnic,City,Romantic'
),

-- Rome
(
  1,
  (SELECT id FROM places
   WHERE name = 'Rome - Colosseum'
     AND country = 'Italy'
   LIMIT 1),
  'Colosseum early tour',
  'First-morning guided tour with access to the arena floor.',
  5,
  '2023-09-03 00:00:00+00',
  NOW(), NOW(),
  '/images/coliseo.jpg',
  'History,Museum'
),

-- Edinburgh
(
  1,
  (SELECT id FROM places
   WHERE name = 'Edinburgh - Old Town'
     AND country = 'United Kingdom'
   LIMIT 1),
  'Rainy afternoon in Victoria Street',
  'Colorful street with cozy cafés and bookshops, perfect on a rainy day.',
  4,
  '2023-10-02 00:00:00+00',
  NOW(), NOW(),
  '/images/edinburgo.jpg',
  'City,Rain,Coffee'
),

-- Machu Picchu
(
  1,
  (SELECT id FROM places
   WHERE name = 'Machu Picchu'
     AND country = 'Peru'
   LIMIT 1),
  'First view from Sun Gate',
  'Arriving by the Inca Trail and seeing the citadel from above.',
  5,
  '2024-05-12 00:00:00+00',
  NOW(), NOW(),
  '/images/machupichu.jpg',
  'Hike,History,Viewpoint'
),

-- Petra
(
  1,
  (SELECT id FROM places
   WHERE name = 'Petra - Visitor Center'
     AND country = 'Jordan'
   LIMIT 1),
  'Treasury at golden hour',
  'Walked through the Siq in the afternoon to catch the warm light on the Treasury.',
  5,
  '2023-11-20 00:00:00+00',
  NOW(), NOW(),
  '/images/emerald lake.jpg',
  'Desert,History,Photography'
),

-- Cancún
(
  1,
  (SELECT id FROM places
   WHERE name = 'Cancún - Hotel Zone'
     AND country = 'Mexico'
   LIMIT 1),
  'Morning swim in turquoise water',
  'Almost empty beach at sunrise, perfect water and soft waves.',
  4,
  '2024-07-12 00:00:00+00',
  NOW(), NOW(),
  '/images/waterfall.jpg',
  'Beach,Sunrise,Relax'
);

-- =========================================================
-- FAVORITES (Ricky marcando algunos favoritos)
-- =========================================================

-- Trips favoritos
INSERT INTO favorites (user_id, trip_id, created_at)
VALUES
  (1, (SELECT id FROM trips WHERE title = 'Tokyo night lights' LIMIT 1), NOW()),
  (1, (SELECT id FROM trips WHERE title = 'Paris classics' LIMIT 1), NOW()),
  (1, (SELECT id FROM trips WHERE title = 'Rome & the Colosseum' LIMIT 1), NOW());

-- Experiences favoritas
INSERT INTO favorites (user_id, experience_id, created_at)
VALUES
  (1, (SELECT id FROM experiences WHERE title = 'Shinjuku night view' LIMIT 1), NOW()),
  (1, (SELECT id FROM experiences WHERE title = 'Thousand torii gates walk' LIMIT 1), NOW()),
  (1, (SELECT id FROM experiences WHERE title = 'First view from Sun Gate' LIMIT 1), NOW());

COMMIT;
