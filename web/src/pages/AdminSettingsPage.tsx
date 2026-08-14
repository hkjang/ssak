import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Alert,
  Box,
  Button,
  FormControlLabel,
  Grid,
  Paper,
  Stack,
  Switch,
  Tab,
  Tabs,
  TextField,
  Typography,
} from "@mui/material";
import SaveRounded from "@mui/icons-material/SaveRounded";
import { api, APIError, jsonBody } from "../api";
import type { Settings } from "../types";
import PageHeader from "../components/PageHeader";
import Loading from "../components/Loading";

export default function AdminSettingsPage() {
  const client = useQueryClient();
  const query = useQuery({
    queryKey: ["admin-settings"],
    queryFn: () => api<Settings>("/api/v1/admin/settings"),
  });
  const [value, setValue] = useState<Settings>();
  const [tab, setTab] = useState(0);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  useEffect(() => {
    if (query.data) setValue(structuredClone(query.data));
  }, [query.data]);
  if (!value) return <Loading />;
  const patch = <K extends keyof Settings>(
    section: K,
    changes: Partial<Settings[K]>,
  ) =>
    setValue((v) =>
      v ? { ...v, [section]: { ...v[section], ...changes } } : v,
    );
  const save = async () => {
    setError("");
    try {
      const saved = await api<Settings>("/api/v1/admin/settings", {
        method: "PUT",
        body: jsonBody(value),
      });
      setValue(saved);
      setMessage("서비스 설정을 저장했습니다.");
      client.invalidateQueries({ queryKey: ["auth-config"] });
    } catch (reason) {
      setError(
        reason instanceof APIError
          ? reason.message
          : "설정을 저장하지 못했습니다.",
      );
    }
  };
  return (
    <>
      <PageHeader
        title="서비스 설정"
        description="환경변수를 늘리지 않고 운영 중 필요한 연동과 정책을 관리합니다."
        actions={
          <Button
            variant="contained"
            startIcon={<SaveRounded />}
            onClick={save}
          >
            설정 저장
          </Button>
        }
      />
      {message && (
        <Alert severity="success" sx={{ mb: 2 }} onClose={() => setMessage("")}>
          {message}
        </Alert>
      )}
      {error && (
        <Alert severity="error" sx={{ mb: 2 }}>
          {error}
        </Alert>
      )}
      <Paper>
        <Tabs value={tab} onChange={(_, v) => setTab(v)} variant="scrollable">
          <Tab label="일반" />
          <Tab label="Keycloak OIDC" />
          <Tab label="AI" />
          <Tab label="검토·승인" />
        </Tabs>
        <Box sx={{ p: 3, maxWidth: 920 }}>
          {tab === 0 && (
            <Stack spacing={2.5}>
              <Typography variant="h2">일반 설정</Typography>
              <TextField
                label="서비스 표시 이름"
                value={value.general.serviceName}
                onChange={(e) =>
                  patch("general", { serviceName: e.target.value })
                }
              />
              <TextField
                label="서비스 기본 URL"
                value={value.general.baseUrl}
                onChange={(e) => patch("general", { baseUrl: e.target.value })}
                placeholder="https://ssak.internal"
                helperText="OIDC 콜백과 웹훅 주소 생성에 사용합니다."
              />
              <Grid container spacing={2}>
                <Grid size={{ xs: 12, sm: 6 }}>
                  <TextField
                    label="실행 이력 보존 일수"
                    type="number"
                    value={value.general.retentionDays}
                    onChange={(e) =>
                      patch("general", {
                        retentionDays: Number(e.target.value),
                      })
                    }
                    fullWidth
                  />
                </Grid>
                <Grid size={{ xs: 12, sm: 6 }}>
                  <TextField
                    label="인라인 페이로드 한도(bytes)"
                    type="number"
                    value={value.general.maxInlineBytes}
                    onChange={(e) =>
                      patch("general", {
                        maxInlineBytes: Number(e.target.value),
                      })
                    }
                    fullWidth
                  />
                </Grid>
              </Grid>
              <FormControlLabel
                control={
                  <Switch
                    checked={value.general.allowLocalLogin}
                    onChange={(_, checked) =>
                      patch("general", { allowLocalLogin: checked })
                    }
                  />
                }
                label="부트스트랩 관리자 로컬 로그인 허용"
              />
            </Stack>
          )}
          {tab === 1 && (
            <Stack spacing={2.5}>
              <Typography variant="h2">Keycloak SSO · OIDC</Typography>
              <FormControlLabel
                control={
                  <Switch
                    checked={value.oidc.enabled}
                    onChange={(_, checked) =>
                      patch("oidc", { enabled: checked })
                    }
                  />
                }
                label="OIDC 로그인 활성화"
              />
              <Alert severity="info">
                Keycloak 클라이언트의 콜백 URI를{" "}
                <strong>
                  {value.general.baseUrl || "서비스 기본 URL"}
                  /auth/oidc/callback
                </strong>
                으로 등록하세요. Issuer와 Client ID/Secret만 입력하면
                Discovery로 자동 연동됩니다.
              </Alert>
              <TextField
                label="Issuer URL"
                value={value.oidc.issuerUrl}
                onChange={(e) => patch("oidc", { issuerUrl: e.target.value })}
                placeholder="https://keycloak.internal/realms/company"
              />
              <TextField
                label="Client ID"
                value={value.oidc.clientId}
                onChange={(e) => patch("oidc", { clientId: e.target.value })}
              />
              <TextField
                label={`Client Secret${value.oidc.secretSet ? " (저장됨)" : ""}`}
                type="password"
                value={value.oidc.clientSecret || ""}
                onChange={(e) =>
                  patch("oidc", { clientSecret: e.target.value })
                }
                helperText="비워 두면 기존 암호화 값을 유지합니다."
              />
              <TextField
                label="Scopes"
                value={value.oidc.scopes}
                onChange={(e) => patch("oidc", { scopes: e.target.value })}
              />
              <TextField
                label="관리자 그룹"
                value={value.oidc.adminGroup}
                onChange={(e) => patch("oidc", { adminGroup: e.target.value })}
                helperText="해당 Keycloak 그룹 사용자를 조직 관리자로 매핑합니다."
              />
            </Stack>
          )}
          {tab === 2 && (
            <Stack spacing={2.5}>
              <Typography variant="h2">AI 연동</Typography>
              <FormControlLabel
                control={
                  <Switch
                    checked={value.ai.enabled}
                    onChange={(_, checked) => patch("ai", { enabled: checked })}
                  />
                }
                label="AI 기능 활성화"
              />
              <TextField
                label="OpenAI 호환 Base URL"
                value={value.ai.baseUrl}
                onChange={(e) => patch("ai", { baseUrl: e.target.value })}
                placeholder="https://ai.internal/v1"
              />
              <TextField
                label="모델"
                value={value.ai.model}
                onChange={(e) => patch("ai", { model: e.target.value })}
              />
              <TextField
                label={`API Key${value.ai.apiKeySet ? " (저장됨)" : ""}`}
                value={value.ai.apiKey || ""}
                type="password"
                onChange={(e) => patch("ai", { apiKey: e.target.value })}
                helperText="비워 두면 기존 암호화 값을 유지합니다."
              />
              <Grid container spacing={2}>
                <Grid size={{ xs: 12, sm: 6 }}>
                  <TextField
                    label="최대 토큰"
                    type="number"
                    value={value.ai.maxTokens}
                    onChange={(e) =>
                      patch("ai", { maxTokens: Number(e.target.value) })
                    }
                    slotProps={{ htmlInput: { min: 1, max: 262144 } }}
                    fullWidth
                    helperText="최대 262,144 (256K)"
                  />
                </Grid>
                <Grid size={{ xs: 12, sm: 6 }}>
                  <TextField
                    label="요청 제한 시간(초)"
                    type="number"
                    value={value.ai.requestTimeoutSec}
                    onChange={(e) =>
                      patch("ai", { requestTimeoutSec: Number(e.target.value) })
                    }
                    fullWidth
                  />
                </Grid>
              </Grid>
              <TextField
                label="시스템 프롬프트"
                value={value.ai.systemPrompt}
                onChange={(e) => patch("ai", { systemPrompt: e.target.value })}
                multiline
                minRows={5}
              />
              <Alert severity="success">
                사용자 호출과 AI 노드는 항상 streaming=true로 요청합니다.
              </Alert>
            </Stack>
          )}
          {tab === 3 && (
            <Stack spacing={2.5}>
              <Typography variant="h2">팀장 검토 및 승인</Typography>
              <FormControlLabel
                control={
                  <Switch
                    checked={value.review.enabled}
                    onChange={(_, checked) =>
                      patch("review", { enabled: checked })
                    }
                  />
                }
                label="검토·승인 프로세스 활성화"
              />
              <Alert severity={value.review.enabled ? "warning" : "info"}>
                {value.review.enabled
                  ? "선택한 작업에는 승인 대기 프로세스가 적용됩니다."
                  : "별도 관리자 설정이 없으므로 검토·승인·반려 과정이 실행 경로에서 제외됩니다."}
              </Alert>
              <FormControlLabel
                disabled={!value.review.enabled}
                control={
                  <Switch
                    checked={value.review.requirePublishReview}
                    onChange={(_, checked) =>
                      patch("review", { requirePublishReview: checked })
                    }
                  />
                }
                label="워크플로 게시 전 승인 필요"
              />
              <FormControlLabel
                disabled={!value.review.enabled}
                control={
                  <Switch
                    checked={value.review.requireKeyShareReview}
                    onChange={(_, checked) =>
                      patch("review", { requireKeyShareReview: checked })
                    }
                  />
                }
                label="공유 키 범위 변경 전 승인 필요"
              />
              <FormControlLabel
                disabled={!value.review.enabled}
                control={
                  <Switch
                    checked={value.review.allowSelfApproval}
                    onChange={(_, checked) =>
                      patch("review", { allowSelfApproval: checked })
                    }
                  />
                }
                label="요청자 본인 승인 허용"
              />
            </Stack>
          )}
        </Box>
      </Paper>
    </>
  );
}
