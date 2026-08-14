import { useRef, useState } from "react";
import {
  Alert,
  Box,
  Button,
  Paper,
  Slider,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import SendRounded from "@mui/icons-material/SendRounded";
import StopRounded from "@mui/icons-material/StopRounded";
import PageHeader from "../components/PageHeader";

type Message = { role: "user" | "assistant"; content: string };
export default function AIPage() {
  const [input, setInput] = useState("");
  const [messages, setMessages] = useState<Message[]>([]);
  const [maxTokens, setMaxTokens] = useState(4096);
  const [streaming, setStreaming] = useState(false);
  const [error, setError] = useState("");
  const controller = useRef<AbortController | undefined>(undefined);
  const send = async () => {
    if (!input.trim() || streaming) return;
    const next = [...messages, { role: "user" as const, content: input }];
    setMessages([...next, { role: "assistant", content: "" }]);
    setInput("");
    setError("");
    setStreaming(true);
    controller.current = new AbortController();
    try {
      const response = await fetch("/api/v1/ai/chat", {
        method: "POST",
        headers: { "Content-Type": "application/json", "X-SSAK-Request": "1" },
        body: JSON.stringify({ messages: next, maxTokens }),
        signal: controller.current.signal,
      });
      if (!response.ok) {
        const payload = await response.json();
        throw new Error(payload.error?.message || "AI 요청에 실패했습니다.");
      }
      const reader = response.body?.getReader();
      if (!reader) throw new Error("스트리밍 응답을 읽을 수 없습니다.");
      const decoder = new TextDecoder();
      let buffer = "";
      let full = "";
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split("\n");
        buffer = lines.pop() || "";
        for (const line of lines) {
          if (!line.startsWith("data:")) continue;
          const data = line.slice(5).trim();
          if (data === "[DONE]") continue;
          try {
            const chunk = JSON.parse(data);
            const token =
              chunk.choices?.[0]?.delta?.content ||
              chunk.choices?.[0]?.text ||
              "";
            full += token;
            setMessages([...next, { role: "assistant", content: full }]);
          } catch {
            /* non JSON SSE line */
          }
        }
      }
    } catch (reason) {
      if ((reason as Error).name !== "AbortError")
        setError((reason as Error).message);
    } finally {
      setStreaming(false);
    }
  };
  return (
    <>
      <PageHeader
        title="AI 플레이그라운드"
        description="관리자가 설정한 OpenAI 호환 API를 기본 스트리밍 방식으로 호출합니다."
      />
      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: { xs: "1fr", lg: "1fr 300px" },
          gap: 2.5,
        }}
      >
        <Paper
          sx={{
            p: 2.5,
            minHeight: 560,
            display: "flex",
            flexDirection: "column",
          }}
        >
          {error && (
            <Alert severity="error" sx={{ mb: 2 }}>
              {error}
            </Alert>
          )}
          <Stack spacing={2} sx={{ flex: 1, mb: 2 }}>
            {messages.map((message, index) => (
              <Box
                key={index}
                sx={{
                  alignSelf:
                    message.role === "user" ? "flex-end" : "flex-start",
                  maxWidth: "85%",
                  bgcolor: message.role === "user" ? "primary.main" : "#edf3f2",
                  color: message.role === "user" ? "white" : "text.primary",
                  p: 1.5,
                  borderRadius: 2,
                  whiteSpace: "pre-wrap",
                }}
              >
                <Typography>{message.content || "● ● ●"}</Typography>
              </Box>
            ))}
            {!messages.length && (
              <Box
                sx={{
                  display: "grid",
                  placeItems: "center",
                  flex: 1,
                  textAlign: "center",
                }}
              >
                <Box>
                  <Typography variant="h2">무엇을 자동화할까요?</Typography>
                  <Typography color="text.secondary" sx={{ mt: 1 }}>
                    설계 아이디어, 표현식, HTTP 요청 구성을 질문해 보세요.
                  </Typography>
                </Box>
              </Box>
            )}
          </Stack>
          <Stack direction="row" spacing={1}>
            <TextField
              value={input}
              onChange={(e) => setInput(e.target.value)}
              placeholder="메시지를 입력하세요"
              fullWidth
              multiline
              maxRows={6}
              onKeyDown={(e) => {
                if (e.key === "Enter" && !e.shiftKey) {
                  e.preventDefault();
                  send();
                }
              }}
            />
            {streaming ? (
              <Button
                color="error"
                variant="outlined"
                startIcon={<StopRounded />}
                onClick={() => controller.current?.abort()}
              >
                중지
              </Button>
            ) : (
              <Button
                variant="contained"
                startIcon={<SendRounded />}
                onClick={send}
              >
                전송
              </Button>
            )}
          </Stack>
        </Paper>
        <Paper sx={{ p: 2.5, height: "fit-content" }}>
          <Typography variant="h3">생성 설정</Typography>
          <Typography color="text.secondary" variant="body2" sx={{ mt: 0.5 }}>
            관리자 한도 내에서 요청별 토큰 수를 조정합니다.
          </Typography>
          <Typography sx={{ mt: 3, fontWeight: 750 }}>
            최대 토큰: {maxTokens.toLocaleString()}
          </Typography>
          <Slider
            min={256}
            max={262144}
            step={256}
            value={maxTokens}
            onChange={(_, value) => setMaxTokens(value as number)}
            valueLabelDisplay="auto"
          />
          <TextField
            type="number"
            value={maxTokens}
            onChange={(e) =>
              setMaxTokens(
                Math.min(262144, Math.max(1, Number(e.target.value))),
              )
            }
            fullWidth
            slotProps={{ htmlInput: { min: 1, max: 262144 } }}
            helperText="최대 256K 토큰 고려"
          />
        </Paper>
      </Box>
    </>
  );
}
