import { createTheme } from "@mui/material/styles";

export const theme = createTheme({
  palette: {
    mode: "light",
    primary: {
      main: "#0b6b61",
      dark: "#064c45",
      light: "#d8f2ed",
      contrastText: "#fff",
    },
    secondary: { main: "#d46a1f" },
    background: { default: "#f5f7f7", paper: "#ffffff" },
    text: { primary: "#172423", secondary: "#526461" },
    success: { main: "#247a48" },
    warning: { main: "#b25d0b" },
    error: { main: "#b42318" },
  },
  shape: { borderRadius: 10 },
  typography: {
    fontFamily:
      'Pretendard, "Noto Sans KR", "Malgun Gothic", system-ui, -apple-system, sans-serif',
    fontSize: 16,
    htmlFontSize: 16,
    h1: { fontSize: "2rem", lineHeight: 1.25, fontWeight: 750 },
    h2: { fontSize: "1.5rem", lineHeight: 1.3, fontWeight: 730 },
    h3: { fontSize: "1.2rem", lineHeight: 1.4, fontWeight: 700 },
    body1: { fontSize: "1rem", lineHeight: 1.6 },
    body2: { fontSize: "0.925rem", lineHeight: 1.55 },
    button: { fontSize: "0.95rem", fontWeight: 700, textTransform: "none" },
  },
  components: {
    MuiButton: {
      defaultProps: { disableElevation: true },
      styleOverrides: { root: { minHeight: 40 } },
    },
    MuiIconButton: {
      styleOverrides: { root: { minWidth: 40, minHeight: 40 } },
    },
    MuiTextField: { defaultProps: { size: "small" } },
    MuiTableCell: {
      styleOverrides: {
        root: { fontSize: "0.925rem" },
        head: { fontWeight: 750, background: "#eef3f2" },
      },
    },
    MuiListItemButton: {
      styleOverrides: {
        root: {
          minHeight: 44,
          borderRadius: 8,
          marginInline: 8,
          marginBlock: 2,
        },
      },
    },
    MuiCssBaseline: {
      styleOverrides: {
        body: { minWidth: 320 },
        "*:focus-visible": { outline: "3px solid #f0a35c", outlineOffset: 2 },
        ".nav-scroll": {
          scrollbarWidth: "thin",
          scrollbarColor: "#5b8b84 transparent",
        },
        ".nav-scroll::-webkit-scrollbar": { width: 8 },
        ".nav-scroll::-webkit-scrollbar-track": {
          background: "transparent",
          marginBlock: 8,
        },
        ".nav-scroll::-webkit-scrollbar-thumb": {
          background: "#5b8b84",
          borderRadius: 8,
          border: "2px solid #083f3a",
        },
        ".nav-scroll::-webkit-scrollbar-thumb:hover": { background: "#8fb8b2" },
        ".profile-menu-scroll": {
          scrollbarWidth: "thin",
          scrollbarColor: "#7ba9a3 #edf4f3",
        },
        ".profile-menu-scroll::-webkit-scrollbar": { width: 8 },
        ".profile-menu-scroll::-webkit-scrollbar-track": {
          background: "#edf4f3",
        },
        ".profile-menu-scroll::-webkit-scrollbar-thumb": {
          background: "#7ba9a3",
          borderRadius: 8,
          border: "2px solid #edf4f3",
        },
      },
    },
  },
});
