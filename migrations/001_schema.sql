-- =============================================================================
-- KRU MVP schema (MySQL 8.0+ / 9.x, InnoDB, utf8mb4)
-- Conventions:
--   * BIGINT UNSIGNED surrogate keys everywhere
--   * DATETIME(3) for event-like rows (messages, notifications), DATETIME elsewhere
--   * ENUMs for small closed vocabularies; lookup tables for open ones (skills etc.)
--   * Every FK indexed; composite uniques enforce business invariants
-- =============================================================================

SET NAMES utf8mb4;
SET sql_mode = 'STRICT_TRANS_TABLES,NO_ENGINE_SUBSTITUTION,ERROR_FOR_DIVISION_BY_ZERO';

-- ---------------------------------------------------------------------------
-- IDENTITY & AUTH
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS users (
  id                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  email             VARCHAR(255)    NOT NULL,
  password_hash     VARCHAR(255)    NULL COMMENT 'NULL for OAuth-only accounts',
  full_name         VARCHAR(120)    NOT NULL,
  phone             VARCHAR(20)     NULL,
  avatar_url        VARCHAR(512)    NULL,
  email_verified_at DATETIME        NULL,
  status            ENUM('active','suspended','deleted') NOT NULL DEFAULT 'active',
  is_flagged        TINYINT(1)      NOT NULL DEFAULT 0 COMMENT 'set by report threshold; hidden from decks',
  is_pro            TINYINT(1)      NOT NULL DEFAULT 0,
  last_active_at    DATETIME        NULL,
  created_at        DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_users_email (email),
  KEY idx_users_status_flagged (status, is_flagged),
  KEY idx_users_last_active (last_active_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS oauth_accounts (
  id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id          BIGINT UNSIGNED NOT NULL,
  provider         ENUM('google','github') NOT NULL,
  provider_user_id VARCHAR(191)    NOT NULL,
  email            VARCHAR(255)    NULL,
  created_at       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_oauth_provider_uid (provider, provider_user_id),
  KEY idx_oauth_user (user_id),
  CONSTRAINT fk_oauth_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS refresh_tokens (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id    BIGINT UNSIGNED NOT NULL,
  token_hash CHAR(64)        NOT NULL COMMENT 'sha256 hex of the opaque token',
  user_agent VARCHAR(255)    NULL,
  ip_address VARCHAR(45)     NULL,
  expires_at DATETIME        NOT NULL,
  revoked_at DATETIME        NULL,
  created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_refresh_token_hash (token_hash),
  KEY idx_refresh_user (user_id),
  KEY idx_refresh_expires (expires_at),
  CONSTRAINT fk_refresh_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS password_reset_tokens (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id    BIGINT UNSIGNED NOT NULL,
  token_hash CHAR(64)        NOT NULL,
  expires_at DATETIME        NOT NULL,
  used_at    DATETIME        NULL,
  created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_reset_token_hash (token_hash),
  KEY idx_reset_user (user_id),
  CONSTRAINT fk_reset_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- PROFILE & LOOKUPS
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS profiles (
  user_id          BIGINT UNSIGNED NOT NULL,
  headline         VARCHAR(160)    NULL,
  bio              TEXT            NULL,
  experience_level ENUM('beginner','intermediate','advanced','expert') NOT NULL DEFAULT 'beginner',
  location_city    VARCHAR(100)    NULL,
  location_country VARCHAR(100)    NULL,
  is_remote_ok     TINYINT(1)      NOT NULL DEFAULT 1,
  availability     ENUM('available','busy','unavailable') NOT NULL DEFAULT 'available',
  looking_for      ENUM('project','hackathon','both') NOT NULL DEFAULT 'both' COMMENT 'discovery mode(s) the user opts into',
  project_intent   ENUM('want_project','have_project','both') NOT NULL DEFAULT 'want_project',
  resume_url       VARCHAR(512)    NULL,
  portfolio_url    VARCHAR(512)    NULL,
  github_url       VARCHAR(512)    NULL,
  linkedin_url     VARCHAR(512)    NULL,
  is_complete      TINYINT(1)      NOT NULL DEFAULT 0 COMMENT 'minimum fields present; required to appear in decks',
  completed_at     DATETIME        NULL,
  created_at       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (user_id),
  KEY idx_profiles_discovery (is_complete, looking_for, project_intent, availability),
  KEY idx_profiles_location (location_country, location_city),
  KEY idx_profiles_experience (experience_level),
  CONSTRAINT fk_profiles_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS skills (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name       VARCHAR(80)     NOT NULL,
  slug       VARCHAR(80)     NOT NULL,
  category   VARCHAR(60)     NULL COMMENT 'frontend, backend, ai, design, ...',
  created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_skills_slug (slug),
  KEY idx_skills_category (category)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS user_skills (
  user_id     BIGINT UNSIGNED NOT NULL,
  skill_id    BIGINT UNSIGNED NOT NULL,
  proficiency ENUM('learning','comfortable','strong','expert') NOT NULL DEFAULT 'comfortable',
  PRIMARY KEY (user_id, skill_id),
  KEY idx_user_skills_skill (skill_id, user_id),
  CONSTRAINT fk_user_skills_user  FOREIGN KEY (user_id)  REFERENCES users(id)  ON DELETE CASCADE,
  CONSTRAINT fk_user_skills_skill FOREIGN KEY (skill_id) REFERENCES skills(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS roles (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name       VARCHAR(80)     NOT NULL,
  slug       VARCHAR(80)     NOT NULL,
  created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_roles_slug (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS user_roles (
  user_id BIGINT UNSIGNED NOT NULL,
  role_id BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (user_id, role_id),
  KEY idx_user_roles_role (role_id, user_id),
  CONSTRAINT fk_user_roles_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_user_roles_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS interests (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name       VARCHAR(80)     NOT NULL,
  slug       VARCHAR(80)     NOT NULL,
  created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_interests_slug (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS user_interests (
  user_id     BIGINT UNSIGNED NOT NULL,
  interest_id BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (user_id, interest_id),
  KEY idx_user_interests_interest (interest_id, user_id),
  CONSTRAINT fk_user_interests_user     FOREIGN KEY (user_id)     REFERENCES users(id)     ON DELETE CASCADE,
  CONSTRAINT fk_user_interests_interest FOREIGN KEY (interest_id) REFERENCES interests(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- HACKATHONS & PROJECTS (discovery contexts)
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS hackathons (
  id                    BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name                  VARCHAR(160)    NOT NULL,
  slug                  VARCHAR(160)    NOT NULL,
  description           TEXT            NULL,
  organizer             VARCHAR(160)    NULL,
  website_url           VARCHAR(512)    NULL,
  location              VARCHAR(160)    NULL,
  is_online             TINYINT(1)      NOT NULL DEFAULT 1,
  starts_at             DATETIME        NOT NULL,
  ends_at               DATETIME        NOT NULL,
  registration_deadline DATETIME        NULL,
  max_team_size         TINYINT UNSIGNED NOT NULL DEFAULT 4,
  status                ENUM('upcoming','ongoing','completed','cancelled') NOT NULL DEFAULT 'upcoming',
  created_by            BIGINT UNSIGNED NULL,
  created_at            DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at            DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_hackathons_slug (slug),
  KEY idx_hackathons_status_start (status, starts_at),
  KEY idx_hackathons_created_by (created_by),
  CONSTRAINT fk_hackathons_creator FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
  CONSTRAINT chk_hackathon_dates CHECK (ends_at >= starts_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS hackathon_participants (
  id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  hackathon_id     BIGINT UNSIGNED NOT NULL,
  user_id          BIGINT UNSIGNED NOT NULL,
  looking_for_team TINYINT(1)      NOT NULL DEFAULT 1,
  note             VARCHAR(500)    NULL COMMENT 'what I bring / what I am looking for',
  team_id          BIGINT UNSIGNED NULL,
  joined_at        DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_hackathon_user (hackathon_id, user_id),
  KEY idx_hp_user (user_id),
  KEY idx_hp_hackathon_looking (hackathon_id, looking_for_team),
  KEY idx_hp_team (team_id),
  CONSTRAINT fk_hp_hackathon FOREIGN KEY (hackathon_id) REFERENCES hackathons(id) ON DELETE CASCADE,
  CONSTRAINT fk_hp_user      FOREIGN KEY (user_id)      REFERENCES users(id)      ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS projects (
  id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  owner_id         BIGINT UNSIGNED NOT NULL,
  title            VARCHAR(160)    NOT NULL,
  description      TEXT            NULL,
  stage            ENUM('idea','prototype','mvp','launched') NOT NULL DEFAULT 'idea',
  commitment       ENUM('casual','part_time','full_time') NOT NULL DEFAULT 'part_time',
  status           ENUM('open','closed','completed') NOT NULL DEFAULT 'open',
  team_size_target TINYINT UNSIGNED NOT NULL DEFAULT 3,
  created_at       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_projects_owner (owner_id),
  KEY idx_projects_status_created (status, created_at),
  CONSTRAINT fk_projects_owner FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS project_interests (
  project_id  BIGINT UNSIGNED NOT NULL,
  interest_id BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (project_id, interest_id),
  KEY idx_project_interests_interest (interest_id),
  CONSTRAINT fk_pi_project  FOREIGN KEY (project_id)  REFERENCES projects(id)  ON DELETE CASCADE,
  CONSTRAINT fk_pi_interest FOREIGN KEY (interest_id) REFERENCES interests(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS project_roles_needed (
  project_id BIGINT UNSIGNED NOT NULL,
  role_id    BIGINT UNSIGNED NOT NULL,
  headcount  TINYINT UNSIGNED NOT NULL DEFAULT 1,
  PRIMARY KEY (project_id, role_id),
  KEY idx_prn_role (role_id),
  CONSTRAINT fk_prn_project FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
  CONSTRAINT fk_prn_role    FOREIGN KEY (role_id)    REFERENCES roles(id)    ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- SWIPES, MATCHES, COMMITMENTS
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS swipes (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  swiper_id    BIGINT UNSIGNED NOT NULL,
  target_id    BIGINT UNSIGNED NOT NULL,
  mode         ENUM('project','hackathon') NOT NULL,
  context_type ENUM('general','project','hackathon') NOT NULL DEFAULT 'general',
  context_id   BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT 'project_id / hackathon_id; 0 for general',
  action       ENUM('like','skip','super_like') NOT NULL,
  note         VARCHAR(500)    NULL COMMENT 'pitch note attached to a like',
  created_at   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_swipe (swiper_id, target_id, mode, context_type, context_id),
  KEY idx_swipes_incoming (target_id, action, created_at),
  KEY idx_swipes_reciprocal (target_id, swiper_id, mode, action),
  CONSTRAINT fk_swipes_swiper FOREIGN KEY (swiper_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_swipes_target FOREIGN KEY (target_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT chk_swipe_not_self CHECK (swiper_id <> target_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS matches (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_a_id           BIGINT UNSIGNED NOT NULL COMMENT 'always the smaller user id',
  user_b_id           BIGINT UNSIGNED NOT NULL COMMENT 'always the larger user id',
  mode                ENUM('project','hackathon') NOT NULL,
  context_type        ENUM('general','project','hackathon') NOT NULL DEFAULT 'general',
  context_id          BIGINT UNSIGNED NOT NULL DEFAULT 0,
  compatibility_score DECIMAL(5,2)    NOT NULL DEFAULT 0.00,
  status              ENUM('active','unmatched','committed') NOT NULL DEFAULT 'active',
  conversation_id     BIGINT UNSIGNED NULL,
  unmatched_by        BIGINT UNSIGNED NULL,
  created_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at          DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_match_pair (user_a_id, user_b_id, mode, context_type, context_id),
  KEY idx_matches_user_b (user_b_id, status),
  KEY idx_matches_user_a (user_a_id, status),
  KEY idx_matches_conversation (conversation_id),
  CONSTRAINT fk_matches_user_a FOREIGN KEY (user_a_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_matches_user_b FOREIGN KEY (user_b_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT chk_match_order CHECK (user_a_id < user_b_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS commitments (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id      BIGINT UNSIGNED NOT NULL,
  match_id     BIGINT UNSIGNED NULL,
  type         ENUM('project','hackathon') NOT NULL,
  project_id   BIGINT UNSIGNED NULL,
  hackathon_id BIGINT UNSIGNED NULL,
  status       ENUM('committed','declined','completed') NOT NULL DEFAULT 'committed',
  starts_at    DATETIME        NULL,
  ends_at      DATETIME        NULL COMMENT 'shown as unavailability window on profile',
  created_at   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_commitment_user_match (user_id, match_id),
  KEY idx_commitments_user_status (user_id, status),
  KEY idx_commitments_project (project_id),
  KEY idx_commitments_hackathon (hackathon_id),
  CONSTRAINT fk_commitments_user      FOREIGN KEY (user_id)      REFERENCES users(id)      ON DELETE CASCADE,
  CONSTRAINT fk_commitments_match     FOREIGN KEY (match_id)     REFERENCES matches(id)    ON DELETE SET NULL,
  CONSTRAINT fk_commitments_project   FOREIGN KEY (project_id)   REFERENCES projects(id)   ON DELETE SET NULL,
  CONSTRAINT fk_commitments_hackathon FOREIGN KEY (hackathon_id) REFERENCES hackathons(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- CHAT (1:1, group, team workspace) — same pipeline, different participant count
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS conversations (
  id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  type            ENUM('direct','group','team') NOT NULL DEFAULT 'direct',
  title           VARCHAR(160)    NULL COMMENT 'group/team name; NULL for direct',
  created_by      BIGINT UNSIGNED NULL,
  last_message_at DATETIME(3)     NULL,
  created_at      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_conversations_type (type),
  KEY idx_conversations_last_msg (last_message_at),
  CONSTRAINT fk_conversations_creator FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- FK from matches -> conversations added after conversations exists
ALTER TABLE matches
  ADD CONSTRAINT fk_matches_conversation FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE SET NULL;

CREATE TABLE IF NOT EXISTS conversation_participants (
  id                   BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  conversation_id      BIGINT UNSIGNED NOT NULL,
  user_id              BIGINT UNSIGNED NOT NULL,
  role                 ENUM('owner','admin','member') NOT NULL DEFAULT 'member',
  status               ENUM('pending','active','declined','left') NOT NULL DEFAULT 'active' COMMENT 'pending = invited to group, awaiting approval',
  invited_by           BIGINT UNSIGNED NULL,
  last_read_message_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
  muted                TINYINT(1)      NOT NULL DEFAULT 0,
  joined_at            DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at           DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_participant (conversation_id, user_id),
  KEY idx_participants_user_status (user_id, status),
  CONSTRAINT fk_cp_conversation FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE CASCADE,
  CONSTRAINT fk_cp_user         FOREIGN KEY (user_id)         REFERENCES users(id)         ON DELETE CASCADE,
  CONSTRAINT fk_cp_inviter      FOREIGN KEY (invited_by)      REFERENCES users(id)         ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS messages (
  id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  conversation_id BIGINT UNSIGNED NOT NULL,
  sender_id       BIGINT UNSIGNED NULL COMMENT 'NULL for system messages',
  type            ENUM('text','system','pitch_prompt') NOT NULL DEFAULT 'text',
  body            TEXT            NOT NULL,
  created_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_messages_conversation_id (conversation_id, id),
  KEY idx_messages_sender (sender_id),
  CONSTRAINT fk_messages_conversation FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE CASCADE,
  CONSTRAINT fk_messages_sender       FOREIGN KEY (sender_id)       REFERENCES users(id)         ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- TEAMS & WORKSPACE (kanban)
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS teams (
  id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  name            VARCHAR(120)    NOT NULL,
  description     TEXT            NULL,
  project_id      BIGINT UNSIGNED NULL,
  hackathon_id    BIGINT UNSIGNED NULL,
  conversation_id BIGINT UNSIGNED NULL COMMENT 'team group chat',
  created_by      BIGINT UNSIGNED NOT NULL,
  status          ENUM('forming','active','completed','disbanded') NOT NULL DEFAULT 'forming',
  created_at      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_teams_project (project_id),
  KEY idx_teams_hackathon (hackathon_id),
  KEY idx_teams_creator (created_by),
  KEY idx_teams_conversation (conversation_id),
  CONSTRAINT fk_teams_project      FOREIGN KEY (project_id)      REFERENCES projects(id)      ON DELETE SET NULL,
  CONSTRAINT fk_teams_hackathon    FOREIGN KEY (hackathon_id)    REFERENCES hackathons(id)    ON DELETE SET NULL,
  CONSTRAINT fk_teams_conversation FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE SET NULL,
  CONSTRAINT fk_teams_creator      FOREIGN KEY (created_by)      REFERENCES users(id)         ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE hackathon_participants
  ADD CONSTRAINT fk_hp_team FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE SET NULL;

CREATE TABLE IF NOT EXISTS team_members (
  team_id    BIGINT UNSIGNED NOT NULL,
  user_id    BIGINT UNSIGNED NOT NULL,
  role       ENUM('lead','member') NOT NULL DEFAULT 'member',
  status     ENUM('invited','active','declined','left') NOT NULL DEFAULT 'invited',
  invited_by BIGINT UNSIGNED NULL,
  joined_at  DATETIME        NULL,
  created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (team_id, user_id),
  KEY idx_team_members_user_status (user_id, status),
  CONSTRAINT fk_tm_team    FOREIGN KEY (team_id)    REFERENCES teams(id) ON DELETE CASCADE,
  CONSTRAINT fk_tm_user    FOREIGN KEY (user_id)    REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_tm_inviter FOREIGN KEY (invited_by) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS workspaces (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  team_id     BIGINT UNSIGNED NOT NULL,
  name        VARCHAR(120)    NOT NULL,
  description TEXT            NULL,
  created_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_workspace_team (team_id),
  CONSTRAINT fk_workspaces_team FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS boards (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  workspace_id BIGINT UNSIGNED NOT NULL,
  name         VARCHAR(120)    NOT NULL,
  position     INT             NOT NULL DEFAULT 0,
  created_at   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_boards_workspace_pos (workspace_id, position),
  CONSTRAINT fk_boards_workspace FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS board_columns (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  board_id   BIGINT UNSIGNED NOT NULL,
  name       VARCHAR(80)     NOT NULL,
  position   INT             NOT NULL DEFAULT 0,
  created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_columns_board_pos (board_id, position),
  CONSTRAINT fk_columns_board FOREIGN KEY (board_id) REFERENCES boards(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS cards (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  board_id    BIGINT UNSIGNED NOT NULL,
  column_id   BIGINT UNSIGNED NOT NULL,
  title       VARCHAR(200)    NOT NULL,
  description TEXT            NULL,
  assignee_id BIGINT UNSIGNED NULL,
  priority    ENUM('low','medium','high','urgent') NOT NULL DEFAULT 'medium',
  due_date    DATE            NULL,
  position    INT             NOT NULL DEFAULT 0,
  created_by  BIGINT UNSIGNED NULL,
  created_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_cards_column_pos (column_id, position),
  KEY idx_cards_board (board_id),
  KEY idx_cards_assignee (assignee_id),
  KEY idx_cards_due (due_date),
  CONSTRAINT fk_cards_board    FOREIGN KEY (board_id)    REFERENCES boards(id)        ON DELETE CASCADE,
  CONSTRAINT fk_cards_column   FOREIGN KEY (column_id)   REFERENCES board_columns(id) ON DELETE CASCADE,
  CONSTRAINT fk_cards_assignee FOREIGN KEY (assignee_id) REFERENCES users(id)         ON DELETE SET NULL,
  CONSTRAINT fk_cards_creator  FOREIGN KEY (created_by)  REFERENCES users(id)         ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- TRUST & SAFETY
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS reports (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  reporter_id    BIGINT UNSIGNED NOT NULL,
  target_user_id BIGINT UNSIGNED NOT NULL,
  reason         ENUM('fake_profile','spam','harassment','inappropriate','scam','other') NOT NULL,
  details        VARCHAR(1000)   NULL,
  status         ENUM('open','reviewed','dismissed','actioned') NOT NULL DEFAULT 'open',
  reviewed_at    DATETIME        NULL,
  created_at     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_report_pair (reporter_id, target_user_id),
  KEY idx_reports_target_status (target_user_id, status),
  CONSTRAINT fk_reports_reporter FOREIGN KEY (reporter_id)    REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_reports_target   FOREIGN KEY (target_user_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT chk_report_not_self CHECK (reporter_id <> target_user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS blocks (
  blocker_id BIGINT UNSIGNED NOT NULL,
  blocked_id BIGINT UNSIGNED NOT NULL,
  created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (blocker_id, blocked_id),
  KEY idx_blocks_blocked (blocked_id),
  CONSTRAINT fk_blocks_blocker FOREIGN KEY (blocker_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_blocks_blocked FOREIGN KEY (blocked_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT chk_block_not_self CHECK (blocker_id <> blocked_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ---------------------------------------------------------------------------
-- NOTIFICATIONS (in-app inbox; outbound push/email handled by worker)
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS notifications (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id    BIGINT UNSIGNED NOT NULL,
  type       VARCHAR(60)     NOT NULL COMMENT 'match.created, swipe.liked, message.sent, group.invited, ...',
  title      VARCHAR(160)    NOT NULL,
  body       VARCHAR(500)    NULL,
  data       JSON            NULL COMMENT 'ids needed to deep-link (match_id, conversation_id, ...)',
  is_read    TINYINT(1)      NOT NULL DEFAULT 0,
  read_at    DATETIME        NULL,
  created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_notifications_user_read_created (user_id, is_read, created_at),
  CONSTRAINT fk_notifications_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
