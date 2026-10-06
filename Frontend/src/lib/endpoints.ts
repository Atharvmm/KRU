import { ApiError, api, del, get, patch, post, put } from "./api";
import { PROFILE_MEDIA_ENABLED } from "./config";
import { prepareAvatar } from "./media";
import { idsParam, qs } from "./format";
import type {
  AppNotification,
  AuthResponse,
  BlockedUser,
  CatalogItem,
  Conversation,
  ChatMessage,
  DeckFilters,
  DeckResponse,
  Hackathon,
  HackathonParticipant,
  IncomingRequest,
  KanbanBoard,
  KanbanCard,
  KanbanColumn,
  MatchView,
  Mode,
  Pagination,
  ProfileMe,
  ProfileCard,
  ProfileUpdate,
  Project,
  Quota,
  SwipeAction,
  SwipeResult,
  Team,
  UserPublic,
  WorkspaceView,
} from "@/types/api";

export const authApi = {
  register: (body: { email: string; password: string; full_name: string; phone?: string }) =>
    post<AuthResponse>("/auth/register", body, false),
  login: (body: { email: string; password: string }) => post<AuthResponse>("/auth/login", body, false),
  me: () => get<UserPublic>("/auth/me"),
  logout: (refresh_token?: string) => post<void>("/auth/logout", { refresh_token }, false),
  logoutAll: () => post<void>("/auth/logout-all"),
  forgot: (email: string) =>
    post<{ message: string; dev_reset_token?: string }>("/auth/forgot-password", { email }, false),
  reset: (token: string, new_password: string) =>
    post<{ message: string }>("/auth/reset-password", { token, new_password }, false),
  changePassword: (body: { current_password?: string; new_password: string }) =>
    post<void>("/auth/change-password", body),
  providers: () => get<{ providers: string[] }>("/auth/oauth/providers", false),
};

export const catalogApi = {
  skills: (q = "") => get<CatalogItem[]>(`/catalog/skills${qs({ q })}`, false),
  roles: () => get<CatalogItem[]>("/catalog/roles", false),
  interests: () => get<CatalogItem[]>("/catalog/interests", false),
};

export const profileApi = {
  me: () => get<ProfileMe>("/profile/me"),
  update: (body: ProfileUpdate) => patch<ProfileMe>("/profile/me", body),
  put: (body: ProfileUpdate) => put<ProfileMe>("/profile/me", body),
  card: (userId: number) => get<ProfileCard>(`/profiles/${userId}`),
  uploadPhoto: (file: File) => {
    if (!PROFILE_MEDIA_ENABLED) {
      return Promise.resolve({ data: { avatar_url: "" } });
    }
    return uploadMedia("photo", file);
  },
  uploadResume: (file: File) => {
    if (!PROFILE_MEDIA_ENABLED) {
      return Promise.resolve({ data: { has_resume: false } });
    }
    return uploadMedia("resume", file);
  },
  resumeLink: (userId: number) => get<{ url: string }>(`/profiles/${userId}/resume`),
};

type UploadIntent = { key: string; upload_url: string; headers: Record<string, string> };

async function uploadMedia(kind: "photo" | "resume", file: File) {
  let body: Blob = file;
  let contentType = file.type || (kind === "resume" ? "application/pdf" : "");
  if (kind === "photo") {
    const prepared = await prepareAvatar(file);
    body = prepared.body;
    contentType = prepared.contentType;
  }
  if (kind === "resume" && contentType !== "application/pdf") {
    throw new ApiError(400, "bad_request", "Resume must be a PDF.");
  }
  const { data } = await api<UploadIntent>(`/profile/${kind}/upload-url`, {
    method: "POST",
    body: { content_type: contentType, size: body.size },
  });
  const put = await fetch(data.upload_url, {
    method: "PUT",
    headers: data.headers,
    body,
    credentials: "omit",
  });
  if (!put.ok) {
    throw new ApiError(put.status, "upload_failed", kind === "photo" ? "Could not upload photo" : "Could not upload resume");
  }
  if (kind === "photo") {
    return api<{ avatar_url: string }>("/profile/photo/complete", { method: "POST", body: { key: data.key } });
  }
  return api<{ has_resume: boolean }>("/profile/resume/complete", { method: "POST", body: { key: data.key } });
}

export const discoveryApi = {
  deck: (mode: Mode, extra: DeckFilters & { hackathon_id?: number; project_id?: number; limit?: number; refresh?: boolean }) =>
    get<DeckResponse>(
      `/discovery/deck${qs({
        mode,
        hackathon_id: extra.hackathon_id,
        project_id: extra.project_id,
        skill_ids: idsParam(extra.skill_ids),
        role_ids: idsParam(extra.role_ids),
        interest_ids: idsParam(extra.interest_ids),
        experience: extra.experience?.join(","),
        city: extra.city,
        country: extra.country,
        remote_only: extra.remote_only ? "1" : undefined,
        project_intent: extra.project_intent,
        limit: extra.limit,
        refresh: extra.refresh ? "1" : undefined,
      })}`,
    ),
  refresh: () => post<void>("/discovery/deck/refresh"),
};

