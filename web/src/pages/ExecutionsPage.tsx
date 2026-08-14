import { useQuery } from "@tanstack/react-query";
import {
  IconButton,
  Paper,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Tooltip,
  Typography,
} from "@mui/material";
import OpenInNewRounded from "@mui/icons-material/OpenInNewRounded";
import { useNavigate } from "react-router-dom";
import { api } from "../api";
import type { Execution } from "../types";
import PageHeader from "../components/PageHeader";
import StatusChip from "../components/StatusChip";

export default function ExecutionsPage() {
  const navigate = useNavigate();
  const query = useQuery({
    queryKey: ["executions"],
    queryFn: () => api<{ items: Execution[] }>("/api/v1/executions/"),
    refetchInterval: 3000,
  });
  return (
    <>
      <PageHeader
        title="실행 모니터"
        description="실행 상태, 소요 시간, 트리거와 고정 버전을 추적합니다."
      />
      <TableContainer component={Paper}>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>워크플로</TableCell>
              <TableCell>상태</TableCell>
              <TableCell>트리거</TableCell>
              <TableCell>고정 버전</TableCell>
              <TableCell>시작 시각</TableCell>
              <TableCell>소요 시간</TableCell>
              <TableCell align="right">상세</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {query.data?.items.map((item) => {
              const start = item.startedAt
                ? new Date(item.startedAt)
                : new Date(item.createdAt);
              const end = item.finishedAt
                ? new Date(item.finishedAt)
                : new Date();
              return (
                <TableRow
                  key={item.id}
                  hover
                  onDoubleClick={() => navigate(`/executions/${item.id}`)}
                >
                  <TableCell>
                    <Typography sx={{ fontWeight: 750 }}>
                      {item.workflowName}
                    </Typography>
                    <Typography variant="caption" color="text.secondary">
                      {item.id.slice(0, 8)}
                    </Typography>
                  </TableCell>
                  <TableCell>
                    <StatusChip status={item.status} />
                  </TableCell>
                  <TableCell>{item.triggerType}</TableCell>
                  <TableCell>v{item.workflowVersion}</TableCell>
                  <TableCell>{start.toLocaleString()}</TableCell>
                  <TableCell>
                    {Math.max(
                      0,
                      Math.round((end.getTime() - start.getTime()) / 1000),
                    )}
                    초
                  </TableCell>
                  <TableCell align="right">
                    <Tooltip title="실행 상세">
                      <IconButton
                        onClick={() => navigate(`/executions/${item.id}`)}
                      >
                        <OpenInNewRounded />
                      </IconButton>
                    </Tooltip>
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      </TableContainer>
    </>
  );
}
