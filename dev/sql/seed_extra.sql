-- ============================
-- EXTRA SEED DATA PARA VOYAGER
-- ============================

-- 1) USUARIOS ADICIONALES
-- Nota: las contraseñas de estos usuarios NO están hasheadas,
-- solo son para mostrar datos en el front, no para login.
INSERT INTO users (name, email, password, created_at, updated_at) VALUES
('Ana López',    'ana@example.com',    'demo123', NOW(), NOW()),
('Carlos Pérez', 'carlos@example.com', 'demo123', NOW(), NOW()),
('Lucía García', 'lucia@example.com',  'demo123', NOW(), NOW());


-- 2) LUGARES ADICIONALES
-- Tokio (id=1) y Kyoto (id=2) ya existen. Agregamos otros.

INSERT INTO places (name, country, city, description, latitude, longitude, created_at, updated_at) VALUES
('Osaka',   'Japan', 'Osaka',   'Ciudad portuaria moderna con mucha vida nocturna.',        34.6937, 135.5023, NOW(), NOW()),
('Nara',    'Japan', 'Nara',    'Famosa por sus templos antiguos y ciervos en libertad.',   34.6851, 135.8048, NOW(), NOW()),
('Hiroshima','Japan','Hiroshima','Ciudad conmemorada por la paz y el Parque Memorial.',     34.3853, 132.4553, NOW(), NOW()),
('Sapporo', 'Japan', 'Sapporo', 'Conocida por su nieve, cerveza y festival de invierno.',   43.0618, 141.3545, NOW(), NOW());


-- 3) EXPERIENCES (relacionadas a usuarios y lugares)
-- Usamos subqueries para obtener los IDs reales.

INSERT INTO experiences (user_id, place_id, title, content, rating, visit_date, created_at, updated_at)
VALUES
(
  (SELECT id FROM users WHERE email = 'ricky@example.com'),
  (SELECT id FROM places WHERE name = 'Tokio'),
  'Primera vez en Shibuya Crossing',
  'Caminar por Shibuya de noche, con todas las pantallas gigantes y la gente cruzando, fue una locura increíble.',
  5,
  '2024-03-15 18:30:00+00',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'ana@example.com'),
  (SELECT id FROM places WHERE name = 'Kyoto'),
  'Templos y hojas de otoño en Kyoto',
  'Visitamos Kiyomizudera y varios templos. Los colores de los árboles en otoño eran espectaculares.',
  5,
  '2023-11-10 10:00:00+00',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'carlos@example.com'),
  (SELECT id FROM places WHERE name = 'Osaka'),
  'Takoyaki en las calles de Dotonbori',
  'Probé el mejor takoyaki de mi vida mientras caminábamos por Dotonbori lleno de luces y anuncios.',
  4,
  '2024-04-02 20:15:00+00',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'lucia@example.com'),
  (SELECT id FROM places WHERE name = 'Nara'),
  'Ciervos en Nara Park',
  'Al principio daban miedo, pero al final fue muy divertido darles galletas a los ciervos en el parque.',
  5,
  '2023-12-01 11:00:00+00',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'ricky@example.com'),
  (SELECT id FROM places WHERE name = 'Hiroshima'),
  'Visita al Parque Memorial de la Paz',
  'Una experiencia muy fuerte y reflexiva. El museo y la cúpula son impactantes.',
  5,
  '2024-03-20 14:00:00+00',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'ana@example.com'),
  (SELECT id FROM places WHERE name = 'Sapporo'),
  'Festival de nieve en Sapporo',
  'Las esculturas de hielo eran enormes y espectaculares, el frío valió totalmente la pena.',
  4,
  '2024-02-05 19:00:00+00',
  NOW(), NOW()
);


-- 4) TRIPS (viajes completos por Japón)

