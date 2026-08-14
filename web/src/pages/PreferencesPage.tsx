import { useState } from "react";
import {
  Alert,
  Button,
  FormControl,
  InputLabel,
  MenuItem,
  Paper,
  Select,
  Stack,
  Switch,
  TextField,
  Typography,
} from "@mui/material";
import SaveRounded from "@mui/icons-material/SaveRounded";
import { useOutletContext } from "react-router-dom";
import { api, jsonBody } from "../api";
import type { AuthConfig, User } from "../types";
import PageHeader from "../components/PageHeader";
export default function PreferencesPage() {
  const { user } = useOutletContext<{ user: User; config: AuthConfig }>();
  const [locale, setLocale] = useState(String(user.preferences.locale || "ko"));
  const [timezone, setTimezone] = useState(
    String(user.preferences.timezone || "Asia/Seoul"),
  );
  const [dense, setDense] = useState(Boolean(user.preferences.denseMode));
  const [saved, setSaved] = useState(false);
  const save = async () => {
    await api("/api/v1/me/preferences", {
      method: "PATCH",
      body: jsonBody({
        preferences: {
          ...user.preferences,
          locale,
          timezone,
          denseMode: dense,
        },
      }),
    });
    setSaved(true);
  };
  return (
    <>
      <PageHeader
        title="개인 설정"
        description="서비스 관리자 설정과 분리된 나만의 표시 환경입니다."
        actions={
          <Button
            variant="contained"
            startIcon={<SaveRounded />}
            onClick={save}
          >
            저장
          </Button>
        }
      />
      {saved && (
        <Alert
          severity="success"
          sx={{ mb: 2 }}
          onClose={() => setSaved(false)}
        >
          개인 설정을 저장했습니다.
        </Alert>
      )}
      <Paper sx={{ p: 3, maxWidth: 720 }}>
        <Stack spacing={3}>
          <BoxInfo
            label="계정"
            value={`${user.displayName} (${user.username})`}
          />
          <FormControl fullWidth>
            <InputLabel>언어</InputLabel>
            <Select
              value={locale}
              label="언어"
              onChange={(e) => setLocale(e.target.value)}
            >
              <MenuItem value="ko">한국어</MenuItem>
              <MenuItem value="en">English</MenuItem>
            </Select>
          </FormControl>
          <TextField
            label="시간대"
            value={timezone}
            onChange={(e) => setTimezone(e.target.value)}
            helperText="IANA 시간대 형식 (예: Asia/Seoul)"
          />
          <Stack
            direction="row"
            sx={{ alignItems: "center", justifyContent: "space-between" }}
          >
            <BoxInfo
              label="조밀한 표 보기"
              value="목록과 표의 행 간격을 줄입니다."
            />
            <Switch
              checked={dense}
              onChange={(_, checked) => setDense(checked)}
            />
          </Stack>
        </Stack>
      </Paper>
    </>
  );
}
function BoxInfo({ label, value }: { label: string; value: string }) {
  return (
    <span>
      <Typography sx={{ fontWeight: 750 }}>{label}</Typography>
      <Typography color="text.secondary">{value}</Typography>
    </span>
  );
}
