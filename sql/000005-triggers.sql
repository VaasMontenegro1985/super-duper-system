-- updated_at triggers
DROP TRIGGER IF EXISTS trg_users_updated_at ON public.users CASCADE;
CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON public.users
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS trg_systems_updated_at ON public.systems CASCADE;
CREATE TRIGGER trg_systems_updated_at
BEFORE UPDATE ON public.systems
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS trg_alters_updated_at ON public.alters CASCADE;
CREATE TRIGGER trg_alters_updated_at
BEFORE UPDATE ON public.alters
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS trg_alter_profiles_updated_at ON public.alter_profiles CASCADE;
CREATE TRIGGER trg_alter_profiles_updated_at
BEFORE UPDATE ON public.alter_profiles
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS trg_settings_updated_at ON public.settings CASCADE;
CREATE TRIGGER trg_settings_updated_at
BEFORE UPDATE ON public.settings
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS trg_tags_updated_at ON public.tags CASCADE;
CREATE TRIGGER trg_tags_updated_at
BEFORE UPDATE ON public.tags
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS trg_alter_tags_updated_at ON public.alter_tags CASCADE;
CREATE TRIGGER trg_alter_tags_updated_at
BEFORE UPDATE ON public.alter_tags
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

DROP TRIGGER IF EXISTS trg_front_history_updated_at ON public.front_history CASCADE;
CREATE TRIGGER trg_front_history_updated_at
BEFORE UPDATE ON public.front_history
FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- audit triggers
DROP TRIGGER IF EXISTS trg_users_audit ON public.users CASCADE;
CREATE TRIGGER trg_users_audit
AFTER INSERT OR UPDATE OR DELETE ON public.users
FOR EACH ROW EXECUTE FUNCTION public.audit_trigger('id');

DROP TRIGGER IF EXISTS trg_systems_audit ON public.systems CASCADE;
CREATE TRIGGER trg_systems_audit
AFTER INSERT OR UPDATE OR DELETE ON public.systems
FOR EACH ROW EXECUTE FUNCTION public.audit_trigger('id');

DROP TRIGGER IF EXISTS trg_alters_audit ON public.alters CASCADE;
CREATE TRIGGER trg_alters_audit
AFTER INSERT OR UPDATE OR DELETE ON public.alters
FOR EACH ROW EXECUTE FUNCTION public.audit_trigger('id');

DROP TRIGGER IF EXISTS trg_alter_profiles_audit ON public.alter_profiles CASCADE;
CREATE TRIGGER trg_alter_profiles_audit
AFTER INSERT OR UPDATE OR DELETE ON public.alter_profiles
FOR EACH ROW EXECUTE FUNCTION public.audit_trigger('alter_id');

DROP TRIGGER IF EXISTS trg_settings_audit ON public.settings CASCADE;
CREATE TRIGGER trg_settings_audit
AFTER INSERT OR UPDATE OR DELETE ON public.settings
FOR EACH ROW EXECUTE FUNCTION public.audit_trigger('id');

DROP TRIGGER IF EXISTS trg_tags_audit ON public.tags CASCADE;
CREATE TRIGGER trg_tags_audit
AFTER INSERT OR UPDATE OR DELETE ON public.tags
FOR EACH ROW EXECUTE FUNCTION public.audit_trigger('id');

DROP TRIGGER IF EXISTS trg_alter_tags_audit ON public.alter_tags CASCADE;
CREATE TRIGGER trg_alter_tags_audit
AFTER INSERT OR UPDATE OR DELETE ON public.alter_tags
FOR EACH ROW EXECUTE FUNCTION public.audit_trigger('alter_id', 'tag_id');

DROP TRIGGER IF EXISTS trg_front_history_audit ON public.front_history CASCADE;
CREATE TRIGGER trg_front_history_audit
AFTER INSERT OR UPDATE OR DELETE ON public.front_history
FOR EACH ROW EXECUTE FUNCTION public.audit_trigger('id');

