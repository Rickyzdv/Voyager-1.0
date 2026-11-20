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
  '2024-02-08 00:00:00+00',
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
