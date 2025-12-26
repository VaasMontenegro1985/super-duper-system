CREATE INDEX IF NOT EXISTS idx_systems_user_id ON public.systems(user_id);
CREATE INDEX IF NOT EXISTS idx_alters_system_id ON public.alters(system_id);
CREATE INDEX IF NOT EXISTS idx_front_history_alter_id_entered_at ON public.front_history(alter_id, entered_at DESC);
CREATE INDEX IF NOT EXISTS idx_tags_system_id_name ON public.tags(system_id, name);
CREATE INDEX IF NOT EXISTS idx_alter_tags_tag_id ON public.alter_tags(tag_id);
CREATE INDEX IF NOT EXISTS idx_settings_system_id_key ON public.settings(system_id, key);