-- aggregate functions
CREATE OR REPLACE FUNCTION public.recalc_system_total_alters(p_system_id UUID)
RETURNS void
LANGUAGE plpgsql
AS $$
BEGIN
  UPDATE public.systems s
  SET total_alters = COALESCE((
    SELECT COUNT(*) FROM public.alters a WHERE a.system_id = p_system_id
  ), 0)
  WHERE s.id = p_system_id;
END;
$$;

CREATE OR REPLACE FUNCTION public.recalc_alter_totals(p_alter_id UUID)
RETURNS void
LANGUAGE plpgsql
AS $$
BEGIN
  UPDATE public.alters a
  SET
    total_sessions = COALESCE((
      SELECT COUNT(*) FROM public.front_history fh WHERE fh.alter_id = p_alter_id
    ), 0),
    front_time_seconds = COALESCE((
      SELECT SUM(fh.duration_seconds)::bigint FROM public.front_history fh WHERE fh.alter_id = p_alter_id
    ), 0)
  WHERE a.id = p_alter_id;
END;
$$;

CREATE OR REPLACE FUNCTION public.trg_recalc_system_total_alters()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    PERFORM public.recalc_system_total_alters(NEW.system_id);
    RETURN NEW;
  ELSIF TG_OP = 'DELETE' THEN
    PERFORM public.recalc_system_total_alters(OLD.system_id);
    RETURN OLD;
  ELSE
    IF NEW.system_id IS DISTINCT FROM OLD.system_id THEN
      PERFORM public.recalc_system_total_alters(OLD.system_id);
      PERFORM public.recalc_system_total_alters(NEW.system_id);
    ELSE
      PERFORM public.recalc_system_total_alters(NEW.system_id);
    END IF;
    RETURN NEW;
  END IF;
END;
$$;

CREATE OR REPLACE FUNCTION public.trg_recalc_alter_totals()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    PERFORM public.recalc_alter_totals(NEW.alter_id);
    RETURN NEW;
  ELSIF TG_OP = 'DELETE' THEN
    PERFORM public.recalc_alter_totals(OLD.alter_id);
    RETURN OLD;
  ELSE
    IF NEW.alter_id IS DISTINCT FROM OLD.alter_id THEN
      PERFORM public.recalc_alter_totals(OLD.alter_id);
      PERFORM public.recalc_alter_totals(NEW.alter_id);
    ELSE
      PERFORM public.recalc_alter_totals(NEW.alter_id);
    END IF;
    RETURN NEW;
  END IF;
END;
$$;

DROP TRIGGER IF EXISTS trg_alters_recalc_system_total_alters ON public.alters CASCADE;
CREATE TRIGGER trg_alters_recalc_system_total_alters
AFTER INSERT OR UPDATE OR DELETE ON public.alters
FOR EACH ROW EXECUTE FUNCTION public.trg_recalc_system_total_alters();

DROP TRIGGER IF EXISTS trg_front_history_recalc_alter_totals ON public.front_history CASCADE;
CREATE TRIGGER trg_front_history_recalc_alter_totals
AFTER INSERT OR UPDATE OR DELETE ON public.front_history
FOR EACH ROW EXECUTE FUNCTION public.trg_recalc_alter_totals();

-- reporting functions
CREATE OR REPLACE FUNCTION public.fn_alter_front_time_seconds(
  p_alter_id UUID,
  p_from TIMESTAMPTZ,
  p_to TIMESTAMPTZ
)
RETURNS BIGINT
LANGUAGE sql
AS $$
  SELECT COALESCE(SUM(fh.duration_seconds), 0)::bigint
  FROM public.front_history fh
  WHERE fh.alter_id = p_alter_id
    AND fh.entered_at >= p_from
    AND fh.entered_at < p_to;
$$;

CREATE OR REPLACE FUNCTION public.fn_system_front_time_seconds(
  p_system_id UUID,
  p_from TIMESTAMPTZ,
  p_to TIMESTAMPTZ
)
RETURNS BIGINT
LANGUAGE sql
AS $$
  SELECT COALESCE(SUM(fh.duration_seconds), 0)::bigint
  FROM public.front_history fh
  JOIN public.alters a ON a.id = fh.alter_id
  WHERE a.system_id = p_system_id
    AND fh.entered_at >= p_from
    AND fh.entered_at < p_to;
$$;
