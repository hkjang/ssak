import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Alert,
  Box,
  Button,
  Divider,
  Drawer,
  FormControl,
  InputLabel,
  List,
  ListItemButton,
  ListItemText,
  MenuItem,
  Paper,
  Select,
  Snackbar,
  TextField,
  Typography,
} from "@mui/material";
import SaveRounded from "@mui/icons-material/SaveRounded";
import FactCheckRounded from "@mui/icons-material/FactCheckRounded";
import PublishRounded from "@mui/icons-material/PublishRounded";
import PlayArrowRounded from "@mui/icons-material/PlayArrowRounded";
import ArrowBackRounded from "@mui/icons-material/ArrowBackRounded";
import DeleteOutlineRounded from "@mui/icons-material/DeleteOutlineRounded";
import {
  Background,
  Controls,
  Handle,
  MiniMap,
  Position,
  ReactFlow,
  addEdge,
  applyEdgeChanges,
  applyNodeChanges,
  type Connection,
  type Edge,
  type EdgeChange,
  type Node,
  type NodeChange,
  type NodeProps,
} from "@xyflow/react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { api, APIError, jsonBody } from "../api";
import type {
  NodeManifest,
  WorkflowDefinition,
  WorkflowDetail,
  WorkflowNode,
} from "../types";
import Loading from "../components/Loading";

type FlowNodeData = {
  label: string;
  nodeType: string;
  manifest?: NodeManifest;
};
type FlowNode = Node<FlowNodeData>;
function AutomationNode({ data, selected }: NodeProps<FlowNode>) {
  return (
    <Paper
      elevation={selected ? 5 : 1}
      sx={{
        minWidth: 190,
        border: "2px solid",
        borderColor: selected ? "primary.main" : "divider",
        overflow: "hidden",
      }}
    >
      {(data.manifest?.inputPorts || []).map((port, index) => (
        <Handle
          key={port.id}
          id={port.id}
          type="target"
          position={Position.Left}
          style={{ top: 48 + index * 22, width: 11, height: 11 }}
        />
      ))}
      <Box sx={{ px: 1.5, py: 0.75, bgcolor: "primary.dark", color: "white" }}>
        <Typography variant="caption" sx={{ fontWeight: 750 }}>
          {data.manifest?.category || "node"}
        </Typography>
      </Box>
      <Box sx={{ p: 1.5 }}>
        <Typography sx={{ fontWeight: 750 }}>{data.label}</Typography>
        <Typography variant="caption" color="text.secondary">
          {data.manifest?.displayName || data.nodeType}
        </Typography>
      </Box>
      {(data.manifest?.outputPorts || []).map((port, index) => (
        <Handle
          key={port.id}
          id={port.id}
          type="source"
          position={Position.Right}
          style={{ top: 48 + index * 22, width: 11, height: 11 }}
        />
      ))}
    </Paper>
  );
}
const nodeTypes = { automation: AutomationNode };

