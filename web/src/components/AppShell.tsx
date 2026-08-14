import { useEffect, useMemo, useState } from "react";
import {
  Avatar,
  Box,
  Divider,
  Drawer,
  IconButton,
  List,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Menu,
  MenuItem,
  Toolbar,
  Tooltip,
  Typography,
  useMediaQuery,
} from "@mui/material";
import { useTheme } from "@mui/material/styles";
import DashboardRounded from "@mui/icons-material/DashboardRounded";
import AccountTreeRounded from "@mui/icons-material/AccountTreeRounded";
import PlayCircleRounded from "@mui/icons-material/PlayCircleRounded";
import VpnKeyRounded from "@mui/icons-material/VpnKeyRounded";
import FactCheckRounded from "@mui/icons-material/FactCheckRounded";
import SmartToyRounded from "@mui/icons-material/SmartToyRounded";
import ManageAccountsRounded from "@mui/icons-material/ManageAccountsRounded";
import AdminPanelSettingsRounded from "@mui/icons-material/AdminPanelSettingsRounded";
import SettingsRounded from "@mui/icons-material/SettingsRounded";
import PeopleRounded from "@mui/icons-material/PeopleRounded";
import HistoryRounded from "@mui/icons-material/HistoryRounded";
import MonitorHeartRounded from "@mui/icons-material/MonitorHeartRounded";
import MenuRounded from "@mui/icons-material/MenuRounded";
import LogoutRounded from "@mui/icons-material/LogoutRounded";
import InfoOutlined from "@mui/icons-material/InfoOutlined";
import CloseRounded from "@mui/icons-material/CloseRounded";
import { Link, Outlet, useLocation, useNavigate } from "react-router-dom";
import { api } from "../api";
import type { AuthConfig, User } from "../types";

const drawerWidth = 274;
type NavItem = {
  label: string;
  path: string;
  icon: React.ReactNode;
  admin?: boolean;
};
const items: NavItem[] = [
  { label: "대시보드", path: "/", icon: <DashboardRounded /> },
  { label: "워크플로", path: "/workflows", icon: <AccountTreeRounded /> },
  { label: "실행 모니터", path: "/executions", icon: <PlayCircleRounded /> },
  { label: "자격증명", path: "/credentials", icon: <VpnKeyRounded /> },
  { label: "검토 및 승인", path: "/reviews", icon: <FactCheckRounded /> },
  { label: "AI 플레이그라운드", path: "/ai", icon: <SmartToyRounded /> },
  {
    label: "개인 설정",
    path: "/personal/preferences",
    icon: <ManageAccountsRounded />,
  },
  { label: "내 API 키", path: "/personal/keys", icon: <VpnKeyRounded /> },
  {
    label: "서비스 설정",
    path: "/admin/settings",
    icon: <SettingsRounded />,
    admin: true,
  },
  {
    label: "사용자 관리",
    path: "/admin/users",
    icon: <PeopleRounded />,
    admin: true,
  },
  {
    label: "감사 로그",
    path: "/admin/audit",
    icon: <HistoryRounded />,
    admin: true,
  },
  {
    label: "시스템 상태",
    path: "/admin/system",
    icon: <MonitorHeartRounded />,
    admin: true,
  },
];

