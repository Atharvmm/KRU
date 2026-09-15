import { Navigate, Outlet, useLocation } from "react-router-dom";
import { useAuth } from "@/hooks/useAuth";
import { Spinner } from "@/components/ui/Card";

export function RequireAuth() {
  const { isAuthed, loading } = useAuth();
  const loc = useLocation();
  if (loading) return <Spinner label="Signing you in…" />;
  if (!isAuthed) return <Navigate to="/login" replace state={{ from: loc.pathname }} />;
  return <Outlet />;
}

export function RequireProfile() {
  const { profile, loading } = useAuth();
  const loc = useLocation();
  if (loading) return <Spinner label="Loading your profile…" />;
  if (profile && !profile.is_complete && loc.pathname !== "/onboarding") {
    return <Navigate to="/onboarding" replace />;
  }
  if (!profile && loc.pathname !== "/onboarding") {
    return <Navigate to="/onboarding" replace />;
  }
  return <Outlet />;
}

export function GuestOnly() {
  const { isAuthed, loading, profile } = useAuth();
  if (loading) return <Spinner />;
  if (isAuthed) return <Navigate to={profile?.is_complete ? "/discover" : "/onboarding"} replace />;
  return <Outlet />;
}