export default function WorkflowEditorPage() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const detail = useQuery({
    queryKey: ["workflow", id],
    queryFn: () => api<WorkflowDetail>(`/api/v1/workflows/${id}`),
  });
  const catalog = useQuery({
    queryKey: ["node-types"],
    queryFn: () => api<{ items: NodeManifest[] }>("/api/v1/node-types"),
  });
  const versions = useQuery({
    queryKey: ["workflow-versions", id],
    queryFn: () =>
      api<{ items: { version: number; publishedAt: string }[] }>(
        `/api/v1/workflows/${id}/versions`,
      ),
  });
  const manifests = useMemo(
    () =>
      new Map(
        (catalog.data?.items || []).map((x) => [`${x.type}@${x.version}`, x]),
      ),
    [catalog.data],
  );
  const [nodes, setNodes] = useState<FlowNode[]>([]);
  const [edges, setEdges] = useState<Edge[]>([]);
  const [selected, setSelected] = useState<string>();
  const [etag, setETag] = useState("");
  const [dirty, setDirty] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [activationVersion, setActivationVersion] = useState<number | "">("");
  const initialized = useRef(false);
  useEffect(() => {
    if (!detail.data || !catalog.data || initialized.current) return;
    const def = detail.data.draft;
    setNodes(
      def.nodes.map((n) => ({
        id: n.id,
        type: "automation",
        position: n.position,
        data: {
          label: n.name,
          nodeType: n.type,
          manifest: manifests.get(`${n.type}@${n.typeVersion}`),
        },
      })),
    );
    setEdges(
      def.edges.map((e) => ({
        id: e.id,
        source: e.sourceNode,
        target: e.targetNode,
        sourceHandle: e.sourcePort,
        targetHandle: e.targetPort,
        type: "smoothstep",
      })),
    );
    setETag(detail.data.etag);
    initialized.current = true;
  }, [detail.data, catalog.data, manifests]);
  useEffect(() => {
    if (activationVersion === "" && versions.data?.items[0])
      setActivationVersion(versions.data.items[0].version);
  }, [activationVersion, versions.data]);
  const definition = useCallback(
    (): WorkflowDefinition => ({
      schemaVersion: "1.0",
      workflowId: id,
      name: detail.data?.name,
      settings: detail.data?.draft.settings || {
        timeoutSeconds: 3600,
        concurrency: 10,
        errorPolicy: "fail",
      },
      nodes: nodes.map((n) => {
        const old = detail.data?.draft.nodes.find((x) => x.id === n.id);
        return {
          id: n.id,
          type: n.data.nodeType,
          typeVersion: n.data.manifest?.version || old?.typeVersion || "1.0.0",
          name: n.data.label,
          config: old?.config || {},
          position: n.position,
        };
      }),
      edges: edges.map((e) => ({
        id: e.id,
        sourceNode: e.source,
        sourcePort: e.sourceHandle || "out",
        targetNode: e.target,
        targetPort: e.targetHandle || "in",
      })),
    }),
    [nodes, edges, id, detail.data],
  );
  const save = useMutation({
    mutationFn: () =>
      api<WorkflowDetail>(`/api/v1/workflows/${id}/draft`, {
        method: "PUT",
        headers: { "If-Match": `"${etag}"` },
        body: jsonBody(definition()),
      }),
    onSuccess: (item) => {
      setETag(item.etag);
      setDirty(false);
      setMessage("초안을 저장했습니다.");
      queryClient.setQueryData(["workflow", id], item);
    },
    onError: (reason) =>
      setError(
        reason instanceof APIError ? reason.message : "저장에 실패했습니다.",
      ),
  });
  useEffect(() => {
    if (!dirty) return;
    const timer = window.setTimeout(() => {
      if (!save.isPending) save.mutate();
    }, 1500);
    return () => window.clearTimeout(timer);
  }, [nodes, edges, dirty]);
  const onNodesChange = useCallback((changes: NodeChange<FlowNode>[]) => {
    setNodes((value) => applyNodeChanges(changes, value));
    setDirty(true);
  }, []);
  const onEdgesChange = useCallback((changes: EdgeChange[]) => {
    setEdges((value) => applyEdgeChanges(changes, value));
    setDirty(true);
  }, []);
  const onConnect = useCallback((connection: Connection) => {
    setEdges((value) =>
      addEdge(
        { ...connection, id: crypto.randomUUID(), type: "smoothstep" },
        value,
      ),
    );
    setDirty(true);
  }, []);
  const addNode = (manifest: NodeManifest) => {
    const nodeId = crypto.randomUUID();
    setNodes((value) => [
      ...value,
      {
        id: nodeId,
        type: "automation",
        position: { x: 120 + value.length * 36, y: 100 + value.length * 28 },
        data: {
          label: manifest.displayName,
          nodeType: manifest.type,
          manifest,
        },
      },
    ]);
    detail.data?.draft.nodes.push({
      id: nodeId,
      type: manifest.type,
      typeVersion: manifest.version,
      name: manifest.displayName,
      config: {},
      position: { x: 0, y: 0 },
    });
    setDirty(true);
  };
  const updateSelected = (patch: Partial<WorkflowNode>) => {
    setNodes((value) =>
      value.map((n) =>
        n.id === selected
          ? { ...n, data: { ...n.data, label: patch.name || n.data.label } }
          : n,
      ),
    );
    if (detail.data) {
      const item = detail.data.draft.nodes.find((x) => x.id === selected);
      if (item) Object.assign(item, patch);
    }
    setDirty(true);
  };
  const selectedOriginal = detail.data?.draft.nodes.find(
    (n) => n.id === selected,
  );
  const validate = async () => {
    if (dirty) await save.mutateAsync();
    const result = await api<{
      valid: boolean;
      issues: { message: string; level: string }[];
    }>(`/api/v1/workflows/${id}/draft/validate`, { method: "POST" });
    if (result.valid) setMessage("검증을 통과했습니다.");
    else setError(result.issues.map((x) => x.message).join("\n"));
  };
  const publish = async () => {
    try {
      let publishETag = etag;
      if (dirty) publishETag = (await save.mutateAsync()).etag;
      const result = await api<{ reviewRequired?: boolean; version?: number }>(
        `/api/v1/workflows/${id}/versions`,
        { method: "POST", headers: { "If-Match": `"${publishETag}"` } },
      );
      await queryClient.invalidateQueries({
        queryKey: ["workflow-versions", id],
      });
      if (result.version) setActivationVersion(result.version);
      setMessage(
        result.reviewRequired
          ? "게시 검토를 요청했습니다."
          : `v${result.version}을 게시했습니다.`,
      );
    } catch (reason) {
      setError(
        reason instanceof APIError ? reason.message : "게시하지 못했습니다.",
      );
    }
  };
  const activate = async () => {
    if (activationVersion === "") return;
    await api(
      `/api/v1/workflows/${id}/versions/${activationVersion}:activate`,
      { method: "POST" },
    );
    await detail.refetch();
    setMessage(`v${activationVersion}을 활성화했습니다.`);
  };
  const run = async () => {
    try {
      const result = await api<{ id: string }>("/api/v1/executions/", {
        method: "POST",
        body: jsonBody({ workflowId: id, input: {} }),
      });
      navigate(`/executions/${result.id}`);
    } catch (reason) {
      setError(
        reason instanceof APIError ? reason.message : "실행하지 못했습니다.",
      );
    }
  };
  if (detail.isLoading || catalog.isLoading)
    return <Loading label="편집기를 준비하는 중" />;
  if (!detail.data)
    return <Alert severity="error">워크플로를 불러오지 못했습니다.</Alert>;
  if (!catalog.data)
    return <Alert severity="error">노드 카탈로그를 불러오지 못했습니다.</Alert>;
  const groupedNodes = catalog.data.items.reduce<
    Record<string, NodeManifest[]>
  >((groups, manifest) => {
    (groups[manifest.category] ||= []).push(manifest);
    return groups;
  }, {});
  return (
    <Box
      sx={{
        mx: { xs: -2, sm: -3, xl: -4 },
        mt: { xs: -2, sm: -3, xl: -4 },
        height: { xs: "calc(100vh - 56px)", lg: "100vh" },
        display: "grid",
        gridTemplateRows: "auto 1fr",
        bgcolor: "white",
      }}
    >
      <Box
        sx={{
          minHeight: 68,
          px: 2,
          py: 1,
          display: "flex",
          alignItems: "center",
          gap: 1,
          borderBottom: "1px solid",
          borderColor: "divider",
          flexWrap: "wrap",
        }}
      >
        <Button
          component={Link}
          to="/workflows"
          startIcon={<ArrowBackRounded />}
        >
          목록
        </Button>
        <Divider orientation="vertical" flexItem />
        <Box sx={{ flex: 1, minWidth: 180 }}>
          <Typography sx={{ fontWeight: 800 }}>{detail.data.name}</Typography>
          <Typography variant="caption" color="text.secondary">
            {dirty ? "저장되지 않은 변경" : "모든 변경 저장됨"} ·{" "}
            {detail.data.activeVersion
              ? `활성 v${detail.data.activeVersion}`
              : "게시 전"}
          </Typography>
        </Box>
        <Button startIcon={<FactCheckRounded />} onClick={validate}>
          검증
        </Button>
        <Button
          startIcon={<SaveRounded />}
          disabled={!dirty || save.isPending}
          onClick={() => save.mutate()}
        >
          저장
        </Button>
        <Button
          startIcon={<PublishRounded />}
          variant="outlined"
          onClick={publish}
        >
          게시
        </Button>
        <FormControl size="small" sx={{ minWidth: 92 }}>
          <InputLabel>버전</InputLabel>
          <Select
            label="버전"
            value={activationVersion}
            onChange={(event) =>
              setActivationVersion(Number(event.target.value))
            }
          >
            {versions.data?.items.map((item) => (
              <MenuItem key={item.version} value={item.version}>
                v{item.version}
              </MenuItem>
            ))}
          </Select>
        </FormControl>
        <Button
          variant="outlined"
          disabled={activationVersion === ""}
          onClick={activate}
        >
          활성화
        </Button>
        <Button
          startIcon={<PlayArrowRounded />}
          variant="contained"
          disabled={!detail.data.activeVersion}
          onClick={run}
        >
          실행
        </Button>
      </Box>
      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: { xs: "1fr", md: "230px 1fr" },
          minHeight: 0,
        }}
      >
        <Paper
          square
          sx={{
            display: { xs: "none", md: "block" },
            overflowY: "auto",
            borderRight: "1px solid",
            borderColor: "divider",
          }}
        >
          <Typography variant="h3" sx={{ p: 2, pb: 1 }}>
            노드 팔레트
          </Typography>
          {Object.entries(groupedNodes).map(([category, items]) => (
            <Box key={category}>
              <Typography
                variant="caption"
                sx={{
                  px: 2,
                  py: 1,
                  display: "block",
                  color: "text.secondary",
                  fontWeight: 750,
                  textTransform: "uppercase",
                }}
              >
                {category}
              </Typography>
              <List dense>
                {items?.map((m) => (
                  <ListItemButton key={m.type} onClick={() => addNode(m)}>
                    <ListItemText primary={m.displayName} secondary={m.type} />
                  </ListItemButton>
                ))}
              </List>
            </Box>
          ))}
        </Paper>
        <Box sx={{ position: "relative", minWidth: 0 }}>
          <ReactFlow
            nodes={nodes}
            edges={edges}
            nodeTypes={nodeTypes}
            onNodesChange={onNodesChange}
            onEdgesChange={onEdgesChange}
            onConnect={onConnect}
            onNodeClick={(_, node) => setSelected(node.id)}
            onPaneClick={() => setSelected(undefined)}
            fitView
            snapToGrid
            snapGrid={[16, 16]}
            deleteKeyCode={["Backspace", "Delete"]}
          >
            <Background gap={20} />
            <MiniMap pannable zoomable />
            <Controls />
          </ReactFlow>
          {selected && selectedOriginal && (
            <Drawer
              variant="permanent"
              anchor="right"
              open
              sx={{
                position: "absolute",
                inset: "0 0 0 auto",
                width: 340,
                pointerEvents: "none",
                "& .MuiDrawer-paper": {
                  position: "absolute",
                  width: 340,
                  pointerEvents: "auto",
                  p: 2,
                  boxSizing: "border-box",
                },
              }}
            >
              <Typography variant="h3">노드 설정</Typography>
              <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
                {selectedOriginal.type}
              </Typography>
              <TextField
                label="노드 이름"
                fullWidth
                value={selectedOriginal.name}
                onChange={(e) => updateSelected({ name: e.target.value })}
              />
              <TextField
                label="설정 JSON"
                fullWidth
                multiline
                minRows={12}
                sx={{ mt: 2, fontFamily: "monospace" }}
                value={JSON.stringify(selectedOriginal.config, null, 2)}
                onChange={(e) => {
                  try {
                    updateSelected({ config: JSON.parse(e.target.value) });
                  } catch {
                    /* allow typing until valid */
                  }
                }}
              />
              <Button
                color="error"
                startIcon={<DeleteOutlineRounded />}
                sx={{ mt: 2 }}
                onClick={() => {
                  setNodes((v) => v.filter((n) => n.id !== selected));
                  setEdges((v) =>
                    v.filter(
                      (e) => e.source !== selected && e.target !== selected,
                    ),
                  );
                  detail.data!.draft.nodes = detail.data!.draft.nodes.filter(
                    (n) => n.id !== selected,
                  );
                  setSelected(undefined);
                  setDirty(true);
                }}
              >
                노드 삭제
              </Button>
            </Drawer>
          )}
        </Box>
      </Box>
      <Snackbar
        open={!!message}
        autoHideDuration={3500}
        onClose={() => setMessage("")}
        message={message}
      />
      <Snackbar
        open={!!error}
        autoHideDuration={6000}
        onClose={() => setError("")}
      >
        <Alert
          severity="error"
          sx={{ whiteSpace: "pre-line" }}
          onClose={() => setError("")}
        >
          {error}
        </Alert>
      </Snackbar>
    </Box>
  );
}
