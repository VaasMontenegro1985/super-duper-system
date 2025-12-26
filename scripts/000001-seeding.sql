BEGIN;

-- clean (for repeated runs)
TRUNCATE TABLE
  public.front_history,
  public.alter_tags,
  public.alter_profiles,
  public.alters,
  public.tags,
  public.settings,
  public.systems,
  public.users
RESTART IDENTITY CASCADE;

-- one user + system
WITH u AS (
  INSERT INTO public.users (id, username, email, password_hash, is_active, last_login)
  VALUES (gen_random_uuid(), 'demo', 'demo@example.com', '$2a$10$kD1oULj0wZ6g0tYV5bY3Qe1c0qN8zQfQzWl4j7fVq8/0xxJ8q3g9W', TRUE, NULL)
  RETURNING id
)
INSERT INTO public.systems (id, user_id, display_name, description, pronouns)
SELECT gen_random_uuid(), u.id, 'Demo System', 'Seeded example system', 'they/them'
FROM u;

-- tags (10)
INSERT INTO public.tags (id, system_id, name, description, color, is_system_defined)
SELECT
  gen_random_uuid(),
  s.id,
  t.name,
  t.description,
  t.color,
  TRUE
FROM public.systems s
CROSS JOIN (VALUES
  ('host', 'Host alter', '#3b82f6'),
  ('protector', 'Protector role', '#10b981'),
  ('little', 'Little', '#f59e0b'),
  ('fictive', 'Fictive', '#8b5cf6'),
  ('caretaker', 'Caretaker', '#06b6d4'),
  ('persecutor', 'Persecutor', '#ef4444'),
  ('gatekeeper', 'Gatekeeper', '#14b8a6'),
  ('internal self helper', 'ISH', '#22c55e'),
  ('memory holder', 'Memory holder', '#a855f7'),
  ('other', 'Other', '#64748b')
) AS t(name, description, color);

-- alters (30) + profiles
WITH s AS (
  SELECT id AS system_id FROM public.systems LIMIT 1
),
nums AS (
  SELECT generate_series(1, 30) AS n
),
ins AS (
  INSERT INTO public.alters (id, system_id, name, is_host, is_active, notes)
  SELECT
    gen_random_uuid(),
    s.system_id,
    format('Alter %s', nums.n),
    (nums.n = 1),
    TRUE,
    CASE WHEN nums.n % 5 = 0 THEN 'Prefers quiet fronting' ELSE NULL END
  FROM s, nums
  RETURNING id
)
INSERT INTO public.alter_profiles (alter_id, apparent_age, role, triggers, traits, color)
SELECT
  ins.id,
  (random()*30)::int,
  CASE WHEN random() < 0.2 THEN 'protector' WHEN random() < 0.4 THEN 'caretaker' ELSE 'other' END,
  'loud noises; conflict',
  jsonb_build_object('notes', 'seeded traits', 'likes', jsonb_build_array('music','reading')),
  CASE WHEN random() < 0.5 THEN '#0ea5e9' ELSE '#f97316' END
FROM ins;

-- alter_tags (N:M)
INSERT INTO public.alter_tags (alter_id, tag_id, note)
SELECT
  a.id,
  t.id,
  NULL
FROM public.alters a
JOIN public.tags t ON t.system_id = a.system_id
WHERE (random() < 0.35);

-- settings
INSERT INTO public.settings (id, system_id, scope, key, value, is_sensitive)
SELECT
  gen_random_uuid(),
  s.id,
  'system',
  x.key,
  x.value,
  FALSE
FROM public.systems s
CROSS JOIN (VALUES
  ('timezone', '"UTC"'::jsonb),
  ('front_timer_enabled', 'true'::jsonb),
  ('privacy_mode', 'false'::jsonb),
  ('default_tag', '"other"'::jsonb),
  ('ui_theme', '"dark"'::jsonb)
) AS x(key, value);

-- front_history (6000+ transactions)
WITH a AS (
  SELECT id AS alter_id FROM public.alters
),
g AS (
  SELECT generate_series(1, 6000) AS n
),
pick AS (
  SELECT
    g.n,
    (SELECT alter_id FROM a ORDER BY random() LIMIT 1) AS alter_id,
    NOW() - (random() * interval '120 days') AS entered_at,
    (30 + (random()*7200))::int AS dur_sec
  FROM g
)
INSERT INTO public.front_history (id, alter_id, entered_at, exited_at, duration_seconds, source, note)
SELECT
  gen_random_uuid(),
  pick.alter_id,
  pick.entered_at,
  pick.entered_at + (pick.dur_sec || ' seconds')::interval,
  pick.dur_sec,
  CASE WHEN random() < 0.5 THEN 'mobile' ELSE 'web' END,
  NULL
FROM pick;

COMMIT;


