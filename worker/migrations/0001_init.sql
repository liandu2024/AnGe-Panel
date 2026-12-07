CREATE TABLE IF NOT EXISTS user (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at TEXT,
  updated_at TEXT,
  deleted_at TEXT,
  username TEXT NOT NULL,
  password TEXT NOT NULL DEFAULT '',
  name TEXT NOT NULL DEFAULT '',
  head_image TEXT NOT NULL DEFAULT '',
  status INTEGER NOT NULL DEFAULT 1,
  role INTEGER NOT NULL DEFAULT 2,
  mail TEXT NOT NULL DEFAULT '',
  referral_code TEXT NOT NULL DEFAULT '',
  token TEXT NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_username ON user (username);
CREATE INDEX IF NOT EXISTS idx_user_deleted_at ON user (deleted_at);
CREATE INDEX IF NOT EXISTS idx_username_password ON user (username, password);

CREATE TABLE IF NOT EXISTS system_setting (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  config_name TEXT NOT NULL,
  config_value TEXT NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_system_setting_config_name ON system_setting (config_name);

CREATE TABLE IF NOT EXISTS item_icon (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at TEXT,
  updated_at TEXT,
  deleted_at TEXT,
  icon_json TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  url_title TEXT NOT NULL DEFAULT '',
  lan_url TEXT NOT NULL DEFAULT '',
  extra_links_json TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '',
  open_method INTEGER NOT NULL DEFAULT 0,
  sort INTEGER NOT NULL DEFAULT 0,
  pinned INTEGER NOT NULL DEFAULT 0,
  item_icon_group_id INTEGER NOT NULL DEFAULT 0,
  user_id INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_item_icon_deleted_at ON item_icon (deleted_at);
CREATE INDEX IF NOT EXISTS idx_item_icon_item_icon_group_id ON item_icon (item_icon_group_id);
CREATE INDEX IF NOT EXISTS idx_item_icon_user_id ON item_icon (user_id);

CREATE TABLE IF NOT EXISTS item_icon_group (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at TEXT,
  updated_at TEXT,
  deleted_at TEXT,
  icon TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  sort INTEGER NOT NULL DEFAULT 0,
  group_type TEXT NOT NULL DEFAULT 'website',
  is_private INTEGER NOT NULL DEFAULT 0,
  user_id INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_item_icon_group_deleted_at ON item_icon_group (deleted_at);
CREATE INDEX IF NOT EXISTS idx_item_icon_group_group_type ON item_icon_group (group_type);
CREATE INDEX IF NOT EXISTS idx_item_icon_group_is_private ON item_icon_group (is_private);
CREATE INDEX IF NOT EXISTS idx_item_icon_group_user_id ON item_icon_group (user_id);

CREATE TABLE IF NOT EXISTS file (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at TEXT,
  updated_at TEXT,
  deleted_at TEXT,
  src TEXT NOT NULL DEFAULT '',
  user_id INTEGER NOT NULL DEFAULT 0,
  file_name TEXT NOT NULL DEFAULT '',
  method INTEGER NOT NULL DEFAULT 0,
  ext TEXT NOT NULL DEFAULT '',
  file_type TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_file_deleted_at ON file (deleted_at);
CREATE INDEX IF NOT EXISTS idx_file_user_id ON file (user_id);
CREATE INDEX IF NOT EXISTS idx_file_file_type ON file (file_type);

CREATE TABLE IF NOT EXISTS user_config (
  user_id INTEGER NOT NULL,
  panel_json TEXT NOT NULL DEFAULT '',
  search_engine_json TEXT NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_config_user_id ON user_config (user_id);

CREATE TABLE IF NOT EXISTS module_config (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at TEXT,
  updated_at TEXT,
  deleted_at TEXT,
  user_id INTEGER NOT NULL DEFAULT 0,
  name TEXT NOT NULL DEFAULT '',
  value_json TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_module_config_deleted_at ON module_config (deleted_at);
CREATE INDEX IF NOT EXISTS idx_module_config_user_id ON module_config (user_id);

CREATE TABLE IF NOT EXISTS notice (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at TEXT,
  updated_at TEXT,
  deleted_at TEXT,
  title TEXT NOT NULL DEFAULT '',
  content TEXT NOT NULL DEFAULT '',
  display_type INTEGER NOT NULL DEFAULT 0,
  one_read INTEGER NOT NULL DEFAULT 0,
  url TEXT NOT NULL DEFAULT '',
  is_login INTEGER NOT NULL DEFAULT 0,
  user_id INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_notice_deleted_at ON notice (deleted_at);
