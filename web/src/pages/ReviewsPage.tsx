import { useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Button,
  Paper,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Typography,
} from "@mui/material";
import CheckRounded from "@mui/icons-material/CheckRounded";
import CloseRounded from "@mui/icons-material/CloseRounded";
import { api, jsonBody } from "../api";
import PageHeader from "../components/PageHeader";
import StatusChip from "../components/StatusChip";
type Review = {
  id: string;
  resourceType: string;
  resourceId: string;
  status: string;
  comment?: string;
  createdAt: string;
  decidedAt?: string;
  requestedBy: string;
};
export default function ReviewsPage() {
  const client = useQueryClient();
  const query = useQuery({
    queryKey: ["reviews"],
    queryFn: () => api<{ items: Review[] }>("/api/v1/reviews"),
    refetchInterval: 5000,
  });
  const decide = async (id: string, decision: string) => {
    const comment =
      prompt(decision === "approved" ? "승인 의견 (선택)" : "반려 사유") || "";
    await api(`/api/v1/reviews/${id}:decide`, {
      method: "POST",
      body: jsonBody({ decision, comment }),
    });
    client.invalidateQueries({ queryKey: ["reviews"] });
  };
  return (
    <>
      <PageHeader
        title="검토 및 승인"
        description="관리자가 승인 프로세스를 활성화한 경우에만 요청이 생성됩니다."
      />
      <TableContainer component={Paper}>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>유형</TableCell>
              <TableCell>대상</TableCell>
              <TableCell>요청자</TableCell>
              <TableCell>요청 시각</TableCell>
              <TableCell>상태</TableCell>
              <TableCell align="right">처리</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {query.data?.items.map((item) => (
              <TableRow key={item.id}>
                <TableCell>
                  {item.resourceType === "workflow_publish"
                    ? "워크플로 게시"
                    : item.resourceType === "credential_share"
                      ? "자격증명 공유"
                      : "실행 승인"}
                </TableCell>
                <TableCell>
                  <Typography component="code" variant="body2">
                    {item.resourceId.slice(0, 12)}
                  </Typography>
                </TableCell>
                <TableCell>{item.requestedBy}</TableCell>
                <TableCell>
                  {new Date(item.createdAt).toLocaleString()}
                </TableCell>
                <TableCell>
                  <StatusChip status={item.status} />
                </TableCell>
                <TableCell align="right">
                  <Button
                    color="success"
                    startIcon={<CheckRounded />}
                    disabled={item.status !== "pending"}
                    onClick={() => decide(item.id, "approved")}
                  >
                    승인
                  </Button>
                  <Button
                    color="error"
                    startIcon={<CloseRounded />}
                    disabled={item.status !== "pending"}
                    onClick={() => decide(item.id, "rejected")}
                  >
                    반려
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableContainer>
    </>
  );
}
