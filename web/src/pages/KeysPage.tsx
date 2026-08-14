import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Alert,
  Button,
  Checkbox,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControlLabel,
  IconButton,
  Paper,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Tooltip,
  Typography,
} from "@mui/material";
import AddRounded from "@mui/icons-material/AddRounded";
import AutorenewRounded from "@mui/icons-material/AutorenewRounded";
import DeleteOutlineRounded from "@mui/icons-material/DeleteOutlineRounded";
import ContentCopyRounded from "@mui/icons-material/ContentCopyRounded";
import { api, jsonBody } from "../api";
import type { APIKey } from "../types";
import PageHeader from "../components/PageHeader";
import StatusChip from "../components/StatusChip";
const permissions = [
  "workflow:read",
  "workflow:write",
  "workflow:publish",
  "execution:read",
  "execution:run",
  "execution:cancel",
  "credential:use",
  "credential:manage",
  "keys:manage",
];
export default function KeysPage() {
  const client = useQueryClient();
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [perms, setPerms] = useState<string[]>([
    "workflow:read",
    "execution:read",
  ]);
  const [revealed, setRevealed] = useState("");
  const query = useQuery({
    queryKey: ["keys"],
    queryFn: () => api<{ items: APIKey[] }>("/api/v1/keys/"),
  });
  const create = useMutation({
    mutationFn: () =>
      api<APIKey>("/api/v1/keys/", {
        method: "POST",
        body: jsonBody({ name, permissions: perms }),
      }),
    onSuccess: (item) => {
      setOpen(false);
      setRevealed(item.key || "");
      client.invalidateQueries({ queryKey: ["keys"] });
    },
  });
  const rotate = async (item: APIKey) => {
    const next = await api<APIKey>(`/api/v1/keys/${item.id}:rotate`, {
      method: "POST",
    });
    setRevealed(next.key || "");
    client.invalidateQueries({ queryKey: ["keys"] });
  };
  const revoke = async (item: APIKey) => {
    if (!confirm(`${item.name} 키를 폐기하시겠습니까?`)) return;
    await api(`/api/v1/keys/${item.id}`, { method: "DELETE" });
    client.invalidateQueries({ queryKey: ["keys"] });
  };
  return (
    <>
      <PageHeader
        title="내 API 키"
        description="개인별 키 권한을 선택하고 필요할 때 즉시 회전하거나 폐기합니다."
        actions={
          <Button
            variant="contained"
            startIcon={<AddRounded />}
            onClick={() => setOpen(true)}
          >
            새 API 키
          </Button>
        }
      />
      {revealed && (
        <Alert
          severity="warning"
          sx={{ mb: 2 }}
          action={
            <Tooltip title="복사">
              <IconButton
                onClick={() => navigator.clipboard.writeText(revealed)}
              >
                <ContentCopyRounded />
              </IconButton>
            </Tooltip>
          }
        >
          <Typography sx={{ fontWeight: 750 }}>
            이 키는 지금 한 번만 표시됩니다.
          </Typography>
          <Typography component="code" sx={{ overflowWrap: "anywhere" }}>
            {revealed}
          </Typography>
        </Alert>
      )}
      <TableContainer component={Paper}>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>이름</TableCell>
              <TableCell>접두어</TableCell>
              <TableCell>권한</TableCell>
              <TableCell>버전</TableCell>
              <TableCell>상태</TableCell>
              <TableCell>최근 사용</TableCell>
              <TableCell align="right">관리</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {query.data?.items.map((item) => (
              <TableRow key={item.id}>
                <TableCell>
                  <Typography sx={{ fontWeight: 750 }}>{item.name}</Typography>
                </TableCell>
                <TableCell>
                  <code>{item.prefix}…</code>
                </TableCell>
                <TableCell>{item.permissions.length}개</TableCell>
                <TableCell>v{item.version}</TableCell>
                <TableCell>
                  <StatusChip status={item.revokedAt ? "revoked" : "active"} />
                </TableCell>
                <TableCell>
                  {item.lastUsedAt
                    ? new Date(item.lastUsedAt).toLocaleString()
                    : "사용 전"}
                </TableCell>
                <TableCell align="right">
                  <Tooltip title="키 회전">
                    <IconButton
                      disabled={!!item.revokedAt}
                      onClick={() => rotate(item)}
                    >
                      <AutorenewRounded />
                    </IconButton>
                  </Tooltip>
                  <Tooltip title="폐기">
                    <IconButton
                      color="error"
                      disabled={!!item.revokedAt}
                      onClick={() => revoke(item)}
                    >
                      <DeleteOutlineRounded />
                    </IconButton>
                  </Tooltip>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableContainer>
      <Dialog
        open={open}
        onClose={() => setOpen(false)}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle>새 API 키</DialogTitle>
        <DialogContent>
          <TextField
            label="키 이름"
            value={name}
            onChange={(e) => setName(e.target.value)}
            fullWidth
            required
            sx={{ mt: 1 }}
          />
          <Typography sx={{ mt: 3, mb: 1, fontWeight: 750 }}>권한</Typography>
          <Stack>
            {permissions.map((p) => (
              <FormControlLabel
                key={p}
                control={
                  <Checkbox
                    checked={perms.includes(p)}
                    onChange={(_, checked) =>
                      setPerms((v) =>
                        checked ? [...v, p] : v.filter((x) => x !== p),
                      )
                    }
                  />
                }
                label={p}
              />
            ))}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpen(false)}>취소</Button>
          <Button
            variant="contained"
            disabled={!name.trim() || !perms.length || create.isPending}
            onClick={() => create.mutate()}
          >
            키 만들기
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
}
