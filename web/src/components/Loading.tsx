import { Box, CircularProgress, Typography } from "@mui/material";
export default function Loading({ label = "불러오는 중" }: { label?: string }) {
  return (
    <Box
      sx={{
        minHeight: 240,
        display: "grid",
        placeContent: "center",
        justifyItems: "center",
        gap: 1,
      }}
    >
      <CircularProgress size={32} />
      <Typography color="text.secondary">{label}</Typography>
    </Box>
  );
}