INSERT INTO trips (user_id, title, description, start_date, end_date, created_at, updated_at)
VALUES
(
  (SELECT id FROM users WHERE email = 'ricky@example.com'),
  'Ruta Japón Clásico',
  'Viaje de dos semanas visitando Tokio, Kyoto y Osaka.',
  '2025-03-10 00:00:00+00',
  '2025-03-24 00:00:00+00',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'ana@example.com'),
  'Invierno en Hokkaido',
  'Viaje centrado en Sapporo, nieve, ski y comida caliente.',
  '2024-01-25 00:00:00+00',
  '2024-02:08 00:00:00+00',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'carlos@example.com'),
  'Historia y gastronomía',
  'Recorrido por Hiroshima y Osaka probando comida local y visitando museos.',
  '2024-04-01 00:00:00+00',
  '2024-04-10 00:00:00+00',
  NOW(), NOW()
);


-- 5) MARKERS (puntos en el mapa)
INSERT INTO markers (user_id, place_id, lat, lng, note, created_at, updated_at)
VALUES
(
  (SELECT id FROM users WHERE email = 'ricky@example.com'),
  (SELECT id FROM places WHERE name = 'Kyoto'),
  34.9858,
  135.7588,
  'Punto cercano al bosque de bambú de Arashiyama.',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'ana@example.com'),
  (SELECT id FROM places WHERE name = 'Sapporo'),
  43.0620,
  141.3544,
  'Lugar donde vimos las mejores esculturas de nieve.',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'carlos@example.com'),
  (SELECT id FROM places WHERE name = 'Osaka'),
  34.6687,
  135.5010,
  'Restaurante de takoyaki recomendado por un local.',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'lucia@example.com'),
  (SELECT id FROM places WHERE name = 'Nara'),
  34.6852,
  135.8398,
  'Zona tranquila del parque con menos gente y más ciervos.',
  NOW(), NOW()
);


-- 6) COMMENTS (comentarios a experiencias concretas)
INSERT INTO comments (user_id, experience_id, content, created_at, updated_at)
VALUES
(
  (SELECT id FROM users WHERE email = 'ana@example.com'),
  (SELECT id FROM experiences WHERE title = 'Primera vez en Shibuya Crossing'),
  'Yo también me sentí abrumada la primera vez en Shibuya, es impresionante.',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'carlos@example.com'),
  (SELECT id FROM experiences WHERE title = 'Templos y hojas de otoño en Kyoto'),
  'Kyoto en otoño es de mis lugares favoritos en todo Japón.',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'ricky@example.com'),
  (SELECT id FROM experiences WHERE title = 'Ciervos en Nara Park'),
  '¿No te dieron miedo cuando empezaron a seguirte por las galletas?',
  NOW(), NOW()
),
(
  (SELECT id FROM users WHERE email = 'lucia@example.com'),
  (SELECT id FROM experiences WHERE title = 'Visita al Parque Memorial de la Paz'),
  'Totalmente de acuerdo, es una visita muy fuerte pero necesaria.',
  NOW(), NOW()
);


-- 7) FAVORITES (lugares y experiencias favoritas)
INSERT INTO favorites (user_id, place_id, experience_id, created_at)
VALUES
-- Ricky marca como favorito Tokio (place)
(
  (SELECT id FROM users WHERE email = 'ricky@example.com'),
  (SELECT id FROM places WHERE name = 'Tokio'),
  NULL,
  NOW()
),
-- Ana marca como favorito Kyoto (place)
(
  (SELECT id FROM users WHERE email = 'ana@example.com'),
  (SELECT id FROM places WHERE name = 'Kyoto'),
  NULL,
  NOW()
),
-- Carlos marca como favorita su experiencia en Osaka
(
  (SELECT id FROM users WHERE email = 'carlos@example.com'),
  NULL,
  (SELECT id FROM experiences WHERE title = 'Takoyaki en las calles de Dotonbori'),
  NOW()
),
-- Lucía marca como favorita su experiencia en Nara
(
  (SELECT id FROM users WHERE email = 'lucia@example.com'),
  NULL,
  (SELECT id FROM experiences WHERE title = 'Ciervos en Nara Park'),
  NOW()
);
