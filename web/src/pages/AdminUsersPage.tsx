import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Alert,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  InputLabel,
  MenuItem,
  Paper,
  Select,
  Switch,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from "@mui/material";
import PersonAddRounded from "@mui/icons-material/PersonAddRounded";
import { api, APIError, jsonBody } from "../api";
import PageHeader from "../components/PageHeader";
type ManagedUser = {
  id: string;
  username: string;
  displayName: string;
  email: string;
  role: string;
  active: boolean;
  createdAt: string;
};
const roles = [
  "platform_admin",
  "tenant_admin",
  "designer",
  "operator",
  "viewer",
  "credential_manager",
  "member",
];
export default function AdminUsersPage() {
  const client = useQueryClient();
  const [open, setOpen] = useState(false);
  const [username, setUsername] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState("member");
  const [error, setError] = useState("");
  const query = useQuery({
    queryKey: ["admin-users"],
    queryFn: () => api<{ items: ManagedUser[] }>("/api/v1/admin/users"),
  });
  const create = useMutation({
    mutationFn: () =>
      api<ManagedUser>("/api/v1/admin/users", {
        method: "POST",
        body: jsonBody({ username, displayName, email, password, role }),
      }),
    onSuccess: () => {
      setOpen(false);
      client.invalidateQueries({ queryKey: ["admin-users"] });
    },
    onError: (reason) =>
      setError(
        reason instanceof APIError
          ? reason.message
          : "사용자를 만들지 못했습니다.",
      ),
  });
  const update = async (item: ManagedUser, changes: Partial<ManagedUser>) => {
    await api(`/api/v1/admin/users/${item.id}`, {
      method: "PATCH",
      body: jsonBody({ ...item, ...changes }),
    });
    client.invalidateQueries({ queryKey: ["admin-users"] });
  };
  return (
    <>
      <PageHeader
        title="사용자 관리"
        description="서비스 역할과 계정 활성 상태를 관리합니다."
        actions={
          <Button
            variant="contained"
            startIcon={<PersonAddRounded />}
            onClick={() => setOpen(true)}
          >
            사용자 추가
          </Button>
        }
      />
      <TableContainer component={Paper}>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>사용자</TableCell>
              <TableCell>이메일</TableCell>
              <TableCell>역할</TableCell>
              <TableCell>등록 시각</TableCell>
              <TableCell>활성</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {query.data?.items.map((item) => (
              <TableRow key={item.id}>
                <TableCell>
                  <Typography sx={{ fontWeight: 750 }}>
                    {item.displayName}
                  </Typography>
                  <Typography variant="body2" color="text.secondary">
                    {item.username}
                  </Typography>
                </TableCell>
                <TableCell>{item.email || "-"}</TableCell>
                <TableCell>
                  <Select
                    size="small"
                    value={item.role}
                    onChange={(e) => update(item, { role: e.target.value })}
                  >
                    {roles.map((x) => (
                      <MenuItem key={x} value={x}>
                        {x}
                      </MenuItem>
                    ))}
                  </Select>
                </TableCell>
                <TableCell>
                  {new Date(item.createdAt).toLocaleString()}
                </TableCell>
                <TableCell>
                  <Switch
                    checked={item.active}
                    onChange={(_, active) => update(item, { active })}
                  />
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableContainer>
      <Dialog
        open={open}
        onClose={() => setOpen(false)}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle>로컬 사용자 추가</DialogTitle>
        <DialogContent>
          {error && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {error}
            </Alert>
          )}
          <TextField
            label="아이디"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            fullWidth
            required
            sx={{ mt: 1 }}
          />
          <TextField
            label="표시 이름"
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
            fullWidth
            required
            sx={{ mt: 2 }}
          />
          <TextField
            label="이메일"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            fullWidth
            sx={{ mt: 2 }}
          />
          <TextField
            label="초기 비밀번호"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            fullWidth
            required
            sx={{ mt: 2 }}
            helperText="12자 이상"
          />
          <FormControl fullWidth size="small" sx={{ mt: 2 }}>
            <InputLabel>역할</InputLabel>
            <Select
              value={role}
              label="역할"
              onChange={(e) => setRole(e.target.value)}
            >
              {roles.map((x) => (
                <MenuItem key={x} value={x}>
                  {x}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpen(false)}>취소</Button>
          <Button
            variant="contained"
            disabled={
              !username ||
              !displayName ||
              password.length < 12 ||
              create.isPending
            }
            onClick={() => create.mutate()}
          >
            추가
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
}
