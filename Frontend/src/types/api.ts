export type Mode = "project" | "hackathon";
export type SwipeAction = "like" | "skip" | "super_like";

export type Envelope<T, M = unknown> = {
  success: boolean;
  data?: T;
  meta?: M;
  error?: { code: string; message: string; details?: unknown };
};

export type Pagination = { limit: number; offset: number };

export type UserPublic = {
  id: number;
  email: string;
  full_name: string;
  phone?: string;
  avatar_url?: string;
  email_verified: boolean;
  is_pro: boolean;
  has_password: boolean;
  created_at: string;
};

export type TokenPair = {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_at: string;
};

export type AuthResponse = {
  user: UserPublic;
  tokens: TokenPair;
  is_new_user: boolean;
};

export type CatalogItem = {
  id: number;
  name: string;
  slug: string;
  category?: string;
};

export type SkillTag = { id: number; name: string; proficiency: string };
export type Tag = { id: number; name: string };

export type CommitmentSummary = {
  type: string;
  title: string;
  starts_at?: string;
  ends_at?: string;
};

export type HackathonTag = {
  id: number;
  name: string;
  starts_at: string;
  ends_at: string;
};

export type ProfileCard = {
  user_id: number;
  full_name: string;
  avatar_url?: string;
  headline?: string;
  bio?: string;
  experience_level: string;
  location_city?: string;
  location_country?: string;
  is_remote_ok: boolean;
  availability: string;
  looking_for: string;
  project_intent: string;
  resume_url?: string;
  has_resume?: boolean;
  portfolio_url?: string;
  github_url?: string;
  linkedin_url?: string;
  is_pro: boolean;
  last_active_at?: string;
  skills: SkillTag[];
  roles: Tag[];
  interests: Tag[];
  hackathons: HackathonTag[];
  commitments: CommitmentSummary[];
};

export type ProfileMe = ProfileCard & {
  email: string;
  phone?: string;
  is_complete: boolean;
  stats: {
    hackathons_joined: number;
    projects_committed: number;
    matches_total: number;
    teams_formed: number;
  };
};

export type ProfileUpdate = {
  full_name?: string;
  phone?: string;
  headline?: string;
  bio?: string;
  experience_level?: "beginner" | "intermediate" | "advanced" | "expert";
  location_city?: string;
  location_country?: string;
  is_remote_ok?: boolean;
  availability?: "available" | "busy" | "unavailable";
  looking_for?: "project" | "hackathon" | "both";
  project_intent?: "want_project" | "have_project" | "both";
  portfolio_url?: string;
  github_url?: string;
  linkedin_url?: string;
  skills?: { skill_id: number; proficiency?: string }[];
  role_ids?: number[];
  interest_ids?: number[];
};

export type ScoreBreakdown = {
  skill_fit: number;
  interest_overlap: number;
  role_fit: number;
  experience: number;
  location: number;
  availability: number;
  shared_context: number;
  activity: number;
};

export type DeckCard = ProfileCard & {
  compatibility_score: number;
  score_breakdown: ScoreBreakdown;
};

export type DeckResponse = {
  mode: Mode;
  hackathon_id?: number;
  project_id?: number;
  cards: DeckCard[];
  remaining: number;
  from_cache: boolean;
};

export type DeckFilters = {
  skill_ids?: number[];
  role_ids?: number[];
  interest_ids?: number[];
  experience?: string[];
  city?: string;
  country?: string;
  remote_only?: boolean;
  project_intent?: string;
};

export type Quota = {
  likes_used: number;
  likes_limit: number;
  super_likes_used: number;
  super_likes_limit: number;
  likes_reset_at: string;
};

export type MatchView = {
  id: number;
  mode: string;
  context_type: string;
  context_id?: number;
  compatibility_score: number;
  status: string;
  conversation_id?: number;
  my_commitment?: string;
  their_commitment?: string;
  created_at: string;
  other: ProfileCard;
};

