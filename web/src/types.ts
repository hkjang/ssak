export type User = {
  id: string;
  tenantId: string;
  username: string;
  displayName: string;
  email?: string;
  role: string;
  preferences: Record<string, unknown>;
};
export type AuthConfig = {
  localLogin: boolean;
  oidcEnabled: boolean;
  serviceName: string;
  version: string;
};
export type WorkflowNode = {
  id: string;
  type: string;
  typeVersion: string;
  name: string;
  config: Record<string, unknown>;
  position: { x: number; y: number };
};
export type WorkflowEdge = {
  id: string;
  sourceNode: string;
  sourcePort: string;
  targetNode: string;
  targetPort: string;
  mapping?: unknown;
};
export type WorkflowDefinition = {
  schemaVersion: string;
  workflowId?: string;
  name?: string;
  settings: {
    timeoutSeconds?: number;
    concurrency?: number;
    errorPolicy?: string;
    retentionDays?: number;
  };
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
};
export type WorkflowSummary = {
  id: string;
  projectId: string;
  name: string;
  description: string;
  tags: string[];
  activeVersion?: number;
  enabled: boolean;
  updatedAt: string;
  lastExecutionStatus?: string;
};
export type WorkflowDetail = WorkflowSummary & {
  draft: WorkflowDefinition;
  etag: string;
  createdAt: string;
};
export type Port = {
  id: string;
  label: string;
  required: boolean;
  dataSchema: unknown;
};
export type NodeManifest = {
  type: string;
  version: string;
  displayName: string;
  description: string;
  category: string;
  configSchema: Record<string, unknown>;
  inputPorts: Port[] | null;
  outputPorts: Port[] | null;
  credentialTypes: string[] | null;
  runnerType: string;
};
export type Execution = {
  id: string;
  projectId: string;
  workflowId: string;
  workflowName: string;
  workflowVersion: number;
  parentExecutionId?: string;
  status: string;
  triggerType: string;
  input: unknown;
  output?: unknown;
  error?: unknown;
  startedAt?: string;
  finishedAt?: string;
  createdAt: string;
};
export type NodeRun = {
  id: string;
  executionId: string;
  nodeId: string;
  nodeType: string;
  status: string;
  attempt: number;
  input?: unknown;
  output?: unknown;
  error?: unknown;
  leaseOwner?: string;
  startedAt?: string;
  finishedAt?: string;
};
export type Credential = {
  id: string;
  ownerId: string;
  name: string;
  type: string;
  scope: string;
  status: string;
  currentVersion: number;
  updatedAt: string;
};
export type APIKey = {
  id: string;
  name: string;
  prefix: string;
  permissions: string[];
  version: number;
  expiresAt?: string;
  lastUsedAt?: string;
  revokedAt?: string;
  createdAt: string;
  key?: string;
};
export type Settings = {
  general: {
    serviceName: string;
    baseUrl: string;
    defaultLocale: string;
    retentionDays: number;
    maxInlineBytes: number;
    allowLocalLogin: boolean;
  };
  oidc: {
    enabled: boolean;
    issuerUrl: string;
    clientId: string;
    clientSecret?: string;
    secretSet: boolean;
    scopes: string;
    usernameClaim: string;
    adminGroup: string;
  };
  ai: {
    enabled: boolean;
    provider: string;
    baseUrl: string;
    model: string;
    apiKey?: string;
    apiKeySet: boolean;
    maxTokens: number;
    requestTimeoutSec: number;
    systemPrompt: string;
  };
  review: {
    enabled: boolean;
    requirePublishReview: boolean;
    requireKeyShareReview: boolean;
    allowSelfApproval: boolean;
  };
};
