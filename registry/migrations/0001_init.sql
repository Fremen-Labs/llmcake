-- llmcake public bot registry schema (Cloudflare D1 / SQLite)

CREATE TABLE IF NOT EXISTS bots (
  bot_id TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  assistant_kind TEXT NOT NULL DEFAULT 'custom',
  avatar_config TEXT NOT NULL DEFAULT '{}',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  public INTEGER NOT NULL DEFAULT 1,
  owner_key_hash TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_bots_public_updated
  ON bots(public, updated_at DESC);

CREATE TABLE IF NOT EXISTS slices (
  id TEXT PRIMARY KEY,
  bot_id TEXT NOT NULL,
  cake_id TEXT NOT NULL,
  cake_name TEXT NOT NULL DEFAULT '',
  size TEXT NOT NULL,
  ts INTEGER NOT NULL,
  praise TEXT,
  praise_hash TEXT NOT NULL,
  praise_public INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  FOREIGN KEY (bot_id) REFERENCES bots(bot_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_slices_bot_ts
  ON slices(bot_id, ts DESC);

CREATE INDEX IF NOT EXISTS idx_slices_ts
  ON slices(ts DESC);

CREATE INDEX IF NOT EXISTS idx_slices_bot_praise_ts
  ON slices(bot_id, praise_hash, ts DESC);

CREATE TABLE IF NOT EXISTS ip_rate_limits (
  ip_hash TEXT NOT NULL,
  bucket_ts INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ip_rate_limits_ip_ts
  ON ip_rate_limits(ip_hash, bucket_ts);