export const matchApi = {
  swipe: (body: {
    target_id: number;
    action: SwipeAction;
    mode: Mode;
    hackathon_id?: number;
    project_id?: number;
    note?: string;
  }) => post<SwipeResult>("/swipes", body),
  quota: () => get<Quota>("/swipes/quota"),
  incoming: (mode?: string, context_type?: string) =>
    get<IncomingRequest[], Pagination>(
      `/requests/incoming${qs({ mode, context_type, limit: 50 })}`,
    ),
  accept: (swipeId: number) => post<SwipeResult>(`/requests/${swipeId}/accept`),
  reject: (swipeId: number) => post<SwipeResult>(`/requests/${swipeId}/reject`),
  list: (mode?: string, context_type?: string) =>
    get<MatchView[], Pagination>(`/matches${qs({ mode, context_type, limit: 50 })}`),
  get: (id: number) => get<MatchView>(`/matches/${id}`),
  unmatch: (id: number) => del<void>(`/matches/${id}`),
  commit: (id: number, body: { decision: "commit" | "decline"; starts_at?: string; ends_at?: string }) =>
    post<MatchView>(`/matches/${id}/commitment`, body),
};

export const hackathonApi = {
  list: (opts?: { status?: string; open?: boolean }) =>
    get<Hackathon[], Pagination>(
      `/hackathons${qs({ status: opts?.status, open: opts?.open ? "1" : undefined, limit: 50 })}`,
    ),
  mine: () => get<Hackathon[]>("/hackathons/mine"),
  get: (id: number) => get<Hackathon>(`/hackathons/${id}`),
  create: (body: Record<string, unknown>) => post<Hackathon>("/hackathons", body),
  join: (id: number, body?: { looking_for_team?: boolean; note?: string }) =>
    post<Hackathon>(`/hackathons/${id}/join`, body ?? {}),
  leave: (id: number) => del<void>(`/hackathons/${id}/leave`),
  participants: (id: number, looking = false) =>
    get<HackathonParticipant[], Pagination>(
      `/hackathons/${id}/participants${qs({ looking_for_team: looking ? "1" : undefined, limit: 100 })}`,
    ),
};

export const projectApi = {
  browse: (filters?: { interest_ids?: number[]; role_ids?: number[]; stage?: string }) =>
    get<Project[], Pagination>(
      `/projects${qs({
        interest_ids: idsParam(filters?.interest_ids),
        role_ids: idsParam(filters?.role_ids),
        stage: filters?.stage,
        limit: 50,
      })}`,
    ),
  mine: () => get<Project[]>("/projects/mine"),
  get: (id: number) => get<Project>(`/projects/${id}`),
  create: (body: Record<string, unknown>) => post<Project>("/projects", body),
  update: (id: number, body: Record<string, unknown>) => patch<Project>(`/projects/${id}`, body),
  remove: (id: number) => del<void>(`/projects/${id}`),
};

export const chatApi = {
  conversations: (type?: string, mode?: string) =>
    get<Conversation[], Pagination>(`/chat/conversations${qs({ type, mode, limit: 50 })}`),
  get: (id: number) => get<Conversation>(`/chat/conversations/${id}`),
  messages: (id: number, before_id?: number) =>
    get<ChatMessage[]>(`/chat/conversations/${id}/messages${qs({ before_id, limit: 50 })}`),
  send: (id: number, body: string, type?: string) =>
    post<ChatMessage>(`/chat/conversations/${id}/messages`, { body, type }),
  read: (id: number, last_message_id: number) =>
    post<void>(`/chat/conversations/${id}/read`, { last_message_id }),
  leave: (id: number) => post<void>(`/chat/conversations/${id}/leave`),
  prompts: () => get<string[]>("/chat/pitch-prompts"),
  createGroup: (title: string, member_ids: number[]) =>
    post<Conversation>("/chat/groups", { title, member_ids }),
  invite: (id: number, user_ids: number[]) => post<Conversation>(`/chat/groups/${id}/invite`, { user_ids }),
  respond: (id: number, accept: boolean) => post<Conversation>(`/chat/groups/${id}/respond`, { accept }),
};

export const teamApi = {
  list: () => get<Team[]>("/teams"),
  create: (body: Record<string, unknown>) => post<Team>("/teams", body),
  get: (id: number) => get<Team>(`/teams/${id}`),
  invite: (id: number, user_ids: number[]) => post<Team>(`/teams/${id}/invite`, { user_ids }),
  respond: (id: number, accept: boolean) => post<Team>(`/teams/${id}/respond`, { accept }),
  leave: (id: number) => post<void>(`/teams/${id}/leave`),
};

export const workspaceApi = {
  get: (id: number) => get<WorkspaceView>(`/workspaces/${id}`),
  createBoard: (id: number, name: string) => post<KanbanBoard>(`/workspaces/${id}/boards`, { name }),
  createColumn: (boardId: number, name: string) =>
    post<KanbanColumn>(`/boards/${boardId}/columns`, { name }),
  deleteColumn: (id: number) => del<void>(`/columns/${id}`),
  createCard: (columnId: number, body: Record<string, unknown>) =>
    post<KanbanCard>(`/columns/${columnId}/cards`, body),
  updateCard: (id: number, body: Record<string, unknown>) => patch<KanbanCard>(`/cards/${id}`, body),
  deleteCard: (id: number) => del<void>(`/cards/${id}`),
};

export const notifyApi = {
  list: (unreadOnly = false) =>
    get<AppNotification[], { unread_count: number; limit: number; offset: number }>(
      `/notifications${qs({ unread_only: unreadOnly ? "1" : undefined, limit: 40 })}`,
    ),
  read: (id: number) => post<void>(`/notifications/${id}/read`),
  readAll: () => post<void>("/notifications/read-all"),
};

export const safetyApi = {
  report: (body: { target_user_id: number; reason: string; details?: string }) =>
    post<{ message: string }>("/reports", body),
  blocks: () => get<BlockedUser[]>("/blocks"),
  block: (userId: number) => post<void>(`/blocks/${userId}`),
  unblock: (userId: number) => del<void>(`/blocks/${userId}`),
};
