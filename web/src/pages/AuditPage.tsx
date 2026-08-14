import { useQuery } from "@tanstack/react-query";
import {
  Paper,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Typography,
} from "@mui/material";
import { api } from "../api";
import PageHeader from "../components/PageHeader";
type Audit = {
  id: number;
  action: string;
  targetType: string;
  targetId?: string;
  details: unknown;
  traceId: string;
  createdAt: string;
  actor: string;
};
export default function AuditPage() {
  const query = useQuery({
    queryKey: ["audit"],
    queryFn: () => api<{ items: Audit[] }>("/api/v1/admin/audit"),
  });
  return (
    <>
      <PageHeader
        title="감사 로그"
        description="게시, 실행, 키 회전, 권한 및 설정 변경을 추가 전용 기록으로 확인합니다."
      />
      <TableContainer component={Paper}>
        <Table>
          <TableHead>
            <TableRow>
              <TableCell>시각</TableCell>
              <TableCell>행위</TableCell>
              <TableCell>사용자</TableCell>
              <TableCell>대상</TableCell>
              <TableCell>추적 ID</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {query.data?.items.map((item) => (
              <TableRow key={item.id}>
                <TableCell>
                  {new Date(item.createdAt).toLocaleString()}
                </TableCell>
                <TableCell>
                  <Typography sx={{ fontWeight: 700 }}>
                    {item.action}
                  </Typography>
                </TableCell>
                <TableCell>{item.actor}</TableCell>
                <TableCell>
                  {item.targetType} {item.targetId?.slice(0, 12)}
                </TableCell>
                <TableCell>
                  <Typography component="code" variant="caption">
                    {item.traceId.slice(0, 16)}
                  </Typography>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableContainer>
    </>
  );
}
