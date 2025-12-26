CREATE TABLE IF NOT EXISTS public.audit_log (
  id BIGSERIAL PRIMARY KEY,
  table_name TEXT NOT NULL,
  action CHAR(1) NOT NULL CHECK (action IN ('I','U','D')),
  record_pk JSONB NOT NULL,
  old_data JSONB NULL,
  new_data JSONB NULL,
  changed_fields JSONB NULL,
  actor_user_id UUID NULL,
  request_id TEXT NULL,
  occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.users (
  id UUID PRIMARY KEY,
  username TEXT NOT NULL UNIQUE,
  email TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  last_login TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.systems (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL UNIQUE,
  display_name TEXT NOT NULL,
  description TEXT NULL,
  pronouns TEXT NULL,
  total_alters INTEGER NOT NULL DEFAULT 0 CHECK (total_alters >= 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_systems_user FOREIGN KEY (user_id) REFERENCES public.users(id)
    ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS public.alters (
  id UUID PRIMARY KEY,
  system_id UUID NOT NULL,
  name TEXT NOT NULL,
  is_host BOOLEAN NOT NULL DEFAULT FALSE,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  total_sessions INTEGER NOT NULL DEFAULT 0 CHECK (total_sessions >= 0),
  front_time_seconds BIGINT NOT NULL DEFAULT 0 CHECK (front_time_seconds >= 0),
  notes TEXT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_alters_system FOREIGN KEY (system_id) REFERENCES public.systems(id)
    ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT uq_alters_system_name UNIQUE (system_id, name)
);

CREATE TABLE IF NOT EXISTS public.alter_profiles (
  alter_id UUID PRIMARY KEY,
  apparent_age INTEGER NULL CHECK (apparent_age IS NULL OR apparent_age >= 0),
  role TEXT NULL,
  triggers TEXT NULL,
  traits JSONB NULL,
  color TEXT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_alter_profiles_alter FOREIGN KEY (alter_id) REFERENCES public.alters(id)
    ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS public.settings (
  id UUID PRIMARY KEY,
  system_id UUID NOT NULL,
  scope TEXT NOT NULL DEFAULT 'system' CHECK (scope IN ('system','alter')),
  key TEXT NOT NULL,
  value JSONB NOT NULL,
  is_sensitive BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_settings_system FOREIGN KEY (system_id) REFERENCES public.systems(id)
    ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT uq_settings UNIQUE (system_id, scope, key)
);

CREATE TABLE IF NOT EXISTS public.tags (
  id UUID PRIMARY KEY,
  system_id UUID NOT NULL,
  name TEXT NOT NULL,
  description TEXT NULL,
  color TEXT NULL,
  is_system_defined BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_tags_system FOREIGN KEY (system_id) REFERENCES public.systems(id)
    ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT uq_tags UNIQUE (system_id, name)
);

CREATE TABLE IF NOT EXISTS public.alter_tags (
  alter_id UUID NOT NULL,
  tag_id UUID NOT NULL,
  note TEXT NULL,
  added_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (alter_id, tag_id),
  CONSTRAINT fk_alter_tags_alter FOREIGN KEY (alter_id) REFERENCES public.alters(id)
    ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT fk_alter_tags_tag FOREIGN KEY (tag_id) REFERENCES public.tags(id)
    ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS public.front_history (
  id UUID PRIMARY KEY,
  alter_id UUID NOT NULL,
  entered_at TIMESTAMPTZ NOT NULL,
  exited_at TIMESTAMPTZ NULL,
  duration_seconds BIGINT NOT NULL DEFAULT 0 CHECK (duration_seconds >= 0),
  source TEXT NULL,
  note TEXT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_front_history_alter FOREIGN KEY (alter_id) REFERENCES public.alters(id)
    ON UPDATE CASCADE ON DELETE CASCADE,
  CONSTRAINT chk_front_history_exit CHECK (exited_at IS NULL OR exited_at >= entered_at)
);
