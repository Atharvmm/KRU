import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { clearTokens, getAccess, setTokens } from "@/lib/api";
import { authApi, profileApi } from "@/lib/endpoints";
import { API_ORIGIN } from "@/lib/config";
import type { ProfileMe, UserPublic } from "@/types/api";

type AuthCtx = {
  user: UserPublic | null;
  profile: ProfileMe | null;
  loading: boolean;
  isAuthed: boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (body: { email: string; password: string; full_name: string; phone?: string }) => Promise<boolean>;
  logout: () => Promise<void>;
  refreshProfile: () => Promise<void>;
};

const Ctx = createContext<AuthCtx | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const qc = useQueryClient();
  const [boot, setBoot] = useState(!!getAccess());

  const meQ = useQuery({
    queryKey: ["auth", "me"],
    queryFn: async () => (await authApi.me()).data,
    enabled: boot && !!getAccess(),
    retry: false,
  });

  const profileQ = useQuery({
    queryKey: ["profile", "me"],
    queryFn: async () => (await profileApi.me()).data,
    enabled: !!meQ.data,
    retry: false,
  });

  useEffect(() => {
    if (meQ.isError) {
      clearTokens();
      setBoot(false);
    }
  }, [meQ.isError]);

  const loginMut = useMutation({
    mutationFn: async ({ email, password }: { email: string; password: string }) => {
      const { data } = await authApi.login({ email, password });
      setTokens(data.tokens.access_token, data.tokens.refresh_token);
      return data;
    },
    onSuccess: async (data) => {
      setBoot(true);
      qc.setQueryData(["auth", "me"], data.user);
      await qc.invalidateQueries({ queryKey: ["profile"] });
    },
  });

  const registerMut = useMutation({
    mutationFn: async (body: { email: string; password: string; full_name: string; phone?: string }) => {
      const { data } = await authApi.register(body);
      setTokens(data.tokens.access_token, data.tokens.refresh_token);
      return data;
    },
    onSuccess: async (data) => {
      setBoot(true);
      qc.setQueryData(["auth", "me"], data.user);
      await qc.invalidateQueries({ queryKey: ["profile"] });
    },
  });

  const value = useMemo<AuthCtx>(
    () => ({
      user: meQ.data ?? null,
      profile: profileQ.data ?? null,
      loading: boot && (meQ.isLoading || ( !!meQ.data && profileQ.isLoading)),
      isAuthed: !!meQ.data,
      login: async (email, password) => {
        await loginMut.mutateAsync({ email, password });
      },
      register: async (body) => {
        const data = await registerMut.mutateAsync(body);
        return data.is_new_user;
      },
      logout: async () => {
        try {
          await authApi.logout(localStorage.getItem("kru_refresh") ?? undefined);
        } catch {
          /* ignore */
        }
        clearTokens();
        setBoot(false);
        qc.clear();
      },
      refreshProfile: async () => {
        await qc.invalidateQueries({ queryKey: ["profile"] });
        await qc.invalidateQueries({ queryKey: ["auth"] });
      },
    }),
    [boot, meQ.data, meQ.isLoading, profileQ.data, profileQ.isLoading, loginMut, registerMut, qc],
  );

  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

export function useAuth() {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}

export function oauthStart(provider: string) {
  window.location.href = `${API_ORIGIN}/api/v1/auth/oauth/${provider}/start`;
}
