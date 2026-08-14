import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  CircularProgress,
  Divider,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import LoginRounded from "@mui/icons-material/LoginRounded";
import KeyRounded from "@mui/icons-material/KeyRounded";
import { useLocation, useNavigate } from "react-router-dom";
import { api, APIError, jsonBody } from "../api";
import type { AuthConfig, User } from "../types";

export default function LoginPage({
  onLogin,
}: {
  onLogin: (user: User) => void;
}) {
  const { data: config } = useQuery({
    queryKey: ["auth-config"],
    queryFn: () => api<AuthConfig>("/auth/config"),
  });
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const navigate = useNavigate();
  const location = useLocation();
  const submit = async (event: React.FormEvent) => {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      const user = await api<User>("/auth/login", {
        method: "POST",
        body: jsonBody({ username, password }),
      });
      onLogin(user);
      const requested = (location.state as { from?: string } | null)?.from;
      navigate(requested || localStorage.getItem("ssak:last-path") || "/", {
        replace: true,
      });
    } catch (reason) {
      setError(
        reason instanceof APIError
          ? reason.message
          : "로그인 중 오류가 발생했습니다.",
      );
    } finally {
      setBusy(false);
    }
  };
  return (
    <Box
      sx={{
        minHeight: "100vh",
        display: "grid",
        gridTemplateColumns: { md: "1.05fr .95fr" },
        bgcolor: "#eef4f3",
      }}
    >
      <Box
        sx={{
          display: { xs: "none", md: "flex" },
          p: 8,
          color: "white",
          bgcolor: "#07564f",
          flexDirection: "column",
          justifyContent: "space-between",
          backgroundImage:
            "radial-gradient(circle at 15% 20%, #168b7e 0, transparent 28%), radial-gradient(circle at 90% 85%, #ca6b28 0, transparent 20%)",
        }}
      >
        <Box>
          <Typography sx={{ fontSize: 48, fontWeight: 850, letterSpacing: -2 }}>
            ssak
          </Typography>
          <Typography
            sx={{ mt: 2, fontSize: 25, maxWidth: 520, lineHeight: 1.5 }}
          >
            업무 흐름을 한눈에 설계하고,
            <br />
            중단 없이 오래 실행하세요.
          </Typography>
        </Box>
        <Typography sx={{ opacity: 0.8 }}>
          Durable automation for private networks
        </Typography>
      </Box>
      <Box sx={{ display: "grid", placeItems: "center", p: 3 }}>
        <Card
          sx={{
            width: "100%",
            maxWidth: 460,
            boxShadow: "0 18px 50px rgba(18,51,47,.14)",
          }}
        >
          <CardContent sx={{ p: { xs: 3, sm: 5 } }}>
            <Typography variant="h1" sx={{ mb: 1 }}>
              로그인
            </Typography>
            <Typography color="text.secondary" sx={{ mb: 3 }}>
              {config?.serviceName || "ssak"} 관리 콘솔에 접속합니다.
            </Typography>
            {error && (
              <Alert severity="error" sx={{ mb: 2 }}>
                {error}
              </Alert>
            )}
            {config?.localLogin !== false && (
              <Box component="form" onSubmit={submit}>
                <Stack spacing={2}>
                  <TextField
                    label="아이디"
                    autoComplete="username"
                    autoFocus
                    value={username}
                    onChange={(e) => setUsername(e.target.value)}
                    required
                    fullWidth
                  />
                  <TextField
                    label="비밀번호"
                    type="password"
                    autoComplete="current-password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    required
                    fullWidth
                  />
                  <Button
                    type="submit"
                    variant="contained"
                    size="large"
                    startIcon={
                      busy ? (
                        <CircularProgress size={18} color="inherit" />
                      ) : (
                        <LoginRounded />
                      )
                    }
                    disabled={busy}
                  >
                    로그인
                  </Button>
                </Stack>
              </Box>
            )}
            {config?.oidcEnabled && (
              <>
                <Divider sx={{ my: 3 }}>또는</Divider>
                <Button
                  fullWidth
                  size="large"
                  variant="outlined"
                  startIcon={<KeyRounded />}
                  href="/auth/oidc/start"
                >
                  Keycloak SSO로 로그인
                </Button>
              </>
            )}
            <Typography
              variant="body2"
              color="text.secondary"
              sx={{ mt: 4, textAlign: "center" }}
            >
              ssak{" "}
              {config?.version ? `v${config.version.replace(/^v/, "")}` : ""}
            </Typography>
          </CardContent>
        </Card>
      </Box>
    </Box>
  );
}
