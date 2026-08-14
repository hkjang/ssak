import { useQuery } from "@tanstack/react-query";
import {
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  Grid,
  LinearProgress,
  Paper,
  Stack,
  Typography,
} from "@mui/material";
import AddRounded from "@mui/icons-material/AddRounded";
import ArrowForwardRounded from "@mui/icons-material/ArrowForwardRounded";
import AccountTreeRounded from "@mui/icons-material/AccountTreeRounded";
import PlayCircleRounded from "@mui/icons-material/PlayCircleRounded";
import CheckCircleRounded from "@mui/icons-material/CheckCircleRounded";
import ErrorRounded from "@mui/icons-material/ErrorRounded";
import { Link } from "react-router-dom";
import { api } from "../api";
import type { Execution, WorkflowSummary } from "../types";
import PageHeader from "../components/PageHeader";
import StatusChip from "../components/StatusChip";

export default function DashboardPage() {
  const workflows = useQuery({
    queryKey: ["workflows"],
    queryFn: () => api<{ items: WorkflowSummary[] }>("/api/v1/workflows/"),
  });
  const executions = useQuery({
    queryKey: ["executions"],
    queryFn: () => api<{ items: Execution[] }>("/api/v1/executions/"),
    refetchInterval: 5000,
  });
  const runs = executions.data?.items || [];
  const flows = workflows.data?.items || [];
  const cards = [
    {
      label: "전체 워크플로",
      value: flows.length,
      icon: <AccountTreeRounded />,
      color: "#0b6b61",
    },
    {
      label: "실행 중",
      value: runs.filter((x) =>
        ["RUNNING", "QUEUED", "WAITING"].includes(x.status),
      ).length,
      icon: <PlayCircleRounded />,
      color: "#1769aa",
    },
    {
      label: "최근 성공",
      value: runs.filter((x) => x.status === "SUCCEEDED").length,
      icon: <CheckCircleRounded />,
      color: "#247a48",
    },
    {
      label: "확인 필요",
      value: runs.filter((x) => ["FAILED", "TIMED_OUT"].includes(x.status))
        .length,
      icon: <ErrorRounded />,
      color: "#b42318",
    },
  ];
  return (
    <>
      <PageHeader
        title="대시보드"
        description="자동화 흐름과 최근 실행 상태를 한눈에 확인합니다."
        actions={
          <Button
            component={Link}
            to="/workflows"
            variant="contained"
            startIcon={<AddRounded />}
          >
            워크플로 만들기
          </Button>
        }
      />
      {workflows.isLoading && <LinearProgress sx={{ mb: 2 }} />}
      <Grid container spacing={2.5}>
        {cards.map((card) => (
          <Grid key={card.label} size={{ xs: 12, sm: 6, xl: 3 }}>
            <Card>
              <CardContent
                sx={{ display: "flex", alignItems: "center", gap: 2.5 }}
              >
                <Box
                  sx={{
                    width: 52,
                    height: 52,
                    display: "grid",
                    placeItems: "center",
                    borderRadius: 2.5,
                    color: "white",
                    bgcolor: card.color,
                  }}
                >
                  {card.icon}
                </Box>
                <Box>
                  <Typography color="text.secondary">{card.label}</Typography>
                  <Typography sx={{ fontSize: 30, fontWeight: 800 }}>
                    {card.value}
                  </Typography>
                </Box>
              </CardContent>
            </Card>
          </Grid>
        ))}
      </Grid>
      <Grid container spacing={2.5} sx={{ mt: 0.5 }}>
        <Grid size={{ xs: 12, lg: 7 }}>
          <Paper sx={{ p: 2.5 }}>
            <Box
              sx={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                mb: 2,
              }}
            >
              <Typography variant="h2">최근 실행</Typography>
              <Button
                component={Link}
                to="/executions"
                endIcon={<ArrowForwardRounded />}
              >
                전체 보기
              </Button>
            </Box>
            <Stack
              divider={
                <Box sx={{ borderTop: "1px solid", borderColor: "divider" }} />
              }
            >
              {runs.slice(0, 7).map((run) => (
                <Box
                  component={Link}
                  to={`/executions/${run.id}`}
                  key={run.id}
                  sx={{
                    py: 1.5,
                    px: 1,
                    display: "flex",
                    alignItems: "center",
                    gap: 2,
                    textDecoration: "none",
                    color: "inherit",
                    borderRadius: 1,
                    "&:hover": { bgcolor: "action.hover" },
                  }}
                >
                  <Box sx={{ flex: 1, minWidth: 0 }}>
                    <Typography sx={{ fontWeight: 700 }} noWrap>
                      {run.workflowName}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      v{run.workflowVersion} ·{" "}
                      {new Date(run.createdAt).toLocaleString()}
                    </Typography>
                  </Box>
                  <StatusChip status={run.status} />
                </Box>
              ))}
              {!runs.length && (
                <Typography
                  color="text.secondary"
                  sx={{ py: 4, textAlign: "center" }}
                >
                  아직 실행 이력이 없습니다.
                </Typography>
              )}
            </Stack>
          </Paper>
        </Grid>
        <Grid size={{ xs: 12, lg: 5 }}>
          <Paper sx={{ p: 2.5 }}>
            <Typography variant="h2" sx={{ mb: 2 }}>
              활성 워크플로
            </Typography>
            <Stack spacing={1.25}>
              {flows.slice(0, 7).map((flow) => (
                <Box
                  component={Link}
                  to={`/workflows/${flow.id}`}
                  key={flow.id}
                  sx={{
                    display: "flex",
                    gap: 1.5,
                    alignItems: "center",
                    p: 1.25,
                    textDecoration: "none",
                    color: "inherit",
                    border: "1px solid",
                    borderColor: "divider",
                    borderRadius: 1.5,
                    "&:hover": {
                      borderColor: "primary.main",
                      bgcolor: "primary.50",
                    },
                  }}
                >
                  <Box sx={{ flex: 1, minWidth: 0 }}>
                    <Typography sx={{ fontWeight: 700 }} noWrap>
                      {flow.name}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      {flow.activeVersion
                        ? `활성 v${flow.activeVersion}`
                        : "게시 전"}
                    </Typography>
                  </Box>
                  <Chip
                    label={flow.enabled ? "활성" : "비활성"}
                    color={flow.enabled ? "success" : "default"}
                    size="small"
                  />
                </Box>
              ))}
            </Stack>
          </Paper>
        </Grid>
      </Grid>
    </>
  );
}
