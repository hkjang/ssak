import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Dialog,
  DialogContent,
  DialogTitle,
  Divider,
  Grid,
  IconButton,
  Paper,
  Tab,
  Tabs,
  Typography,
} from "@mui/material";
import ArrowBackRounded from "@mui/icons-material/ArrowBackRounded";
import CancelRounded from "@mui/icons-material/CancelRounded";
import ReplayRounded from "@mui/icons-material/ReplayRounded";
import CloseRounded from "@mui/icons-material/CloseRounded";
import LinkRounded from "@mui/icons-material/LinkRounded";
import ContentCopyRounded from "@mui/icons-material/ContentCopyRounded";
import { Link, useNavigate, useParams } from "react-router-dom";
import { api } from "../api";
import type { Execution, NodeRun } from "../types";
import Loading from "../components/Loading";
import StatusChip from "../components/StatusChip";

function JSONView({ value }: { value: unknown }) {
  return (
    <Box
      component="pre"
      sx={{
        m: 0,
        p: 2,
        bgcolor: "#12211f",
        color: "#d9eee9",
        borderRadius: 1.5,
        overflow: "auto",
        maxHeight: 420,
        fontSize: 14,
        lineHeight: 1.55,
        whiteSpace: "pre-wrap",
        overflowWrap: "anywhere",
      }}
    >
      {JSON.stringify(value, null, 2)}
    </Box>
  );
}
export default function ExecutionDetailPage() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const client = useQueryClient();
  const [selection, setSelection] = useState<NodeRun>();
  const [callbackURL, setCallbackURL] = useState("");
  const [tab, setTab] = useState(0);
  const detail = useQuery({
    queryKey: ["execution", id],
    queryFn: () => api<Execution>(`/api/v1/executions/${id}`),
    refetchInterval: (q) =>
      ["RUNNING", "QUEUED", "WAITING"].includes(q.state.data?.status || "")
        ? 2000
        : false,
  });
  const runs = useQuery({
    queryKey: ["execution-runs", id],
    queryFn: () =>
      api<{ items: NodeRun[] }>(`/api/v1/executions/${id}/node-runs`),
    refetchInterval: 2000,
  });
  useEffect(() => {
    if (!id) return;
    const stream = new EventSource(`/api/v1/executions/${id}/events`);
    stream.onmessage = () => {
      client.invalidateQueries({ queryKey: ["execution", id] });
      client.invalidateQueries({ queryKey: ["execution-runs", id] });
    };
    [
      "node.running",
      "node.succeeded",
      "node.failed",
      "node.waiting",
      "execution.finished",
    ].forEach((type) =>
      stream.addEventListener(type, () => {
        client.invalidateQueries({ queryKey: ["execution", id] });
        client.invalidateQueries({ queryKey: ["execution-runs", id] });
      }),
    );
    return () => stream.close();
  }, [id, client]);
  if (detail.isLoading) return <Loading />;
  if (!detail.data)
    return <Alert severity="error">실행을 찾을 수 없습니다.</Alert>;
  const item = detail.data;
  const cancel = async () => {
    await api(`/api/v1/executions/${id}:cancel`, { method: "POST" });
    client.invalidateQueries({ queryKey: ["execution", id] });
  };
  const retry = async () => {
    const next = await api<Execution>(`/api/v1/executions/${id}:retry`, {
      method: "POST",
    });
    navigate(`/executions/${next.id}`);
  };
  return (
    <>
      <Box
        sx={{
          display: "flex",
          gap: 1,
          alignItems: "center",
          mb: 2,
          flexWrap: "wrap",
        }}
      >
        <Button
          component={Link}
          to="/executions"
          startIcon={<ArrowBackRounded />}
        >
          목록
        </Button>
        <Box sx={{ flex: 1 }} />
        <Button
          color="error"
          startIcon={<CancelRounded />}
          disabled={!["RUNNING", "QUEUED", "WAITING"].includes(item.status)}
          onClick={cancel}
        >
          취소
        </Button>
        <Button
          variant="contained"
          startIcon={<ReplayRounded />}
          disabled={!["FAILED", "TIMED_OUT"].includes(item.status)}
          onClick={retry}
        >
          실패 지점 재시도
        </Button>
      </Box>
      <Paper sx={{ p: 3, mb: 2.5 }}>
        <Box
          sx={{
            display: "flex",
            alignItems: "center",
            gap: 2,
            flexWrap: "wrap",
          }}
        >
          <Box sx={{ flex: 1 }}>
            <Typography variant="h1">{item.workflowName}</Typography>
            <Typography color="text.secondary">
              실행 {item.id} · 고정 버전 v{item.workflowVersion}
            </Typography>
          </Box>
          <StatusChip status={item.status} />
        </Box>
        <Grid container spacing={2} sx={{ mt: 1 }}>
          {[
            ["트리거", item.triggerType],
            [
              "시작",
              new Date(item.startedAt || item.createdAt).toLocaleString(),
            ],
            [
              "종료",
              item.finishedAt
                ? new Date(item.finishedAt).toLocaleString()
                : "-",
            ],
            ["상위 실행", item.parentExecutionId || "-"],
          ].map(([label, value]) => (
            <Grid key={label} size={{ xs: 6, md: 3 }}>
              <Typography variant="body2" color="text.secondary">
                {label}
              </Typography>
              <Typography sx={{ overflowWrap: "anywhere", fontWeight: 650 }}>
                {value}
              </Typography>
            </Grid>
          ))}
        </Grid>
      </Paper>
      <Typography variant="h2" sx={{ mb: 1.5 }}>
        노드 진행 상태
      </Typography>
      <Grid container spacing={1.5}>
        {runs.data?.items.map((run) => (
          <Grid key={run.id} size={{ xs: 12, sm: 6, lg: 4, xl: 3 }}>
            <Card
              variant="outlined"
                onClick={() => { setSelection(run); setCallbackURL(""); }}
              sx={{
                cursor: "pointer",
                "&:hover": { borderColor: "primary.main", boxShadow: 2 },
              }}
            >
              <CardContent>
                <Box sx={{ display: "flex", alignItems: "center", gap: 1 }}>
                  <Typography sx={{ flex: 1, fontWeight: 750 }}>
                    {run.nodeId}
                  </Typography>
                  <StatusChip status={run.status} />
                </Box>
                <Typography
                  variant="body2"
                  color="text.secondary"
                  sx={{ mt: 1 }}
                >
                  시도 {run.attempt}회 {run.leaseOwner && `· ${run.leaseOwner}`}
                </Typography>
              </CardContent>
            </Card>
          </Grid>
        ))}
      </Grid>
      {item.error && (
        <Alert severity="error" sx={{ mt: 2 }}>
          <JSONView value={item.error} />
        </Alert>
      )}
      <Dialog
        open={!!selection}
        onClose={() => setSelection(undefined)}
        fullWidth
        maxWidth="md"
      >
        <DialogTitle sx={{ display: "flex", alignItems: "center" }}>
          <Box sx={{ flex: 1 }}>노드 실행 상세 · {selection?.nodeId}</Box>
          <IconButton onClick={() => setSelection(undefined)}>
            <CloseRounded />
          </IconButton>
        </DialogTitle>
        <Divider />
        <Tabs value={tab} onChange={(_, value) => setTab(value)} sx={{ px: 2 }}>
          <Tab label="입력" />
          <Tab label="출력" />
          <Tab label="오류" />
        </Tabs>
        <DialogContent>
          {selection?.status === "WAITING" && selection.nodeType === "control.callback" && (
            <Alert severity="info" sx={{ mb: 2 }} action={callbackURL ? <IconButton aria-label="콜백 URL 복사" onClick={() => navigator.clipboard.writeText(callbackURL)}><ContentCopyRounded /></IconButton> : undefined}>
              {callbackURL ? <Typography component="code" sx={{ overflowWrap: "anywhere" }}>{callbackURL}</Typography> : <Button startIcon={<LinkRounded />} onClick={async () => { const result=await api<{callbackUrl:string}>(`/api/v1/executions/node-runs/${selection.id}:callback-token`,{method:"POST"});setCallbackURL(result.callbackUrl) }}>일회성 콜백 URL 발급</Button>}
            </Alert>
          )}
          {tab === 0 && <JSONView value={selection?.input} />}{" "}
          {tab === 1 && <JSONView value={selection?.output} />}{" "}
          {tab === 2 && <JSONView value={selection?.error} />}
        </DialogContent>
      </Dialog>
    </>
  );
}