export type SwipeResult = {
  swipe_id: number;
  action: SwipeAction;
  matched: boolean;
  match?: MatchView;
  quota: Quota;
};

export type IncomingRequest = {
  swipe_id: number;
  action: SwipeAction;
  mode: string;
  context_type: string;
  context_id?: number;
  note?: string;
  created_at: string;
  from: ProfileCard;
  compatibility_score: number;
  score_breakdown: ScoreBreakdown;
};

export type Hackathon = {
  id: number;
  name: string;
  slug: string;
  description?: string;
  organizer?: string;
  website_url?: string;
  location?: string;
  is_online: boolean;
  starts_at: string;
  ends_at: string;
  registration_deadline?: string;
  max_team_size: number;
  status: string;
  participant_count: number;
  joined: boolean;
  registration_open: boolean;
  created_at: string;
};

export type HackathonParticipant = {
  user_id: number;
  full_name: string;
  avatar_url?: string;
  looking_for_team: boolean;
  note?: string;
  team_id?: number;
  joined_at: string;
};

export type RoleNeeded = { id: number; name: string; headcount: number };

export type Project = {
  id: number;
  owner_id: number;
  owner_name: string;
  owner_avatar_url?: string;
  title: string;
  description?: string;
  stage: string;
  commitment: string;
  status: string;
  team_size_target: number;
  interests: Tag[];
  roles_needed: RoleNeeded[];
  created_at: string;
  updated_at: string;
};

export type ChatParticipant = {
  user_id: number;
  full_name: string;
  avatar_url?: string;
  role: string;
  status: string;
  joined_at: string;
};

export type ChatMessage = {
  id: number;
  conversation_id: number;
  sender_id?: number;
  sender_name?: string;
  type: string;
  body: string;
  created_at: string;
};

export type Conversation = {
  id: number;
  type: string;
  title?: string;
  my_status: string;
  my_role: string;
  unread_count: number;
  last_message?: ChatMessage;
  last_message_at?: string;
  participants: ChatParticipant[];
  match_id?: number;
  match_mode?: string;
  match_context?: string;
  team_id?: number;
  created_at: string;
};

export type TeamMember = {
  user_id: number;
  full_name: string;
  avatar_url?: string;
  role: string;
  status: string;
  joined_at?: string;
};

export type Team = {
  id: number;
  name: string;
  description?: string;
  project_id?: number;
  hackathon_id?: number;
  conversation_id?: number;
  workspace_id?: number;
  created_by: number;
  status: string;
  my_status?: string;
  my_role?: string;
  members: TeamMember[];
  created_at: string;
};

export type KanbanCard = {
  id: number;
  board_id: number;
  column_id: number;
  title: string;
  description?: string;
  assignee_id?: number;
  priority: string;
  due_date?: string;
  position: number;
  created_at: string;
  updated_at: string;
};

export type KanbanColumn = {
  id: number;
  board_id: number;
  name: string;
  position: number;
  cards: KanbanCard[];
};

export type KanbanBoard = {
  id: number;
  workspace_id: number;
  name: string;
  position: number;
  columns: KanbanColumn[];
};

export type WorkspaceView = {
  id: number;
  team_id: number;
  name: string;
  description?: string;
  boards: KanbanBoard[];
};

export type AppNotification = {
  id: number;
  type: string;
  title: string;
  body?: string;
  data?: unknown;
  is_read: boolean;
  read_at?: string;
  created_at: string;
};

export type BlockedUser = {
  user_id: number;
  full_name: string;
  avatar_url?: string;
  blocked_at: string;
};

export type WsEvent = {
  type: "connected" | "message" | "typing" | "read" | "error" | "pong" | "notification";
  conversation_id?: number;
  message?: ChatMessage;
  user_id?: number;
  last_message_id?: number;
  error?: string;
  payload?: unknown;
};
