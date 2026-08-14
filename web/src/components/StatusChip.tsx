import { Chip } from "@mui/material";
const colors: Record<
  string,
  "default" | "success" | "error" | "warning" | "info"
> = {
  SUCCEEDED: "success",
  RUNNING: "info",
  READY: "info",
  LEASED: "info",
  WAITING: "warning",
  FAILED: "error",
  TIMED_OUT: "error",
  CANCELED: "default",
  SKIPPED: "default",
  PENDING: "default",
  QUEUED: "default",
  approved: "success",
  rejected: "error",
  pending: "warning",
  active: "success",
};
export default function StatusChip({ status }: { status?: string }) {
  const value = status || "없음";
  return (
    <Chip
      label={value}
      color={colors[value] || "default"}
      size="small"
      variant={
        value === "SUCCEEDED" || value === "approved" || value === "active"
          ? "filled"
          : "outlined"
      }
      sx={{ fontWeight: 700 }}
    />
  );
}