export default function AppShell({
  user,
  config,
  onLogout,
}: {
  user: User;
  config: AuthConfig;
  onLogout: () => void;
}) {
  const theme = useTheme();
  const desktop = useMediaQuery(theme.breakpoints.up("lg"));
  const [mobileOpen, setMobileOpen] = useState(false);
  const [profileAnchor, setProfileAnchor] = useState<HTMLElement | null>(null);
  const location = useLocation();
  const navigate = useNavigate();
  const admin = user.role === "platform_admin" || user.role === "tenant_admin";
  const visibleItems = useMemo(
    () => items.filter((x) => !x.admin || admin),
    [admin],
  );
  useEffect(() => {
    if (location.pathname !== "/login")
      localStorage.setItem(
        "ssak:last-path",
        location.pathname + location.search,
      );
  }, [location]);
  const selected = (path: string) =>
    path === "/"
      ? location.pathname === "/"
      : location.pathname.startsWith(path);
  const logout = async () => {
    try {
      await api("/auth/logout", { method: "POST" });
    } finally {
      setProfileAnchor(null);
      onLogout();
      navigate("/login", { replace: true });
    }
  };
  const nav = (
    <Box
      sx={{
        height: "100%",
        display: "flex",
        flexDirection: "column",
        bgcolor: "#083f3a",
        color: "white",
      }}
    >
      <Toolbar sx={{ minHeight: 72, px: 2.5, display: "flex", gap: 1.5 }}>
        <Box
          sx={{
            width: 36,
            height: 36,
            bgcolor: "#ff9f57",
            color: "#15302d",
            borderRadius: 2,
            display: "grid",
            placeItems: "center",
            fontWeight: 900,
          }}
        >
          S
        </Box>
        <Typography
          sx={{ fontSize: 24, fontWeight: 850, letterSpacing: -0.7, flex: 1 }}
        >
          ssak
        </Typography>
        {!desktop && (
          <IconButton
            aria-label="메뉴 닫기"
            onClick={() => setMobileOpen(false)}
            sx={{ color: "white" }}
          >
            <CloseRounded />
          </IconButton>
        )}
      </Toolbar>
      <Divider sx={{ borderColor: "rgba(255,255,255,.12)" }} />
      <Box className="nav-scroll" sx={{ overflowY: "auto", flex: 1, py: 1.5 }}>
        <List disablePadding>
          {visibleItems.map((item, index) => (
            <Box key={item.path}>
              {item.admin &&
                (index === 0 || !visibleItems[index - 1]?.admin) && (
                  <>
                    <Divider
                      sx={{
                        my: 1.5,
                        mx: 2,
                        borderColor: "rgba(255,255,255,.14)",
                      }}
                    />
                    <Typography
                      variant="caption"
                      sx={{
                        display: "flex",
                        alignItems: "center",
                        gap: 1,
                        px: 2.5,
                        py: 0.75,
                        color: "#9cc5bf",
                        fontWeight: 750,
                        letterSpacing: 0.7,
                      }}
                    >
                      <AdminPanelSettingsRounded fontSize="small" />
                      서비스 관리자
                    </Typography>
                  </>
                )}
              <ListItemButton
                component={Link}
                to={item.path}
                selected={selected(item.path)}
                onClick={() => setMobileOpen(false)}
                sx={{
                  color: "#dcebe8",
                  "& .MuiListItemIcon-root": { color: "inherit" },
                  "&.Mui-selected": {
                    bgcolor: "#d7f0eb",
                    color: "#064c45",
                    "&:hover": { bgcolor: "#c8e7e1" },
                  },
                  "&:hover": { bgcolor: "rgba(255,255,255,.09)" },
                }}
              >
                <ListItemIcon sx={{ minWidth: 42 }}>{item.icon}</ListItemIcon>
                <ListItemText
                  primary={item.label}
                  slotProps={{
                    primary: {
                      sx: { fontWeight: selected(item.path) ? 750 : 550 },
                    },
                  }}
                />
              </ListItemButton>
            </Box>
          ))}
        </List>
      </Box>
      <Divider sx={{ borderColor: "rgba(255,255,255,.12)" }} />
      <Box sx={{ p: 1.5 }}>
        <ListItemButton
          onClick={(e) => setProfileAnchor(e.currentTarget)}
          aria-haspopup="menu"
          aria-expanded={Boolean(profileAnchor)}
          sx={{ m: 0, color: "white" }}
        >
          <Avatar
            sx={{
              width: 38,
              height: 38,
              bgcolor: "#ff9f57",
              color: "#173d38",
              fontWeight: 800,
            }}
          >
            {user.displayName.slice(0, 1).toUpperCase()}
          </Avatar>
          <ListItemText
            sx={{ ml: 1.5 }}
            primary={user.displayName}
            secondary={user.role}
            slotProps={{
              primary: { noWrap: true, sx: { fontWeight: 700 } },
              secondary: {
                noWrap: true,
                sx: { color: "#9cc5bf", fontSize: 13 },
              },
            }}
          />
        </ListItemButton>
      </Box>
    </Box>
  );
  return (
    <Box sx={{ display: "flex", minHeight: "100vh" }}>
      <Box
        component="nav"
        sx={{ width: { lg: drawerWidth }, flexShrink: { lg: 0 } }}
        aria-label="주 메뉴"
      >
        {desktop ? (
          <Drawer
            variant="permanent"
            open
            sx={{ "& .MuiDrawer-paper": { width: drawerWidth, border: 0 } }}
          >
            {nav}
          </Drawer>
        ) : (
          <Drawer
            variant="temporary"
            open={mobileOpen}
            onClose={() => setMobileOpen(false)}
            ModalProps={{ keepMounted: true }}
            sx={{ "& .MuiDrawer-paper": { width: drawerWidth, border: 0 } }}
          >
            {nav}
          </Drawer>
        )}
      </Box>
      <Box component="main" sx={{ flex: 1, minWidth: 0 }}>
        <Toolbar
          sx={{
            display: { lg: "none" },
            bgcolor: "white",
            borderBottom: "1px solid",
            borderColor: "divider",
            px: 2,
          }}
        >
          <IconButton
            aria-label="메뉴 열기"
            onClick={() => setMobileOpen(true)}
          >
            <MenuRounded />
          </IconButton>
          <Typography sx={{ ml: 1, fontWeight: 800 }}>
            {config.serviceName}
          </Typography>
        </Toolbar>
        <Box sx={{ p: { xs: 2, sm: 3, xl: 4 }, maxWidth: 1680, mx: "auto" }}>
          <Outlet context={{ user, config }} />
        </Box>
      </Box>
      <Menu
        anchorEl={profileAnchor}
        open={Boolean(profileAnchor)}
        onClose={() => setProfileAnchor(null)}
        anchorOrigin={{ vertical: "top", horizontal: "right" }}
        transformOrigin={{ vertical: "bottom", horizontal: "right" }}
        slotProps={{
          paper: {
            className: "profile-menu-scroll",
            sx: {
              minWidth: 260,
              mb: 1,
              maxHeight: "min(420px, calc(100vh - 32px))",
              overflowY: "auto",
              bgcolor: "background.paper",
              border: "1px solid",
              borderColor: "divider",
              boxShadow: "0 16px 40px rgba(5, 45, 40, .22)",
            },
          },
        }}
      >
        <Box sx={{ px: 2, py: 1.5 }}>
          <Typography sx={{ fontWeight: 750 }}>{user.displayName}</Typography>
          <Typography variant="body2" color="text.secondary">
            {user.email || user.username}
          </Typography>
        </Box>
        <Divider />
        <MenuItem
          onClick={() => {
            setProfileAnchor(null);
            navigate("/personal/preferences");
          }}
        >
          <ManageAccountsRounded fontSize="small" sx={{ mr: 1.5 }} />
          개인 설정
        </MenuItem>
        <Tooltip title="현재 서비스 빌드 버전">
          <MenuItem disabled sx={{ opacity: "1!important" }}>
            <InfoOutlined fontSize="small" sx={{ mr: 1.5 }} />
            ssak v{config.version.replace(/^v/, "")}
          </MenuItem>
        </Tooltip>
        <Divider />
        <MenuItem onClick={logout} sx={{ color: "error.main" }}>
          <LogoutRounded fontSize="small" sx={{ mr: 1.5 }} />
          로그아웃
        </MenuItem>
      </Menu>
    </Box>
  );
}
