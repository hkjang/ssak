import { Button, Paper, Typography } from "@mui/material";
import { Link } from "react-router-dom";
export default function NotFoundPage() {
  return (
    <Paper sx={{ p: 5, textAlign: "center" }}>
      <Typography variant="h1">화면을 찾을 수 없습니다</Typography>
      <Typography color="text.secondary" sx={{ my: 2 }}>
        주소를 확인하거나 대시보드로 돌아가세요.
      </Typography>
      <Button component={Link} to="/" variant="contained">
        대시보드
      </Button>
    </Paper>
  );
}
