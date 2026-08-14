import { lazy, Suspense, useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import { api } from "./api";
import type { AuthConfig, User } from "./types";
import Loading from "./components/Loading";
import AppShell from "./components/AppShell";
const LoginPage = lazy(() => import("./pages/LoginPage"));
const DashboardPage = lazy(() => import("./pages/DashboardPage"));
const WorkflowsPage = lazy(() => import("./pages/WorkflowsPage"));
const WorkflowEditorPage = lazy(() => import("./pages/WorkflowEditorPage"));
const ExecutionsPage = lazy(() => import("./pages/ExecutionsPage"));
const ExecutionDetailPage = lazy(() => import("./pages/ExecutionDetailPage"));
const CredentialsPage = lazy(() => import("./pages/CredentialsPage"));
const ReviewsPage = lazy(() => import("./pages/ReviewsPage"));
const KeysPage = lazy(() => import("./pages/KeysPage"));
const PreferencesPage = lazy(() => import("./pages/PreferencesPage"));
const AIPage = lazy(() => import("./pages/AIPage"));
const AdminSettingsPage = lazy(() => import("./pages/AdminSettingsPage"));
const AdminUsersPage = lazy(() => import("./pages/AdminUsersPage"));
const AuditPage = lazy(() => import("./pages/AuditPage"));
const SystemPage = lazy(() => import("./pages/SystemPage"));
const NotFoundPage = lazy(() => import("./pages/NotFoundPage"));

function Protected({
  user,
  config,
}: {
  user: User | null;
  config: AuthConfig;
}) {
  const location = useLocation();
  if (!user)
    return (
      <Navigate
        to="/login"
        replace
        state={{ from: location.pathname + location.search }}
      />
    );
  return (
    <AppShell
      user={user}
      config={config}
      onLogout={() => window.dispatchEvent(new Event("ssak:logout"))}
    />
  );
}

export default function App() {
  const queryClient = useQueryClient();
  const [user, setUser] = useState<User | null | undefined>(undefined);
  const configQuery = useQuery({
    queryKey: ["auth-config"],
    queryFn: () => api<AuthConfig>("/auth/config"),
  });
  useEffect(() => {
    api<User>("/api/v1/me")
      .then(setUser)
      .catch(() => setUser(null));
  }, []);
  useEffect(() => {
    const unauthorized = () => setUser(null);
    const logout = () => {
      setUser(null);
      queryClient.clear();
    };
    window.addEventListener("ssak:unauthorized", unauthorized);
    window.addEventListener("ssak:logout", logout);
    return () => {
      window.removeEventListener("ssak:unauthorized", unauthorized);
      window.removeEventListener("ssak:logout", logout);
    };
  }, [queryClient]);
  if (configQuery.isLoading || user === undefined)
    return <Loading label="ssak을 준비하고 있습니다" />;
  const config = configQuery.data || {
    localLogin: true,
    oidcEnabled: false,
    serviceName: "ssak",
    version: "",
  };
  const admin =
    user?.role === "platform_admin" || user?.role === "tenant_admin";
  return (
    <Suspense fallback={<Loading label="화면을 불러오는 중" />}>
      <Routes>
        <Route
          path="/login"
          element={
            user ? <Navigate to="/" replace /> : <LoginPage onLogin={setUser} />
          }
        />
        <Route element={<Protected user={user} config={config} />}>
          <Route index element={<DashboardPage />} />
          <Route path="workflows" element={<WorkflowsPage />} />
          <Route path="workflows/:id" element={<WorkflowEditorPage />} />
          <Route path="executions" element={<ExecutionsPage />} />
          <Route path="executions/:id" element={<ExecutionDetailPage />} />
          <Route path="credentials" element={<CredentialsPage />} />
          <Route path="reviews" element={<ReviewsPage />} />
          <Route path="ai" element={<AIPage />} />
          <Route path="personal/keys" element={<KeysPage />} />
          <Route path="personal/preferences" element={<PreferencesPage />} />
          <Route
            path="admin/settings"
            element={
              admin ? <AdminSettingsPage /> : <Navigate to="/" replace />
            }
          />
          <Route
            path="admin/users"
            element={admin ? <AdminUsersPage /> : <Navigate to="/" replace />}
          />
          <Route
            path="admin/audit"
            element={admin ? <AuditPage /> : <Navigate to="/" replace />}
          />
          <Route
            path="admin/system"
            element={admin ? <SystemPage /> : <Navigate to="/" replace />}
          />
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Routes>
    </Suspense>
  );
}
