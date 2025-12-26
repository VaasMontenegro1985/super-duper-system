CREATE OR REPLACE VIEW public.v_alter_activity AS
SELECT
  a.id AS alter_id,
  a.system_id,
  a.name,
  a.is_host,
  a.is_active,
  a.total_sessions,
  a.front_time_seconds,
  (SELECT MAX(fh.entered_at) FROM public.front_history fh WHERE fh.alter_id = a.id) AS last_front_entered_at,
  ap.apparent_age,
  ap.role,
  ap.triggers,
  ap.traits,
  ap.color
FROM public.alters a
LEFT JOIN public.alter_profiles ap ON ap.alter_id = a.id;

CREATE OR REPLACE VIEW public.v_system_overview AS
SELECT
  s.id AS system_id,
  s.user_id,
  s.display_name,
  s.total_alters,
  (SELECT COALESCE(SUM(a.front_time_seconds), 0)::bigint FROM public.alters a WHERE a.system_id = s.id) AS total_front_time_seconds
FROM public.systems s;

CREATE OR REPLACE VIEW public.v_tag_analytics AS
SELECT
  t.id AS tag_id,
  t.system_id,
  t.name AS tag_name,
  COUNT(DISTINCT at.alter_id) AS alters_count,
  COUNT(fh.id) AS sessions_count,
  COALESCE(SUM(fh.duration_seconds), 0)::bigint AS total_front_time_seconds
FROM public.tags t
LEFT JOIN public.alter_tags at ON at.tag_id = t.id
LEFT JOIN public.front_history fh ON fh.alter_id = at.alter_id
GROUP BY t.id, t.system_id, t.name;
