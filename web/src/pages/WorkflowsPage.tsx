import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Alert,
  Box,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  IconButton,
  Paper,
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
import EditRounded from "@mui/icons-material/EditRounded";
import { useNavigate } from "react-router-dom";
import { api, APIError, jsonBody } from "../api";
import type { WorkflowDetail, WorkflowSummary } from "../types";
import PageHeader from "../components/PageHeader";
import StatusChip from "../components/StatusChip";

export default function WorkflowsPage() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [error, setError] = useState("");
  const query = useQuery({
    queryKey: ["workflows"],
    queryFn: () => api<{ items: WorkflowSummary[] }>("/api/v1/workflows/"),
  });
  const create = useMutation({
    mutationFn: () =>
      api<WorkflowDetail>("/api/v1/workflows/", {
        method: "POST",
        body: jsonBody({ name, description }),
      }),
    onSuccess: (item) => {
      queryClient.invalidateQueries({ queryKey: ["workflows"] });
      navigate(`/workflows/${item.id}`);
    },
    onError: (reason) =>
      setError(
        reason instanceof APIError ? reason.message : "생성에 실패했습니다.",
      ),
  });
  return (
    <>
      <PageHeader
        title="워크플로"
        description="초안 작성부터 게시, 활성화, 실행까지 관리합니다."
        actions={
          <Button
            variant="contained"
            startIcon={<AddRounded />}
            onClick={() => setOpen(true)}
          >
            새 워크플로
          </Button>
        }
      />
      {query.error && (
        <Alert severity="error" sx={{ mb: 2 }}>
          워크플로 목록을 불러오지 못했습니다.
        </Alert>
      )}
      <TableContainer component={Paper}>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>이름</TableCell>
              <TableCell>상태</TableCell>
              <TableCell>활성 버전</TableCell>
              <TableCell>최근 실행</TableCell>
              <TableCell>수정 시각</TableCell>
              <TableCell align="right">열기</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {query.data?.items.map((item) => (
              <TableRow
                key={item.id}
                hover
                onDoubleClick={() => navigate(`/workflows/${item.id}`)}
              >
                <TableCell>
                  <Typography sx={{ fontWeight: 750 }}>{item.name}</Typography>
                  <Typography variant="body2" color="text.secondary">
                    {item.description || "설명 없음"}
                  </Typography>
                </TableCell>
                <TableCell>
                  <StatusChip status={item.enabled ? "active" : "inactive"} />
                </TableCell>
                <TableCell>
                  {item.activeVersion ? `v${item.activeVersion}` : "게시 전"}
                </TableCell>
                <TableCell>
                  <StatusChip status={item.lastExecutionStatus} />
                </TableCell>
                <TableCell>
                  {new Date(item.updatedAt).toLocaleString()}
                </TableCell>
                <TableCell align="right">
                  <Tooltip title="편집기 열기">
                    <IconButton
                      aria-label={`${item.name} 편집`}
                      onClick={() => navigate(`/workflows/${item.id}`)}
                    >
                      <EditRounded />
                    </IconButton>
                  </Tooltip>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        {!query.isLoading && !query.data?.items.length && (
          <Box sx={{ p: 6, textAlign: "center" }}>
            <Typography color="text.secondary">
              아직 워크플로가 없습니다.
            </Typography>
            <Button sx={{ mt: 2 }} onClick={() => setOpen(true)}>
              첫 워크플로 만들기
            </Button>
          </Box>
        )}
      </TableContainer>
      <Dialog
        open={open}
        onClose={() => setOpen(false)}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle>새 워크플로</DialogTitle>
        <DialogContent>
          {error && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {error}
            </Alert>
          )}
          <TextField
            label="이름"
            value={name}
            onChange={(e) => setName(e.target.value)}
            fullWidth
            required
            autoFocus
            sx={{ mt: 1 }}
          />
          <TextField
            label="설명"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            fullWidth
            multiline
            minRows={3}
            sx={{ mt: 2 }}
          />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpen(false)}>취소</Button>
          <Button
            variant="contained"
            disabled={!name.trim() || create.isPending}
            onClick={() => create.mutate()}
          >
            만들기
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
}
