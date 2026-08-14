import { useQuery } from "@tanstack/react-query";
import {
  Alert,
  Card,
  CardContent,
  Grid,
  LinearProgress,
  Typography,
} from "@mui/material";
import { api } from "../api";
import PageHeader from "../components/PageHeader";
type Health = {
  database: string;
  readyNodeRuns: number;
  waitingNodeRuns: number;
  pendingOutbox: number;
  overdueTimers: number;
};
export default function SystemPage() {
  const query = useQuery({
    queryKey: ["admin-health"],
    queryFn: () => api<Health>("/api/v1/admin/health"),
    refetchInterval: 5000,
  });
  const data = query.data;
  const metrics = [
    ["READY 노드", data?.readyNodeRuns || 0],
    ["대기 노드", data?.waitingNodeRuns || 0],
    ["미발행 아웃박스", data?.pendingOutbox || 0],
    ["기한 초과 타이머", data?.overdueTimers || 0],
  ];
  return (
    <>
      <PageHeader
        title="시스템 상태"
        description="PostgreSQL 실행 큐, 아웃박스와 내구 타이머를 점검합니다."
      />
      {query.isLoading && <LinearProgress sx={{ mb: 2 }} />}
      <Alert
        severity={data?.database === "connected" ? "success" : "error"}
        sx={{ mb: 2 }}
      >
        PostgreSQL: {data?.database || "확인 중"}
      </Alert>
      <Grid container spacing={2}>
        {metrics.map(([label, value]) => (
          <Grid key={label} size={{ xs: 12, sm: 6, lg: 3 }}>
            <Card>
              <CardContent>
                <Typography color="text.secondary">{label}</Typography>
                <Typography sx={{ fontSize: 32, fontWeight: 800, mt: 1 }}>
                  {value}
                </Typography>
              </CardContent>
            </Card>
          </Grid>
        ))}
      </Grid>
    </>
  );
}
