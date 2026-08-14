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
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from "@mui/material";
import AddRounded from "@mui/icons-material/AddRounded";
import AutorenewRounded from "@mui/icons-material/AutorenewRounded";
import { api, APIError, jsonBody } from "../api";
import type { Credential } from "../types";
import PageHeader from "../components/PageHeader";
import StatusChip from "../components/StatusChip";

export default function CredentialsPage() {
  const client = useQueryClient();
  const [open, setOpen] = useState(false);
  const [rotate, setRotate] = useState<Credential>();
  const [name, setName] = useState("");
  const [type, setType] = useState("api_key");
  const [scope, setScope] = useState("personal");
  const [value, setValue] = useState("{}");
  const [error, setError] = useState("");
  const query = useQuery({
    queryKey: ["credentials"],
    queryFn: () => api<{ items: Credential[] }>("/api/v1/credentials/"),
  });
  const save = useMutation({
    mutationFn: async () => {
      let parsed: unknown;
      try {
        parsed = JSON.parse(value);
      } catch {
        throw new Error("비밀값은 올바른 JSON이어야 합니다.");
      }
      if (rotate)
        return api<Credential>(`/api/v1/credentials/${rotate.id}:rotate`, {
          method: "POST",
          body: jsonBody({ value: parsed }),
        });
      return api<Credential>("/api/v1/credentials/", {
        method: "POST",
        body: jsonBody({ name, type, scope, value: parsed }),
      });
    },
    onSuccess: () => {
      setOpen(false);
      setRotate(undefined);
      setValue("{}");
      client.invalidateQueries({ queryKey: ["credentials"] });
    },
    onError: (reason) =>
      setError(
        reason instanceof APIError || reason instanceof Error
          ? reason.message
          : "저장하지 못했습니다.",
      ),
  });
  const showCreate = () => {
    setName("");
    setType("api_key");
    setScope("personal");
    setValue("{}");
    setError("");
    setOpen(true);
  };
  const showRotate = (item: Credential) => {
    setRotate(item);
    setValue("{}");
    setError("");
    setOpen(true);
  };
  return (
    <>
      <PageHeader
        title="자격증명"
        description="비밀값은 암호화되어 저장되며 저장 후 다시 표시되지 않습니다."
        actions={
          <Button
            variant="contained"
            startIcon={<AddRounded />}
            onClick={showCreate}
          >
            자격증명 등록
          </Button>
        }
      />
      <TableContainer component={Paper}>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>이름</TableCell>
              <TableCell>유형</TableCell>
              <TableCell>공유 범위</TableCell>
              <TableCell>버전</TableCell>
              <TableCell>상태</TableCell>
              <TableCell>수정 시각</TableCell>
              <TableCell align="right">키 회전</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {query.data?.items.map((item) => (
              <TableRow key={item.id}>
                <TableCell>
                  <Typography sx={{ fontWeight: 750 }}>{item.name}</Typography>
                </TableCell>
                <TableCell>{item.type}</TableCell>
                <TableCell>{item.scope}</TableCell>
                <TableCell>v{item.currentVersion}</TableCell>
                <TableCell>
                  <StatusChip status={item.status} />
                </TableCell>
                <TableCell>
                  {new Date(item.updatedAt).toLocaleString()}
                </TableCell>
                <TableCell align="right">
                  <Button
                    startIcon={<AutorenewRounded />}
                    onClick={() => showRotate(item)}
                  >
                    회전
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableContainer>
      <Dialog
        open={open}
        onClose={() => {
          setOpen(false);
          setRotate(undefined);
        }}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle>
          {rotate ? `${rotate.name} 키 회전` : "자격증명 등록"}
        </DialogTitle>
        <DialogContent>
          {error && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {error}
            </Alert>
          )}
          {!rotate && (
            <>
              <TextField
                label="이름"
                value={name}
                onChange={(e) => setName(e.target.value)}
                fullWidth
                required
                sx={{ mt: 1 }}
              />
              <TextField
                label="유형"
                value={type}
                onChange={(e) => setType(e.target.value)}
                fullWidth
                required
                sx={{ mt: 2 }}
              />
              <FormControl fullWidth size="small" sx={{ mt: 2 }}>
                <InputLabel>공유 범위</InputLabel>
                <Select
                  label="공유 범위"
                  value={scope}
                  onChange={(e) => setScope(e.target.value)}
                >
                  <MenuItem value="personal">개인</MenuItem>
                  <MenuItem value="project">프로젝트</MenuItem>
                  <MenuItem value="tenant">조직</MenuItem>
                </Select>
              </FormControl>
            </>
          )}
          <TextField
            label="비밀값 JSON"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            fullWidth
            multiline
            minRows={7}
            sx={{ mt: 2, fontFamily: "monospace" }}
            helperText='예: {"apiKey":"..."} — 저장 후 원문은 다시 조회할 수 없습니다.'
          />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpen(false)}>취소</Button>
          <Button
            variant="contained"
            onClick={() => save.mutate()}
            disabled={save.isPending || (!rotate && !name.trim())}
          >
            {rotate ? "새 버전으로 회전" : "암호화 저장"}
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
}
