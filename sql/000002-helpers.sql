CREATE OR REPLACE FUNCTION public.set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION public.audit_trigger()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
  v_actor UUID;
  v_request_id TEXT;
  v_pk JSONB := '{}'::jsonb;
  v_changed JSONB := NULL;
  col TEXT;
BEGIN
  v_actor := NULLIF(current_setting('app.user_id', true), '')::uuid;
  v_request_id := NULLIF(current_setting('app.request_id', true), '');

  IF TG_NARGS > 0 THEN
    FOR i IN 0..TG_NARGS-1 LOOP
      col := TG_ARGV[i];
      IF (TG_OP = 'DELETE') THEN
        v_pk := v_pk || jsonb_build_object(col, to_jsonb(OLD)->col);
      ELSE
        v_pk := v_pk || jsonb_build_object(col, to_jsonb(NEW)->col);
      END IF;
    END LOOP;
  END IF;

  IF TG_OP = 'UPDATE' THEN
    SELECT jsonb_object_agg(k, jsonb_build_object('old', (to_jsonb(OLD)->k), 'new', (to_jsonb(NEW)->k)))
    INTO v_changed
    FROM (
      SELECT key AS k
      FROM jsonb_each(to_jsonb(NEW))
      WHERE (to_jsonb(OLD)->key) IS DISTINCT FROM (to_jsonb(NEW)->key)
        AND key NOT IN ('updated_at')
    ) s;
  END IF;

  INSERT INTO public.audit_log (table_name, action, record_pk, old_data, new_data, changed_fields, actor_user_id, request_id)
  VALUES (
    TG_TABLE_NAME,
    CASE TG_OP WHEN 'INSERT' THEN 'I' WHEN 'UPDATE' THEN 'U' ELSE 'D' END,
    COALESCE(v_pk, '{}'::jsonb),
    CASE WHEN TG_OP IN ('UPDATE','DELETE') THEN to_jsonb(OLD) ELSE NULL END,
    CASE WHEN TG_OP IN ('INSERT','UPDATE') THEN to_jsonb(NEW) ELSE NULL END,
    v_changed,
    v_actor,
    v_request_id
  );

  IF TG_OP = 'DELETE' THEN
    RETURN OLD;
  END IF;
  RETURN NEW;
END;
$$;
