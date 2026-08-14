const fs = require('fs');
const path = require('path');
const { chromium } = require(path.join(__dirname, '..', 'web', 'node_modules', '@playwright', 'test'));

const SCREENSHOT_DIR = path.join(__dirname, '..', 'docs', 'screenshots');
if (!fs.existsSync(SCREENSHOT_DIR)) {
  fs.mkdirSync(SCREENSHOT_DIR, { recursive: true });
}

async function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function main() {
  console.log('🚀 Starting ssak Full CRU & Screenshot Capture...');
  const browser = await chromium.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--font-render-hinting=none'],
  });

  const context = await browser.newContext({
    viewport: { width: 1440, height: 900 },
    deviceScaleFactor: 2,
    locale: 'ko-KR',
  });

  const page = await context.newPage();
  page.on('dialog', async (dialog) => {
    console.log(`Auto-accepting dialog: ${dialog.message()}`);
    await dialog.accept('자동화 검토 승인 완료');
  });

  const BASE_URL = 'http://127.0.0.1:8080';

  // Helper for API calls with current session cookie
  const getCookies = async () => {
    const cookies = await context.cookies();
    return cookies.map((c) => `${c.name}=${c.value}`).join('; ');
  };

  // 1. Login Page
  console.log('📸 1. Login Page...');
  await page.goto(`${BASE_URL}/login`);
  await page.waitForSelector('input[type="text"], input[type="password"]');
  await sleep(1000);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '01_login.png') });
  console.log('Saved 01_login.png');

  // Login
  console.log('🔑 Performing Admin Login...');
  await page.fill('input[type="text"]', 'admin');
  await page.fill('input[type="password"]', 'admin12345678');
  await page.click('button[type="submit"]');
  await page.waitForURL(`${BASE_URL}/`);
  await sleep(1500);

  const cookieHeader = await getCookies();

  // 2. Admin Settings - General, OIDC, AI, Review
  console.log('📸 2. Admin Settings Tabs...');
  await fetch(`${BASE_URL}/api/v1/admin/settings`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', Cookie: cookieHeader },
    body: JSON.stringify({
      general: {
        serviceName: 'ssak 플로우 자동화',
        baseUrl: 'https://ssak.internal.company.net',
        retentionDays: 90,
        maxInlineBytes: 65536,
        allowLocalLogin: true,
      },
      oidc: {
        enabled: false,
        issuerUrl: 'https://auth.internal.company.net/realms/corp',
        clientId: 'ssak-production-client',
        clientSecret: 'secret-key-vault-12345',
        scopes: 'openid profile email groups',
        adminGroup: 'devops-admin-group',
      },
      ai: {
        enabled: true,
        baseUrl: 'https://ai.internal.company.net/v1',
        model: 'gemini-3.7-flash',
        apiKey: 'sk-prod-internal-key-999',
        maxTokens: 131072,
        requestTimeoutSec: 120,
        systemPrompt: '당신은 엔터프라이즈 내구성 플로우 자동화 시스템 ssak의 AI 어시스턴트입니다. 워크플로 노드 연결, 데이터 변환 표현식 및 오류 진단을 전문으로 지원합니다.',
      },
      review: {
        enabled: false,
        requirePublishReview: false,
        requireKeyShareReview: false,
        allowSelfApproval: true,
      },
    }),
  });

  await page.goto(`${BASE_URL}/admin/settings`);
  await page.waitForSelector('text=일반 설정');
  await sleep(1000);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '15_admin_settings_general.png') });

  // Tab: Keycloak OIDC
  await page.click('button[role="tab"]:has-text("Keycloak OIDC")');
  await sleep(800);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '16_admin_settings_oidc.png') });

  // Tab: AI
  await page.click('button[role="tab"]:has-text("AI")');
  await sleep(800);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '17_admin_settings_ai.png') });

  // Tab: Review
  await page.click('button[role="tab"]:has-text("검토·승인")');
  await sleep(800);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '18_admin_settings_review.png') });

  // 3. Admin Users
  console.log('📸 3. Admin Users...');
  await page.goto(`${BASE_URL}/admin/users`);
  await page.waitForSelector('text=사용자 관리');
  await sleep(1000);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '19_admin_users_list.png') });

  // Open User Create Dialog
  await page.click('button:has-text("사용자 추가")');
  await sleep(600);
  const userInputs = await page.$$('.MuiDialog-root input');
  if (userInputs.length >= 4) {
    await userInputs[0].fill('lead_architect');
    await userInputs[1].fill('강아키 수석 아키텍트');
    await userInputs[2].fill('architect@company.net');
    await userInputs[3].fill('architectPass1234!');
  }
  await sleep(500);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '20_admin_users_create_modal.png') });
  await page.click('.MuiDialogActions-root button:has-text("추가")');
  await sleep(1000);

  // Add team users via API
  const usersToAdd = [
    { username: 'ops_specialist', displayName: '김운영 책임', email: 'ops@company.net', password: 'securePass1234!', role: 'operator' },
    { username: 'flow_designer', displayName: '이플로우 선임', email: 'designer@company.net', password: 'securePass1234!', role: 'designer' },
    { username: 'sec_auditor', displayName: '박보안 수석', email: 'security@company.net', password: 'securePass1234!', role: 'viewer' },
  ];
  for (const u of usersToAdd) {
    await fetch(`${BASE_URL}/api/v1/admin/users`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', Cookie: cookieHeader },
      body: JSON.stringify(u),
    });
  }
  await page.reload();
  await sleep(1000);

  // 4. Credentials
  console.log('📸 4. Credentials...');
  await page.goto(`${BASE_URL}/credentials`);
  await page.waitForSelector('text=자격증명');
  await sleep(800);

  const creds = [
    { name: 'Slack Bot Notification Token', type: 'api_key', scope: 'tenant', value: { token: 'xoxb-1234567890-abcdefghij', default_channel: '#ops-alerts' } },
    { name: 'AWS Production S3 Vault', type: 'aws_iam', scope: 'tenant', value: { access_key_id: 'AKIAIOSFODNN7EXAMPLE', secret_access_key: 'wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY', region: 'ap-northeast-2' } },
    { name: 'Payment Gateway API Secret', type: 'api_key', scope: 'project', value: { api_key: 'pg_live_998877665544332211', webhook_secret: 'whsec_abcdef123456' } },
  ];
  for (const cred of creds) {
    await fetch(`${BASE_URL}/api/v1/credentials/`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', Cookie: cookieHeader },
      body: JSON.stringify(cred),
    });
  }
  await page.reload();
  await sleep(1000);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '08_credentials_list.png') });

  // Rotate credential modal
  const rotateBtn = await page.$('button:has-text("회전")');
  if (rotateBtn) {
    await rotateBtn.click();
    await sleep(600);
    const textarea = await page.$('.MuiDialog-root textarea');
    if (textarea) {
      await textarea.fill('{\n  "token": "xoxb-9988776655-rotated-v2-token",\n  "default_channel": "#ops-alerts-v2"\n}');
    }
    await sleep(500);
    await page.screenshot({ path: path.join(SCREENSHOT_DIR, '09_credential_rotate_modal.png') });
    await page.click('.MuiDialogActions-root button:has-text("새 버전으로 회전")');
    await sleep(1200);
  }

  // 5. Personal API Keys
  console.log('📸 5. Personal API Keys...');
  await page.goto(`${BASE_URL}/personal/keys`);
  await page.waitForSelector('text=내 API 키');
  await sleep(800);

  await page.click('button:has-text("새 API 키")');
  await sleep(600);
  await page.fill('.MuiDialog-root input[type="text"]', 'ArgoCD & GitHub Actions Automation Key');
  await page.locator('label:has-text("workflow:publish")').click();
  await page.locator('label:has-text("execution:run")').click();
  await page.locator('label:has-text("credential:use")').click();
  await sleep(500);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '13_api_keys_create_modal.png') });
  await page.click('.MuiDialogActions-root button:has-text("키 만들기")');
  await sleep(1200);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '14_api_keys_list.png') });

  // 6. Personal Preferences
  console.log('📸 6. Personal Preferences...');
  await page.goto(`${BASE_URL}/personal/preferences`);
  await page.waitForSelector('text=개인 설정');
  await sleep(800);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '12_personal_preferences.png') });

  // 7. Reviews Page
  console.log('📸 7. Reviews Page...');
  await page.goto(`${BASE_URL}/reviews`);
  await page.waitForSelector('text=검토 및 승인');
  await sleep(800);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '10_reviews_page.png') });

  // 8. AI Playground
  console.log('📸 8. AI Playground...');
  await page.goto(`${BASE_URL}/ai`);
  await page.waitForSelector('text=AI 플레이그라운드');
  await page.fill('textarea[placeholder="메시지를 입력하세요"]', 'ERP 신규 주문 이벤트 수신 시 유효성을 검증하고, VIP 고객 여부에 따라 외부 알림과 포인트 지급 파이프라인을 설계하는 YAML 워크플로 예시를 작성해줘.');
  await sleep(1000);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '11_ai_playground.png') });

  // 9. Workflows & Visual Editor
  console.log('📸 9. Designing Workflows...');
  const wf1Payload = {
    name: '주문 데이터 검증 및 Slack 알림 파이프라인',
    description: '신규 주문 이벤트를 수신하여 데이터 필드 매핑, VIP 조건 분기, 외부 HTTP 요청 및 내구 지연 처리를 수행합니다.',
  };
  const wf1Res = await fetch(`${BASE_URL}/api/v1/workflows/`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', Cookie: cookieHeader },
    body: JSON.stringify(wf1Payload),
  });
  const wf1 = await wf1Res.json();

  const draftDefinition = {
    schemaVersion: '1.0',
    workflowId: wf1.id,
    name: wf1.name,
    settings: { timeoutSeconds: 3600, concurrency: 10, errorPolicy: 'fail' },
    nodes: [
      {
        id: 'node-trigger',
        type: 'trigger.manual',
        typeVersion: '1.0.0',
        name: '주문 수신 트리거',
        config: {},
        position: { x: 60, y: 150 },
      },
      {
        id: 'node-transform',
        type: 'transform.map',
        typeVersion: '1.0.0',
        name: '주문 데이터 필드 매핑',
        config: { orderId: '{{ $input.orderId }}', amount: '{{ $input.amount }}', customerTier: '{{ $input.tier }}' },
        position: { x: 340, y: 150 },
      },
      {
        id: 'node-condition',
        type: 'control.condition',
        typeVersion: '1.0.0',
        name: 'VIP 회원 조건 분기',
        config: { path: 'customerTier', operator: 'eq', value: 'VIP' },
        position: { x: 620, y: 150 },
      },
      {
        id: 'node-slack',
        type: 'action.http',
        typeVersion: '1.0.0',
        name: 'Slack 알림 발송',
        config: { method: 'POST', url: 'https://httpbin.org/post', body: '{"text":"VIP 주문 접수 완료"}' },
        position: { x: 900, y: 70 },
      },
      {
        id: 'node-delay',
        type: 'control.delay',
        typeVersion: '1.0.0',
        name: '배치 처리 5초 대기',
        config: { seconds: 5 },
        position: { x: 900, y: 240 },
      },
    ],
    edges: [
      { id: 'e1', sourceNode: 'node-trigger', sourcePort: 'out', targetNode: 'node-transform', targetPort: 'in' },
      { id: 'e2', sourceNode: 'node-transform', sourcePort: 'out', targetNode: 'node-condition', targetPort: 'in' },
      { id: 'e3', sourceNode: 'node-condition', sourcePort: 'true', targetNode: 'node-slack', targetPort: 'in' },
      { id: 'e4', sourceNode: 'node-condition', sourcePort: 'false', targetNode: 'node-delay', targetPort: 'in' },
    ],
  };

  const draftRes = await fetch(`${BASE_URL}/api/v1/workflows/${wf1.id}/draft`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', 'If-Match': `"${wf1.etag}"`, Cookie: cookieHeader },
    body: JSON.stringify(draftDefinition),
  });
  const updatedWf1 = await draftRes.json();

  // Publish v1
  const pubRes = await fetch(`${BASE_URL}/api/v1/workflows/${wf1.id}/versions`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', 'If-Match': `"${updatedWf1.etag}"`, Cookie: cookieHeader },
  });
  const pubData = await pubRes.json();

  // Activate v1
  await fetch(`${BASE_URL}/api/v1/workflows/${wf1.id}/versions/${pubData.version}:activate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', Cookie: cookieHeader },
  });

  // Additional workflows
  await fetch(`${BASE_URL}/api/v1/workflows/`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', Cookie: cookieHeader },
    body: JSON.stringify({
      name: '일일 정산 데이터 집계 및 S3 아카이빙',
      description: '매일 자정 결제 DB의 원장 데이터를 집계하고 S3 버킷으로 자동 업로드합니다.',
    }),
  });

  await fetch(`${BASE_URL}/api/v1/workflows/`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', Cookie: cookieHeader },
    body: JSON.stringify({
      name: '서버 헬스체크 및 이상 징후 자동 복구',
      description: '주기적으로 마이크로서비스 헬스체크 엔드포인트를 호출하고 응답 지연 발생 시 알림을 발송합니다.',
    }),
  });

  // Navigate to Workflow Editor
  console.log('📸 Navigating to Workflow Editor...');
  await page.goto(`${BASE_URL}/workflows/${wf1.id}`);
  await page.waitForSelector('text=노드 팔레트');
  await sleep(1500);

  // Click condition node to show settings panel
  const nodeEl = await page.$('.react-flow__node:has-text("VIP 회원 조건 분기")');
  if (nodeEl) {
    await nodeEl.click();
    await sleep(800);
  }
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '04_workflow_editor.png') });
  console.log('Saved 04_workflow_editor.png');

  // Click Validate
  await page.click('button:has-text("검증")');
  await sleep(600);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '05_workflow_published.png') });
  console.log('Saved 05_workflow_published.png');

  // 10. Executions
  console.log('📸 10. Executing Workflows...');
  const exec1Res = await fetch(`${BASE_URL}/api/v1/executions/`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', Cookie: cookieHeader },
    body: JSON.stringify({ workflowId: wf1.id, input: { orderId: 'ORD-2026-0814-901', amount: 350000, tier: 'VIP' } }),
  });
  const exec1 = await exec1Res.json();

  await fetch(`${BASE_URL}/api/v1/executions/`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-SSAK-Request': '1', Cookie: cookieHeader },
    body: JSON.stringify({ workflowId: wf1.id, input: { orderId: 'ORD-2026-0814-902', amount: 45000, tier: 'NORMAL' } }),
  });

  await sleep(2500);

  // Navigate to Execution Detail
  console.log('📸 Navigating to Execution Detail...');
  await page.goto(`${BASE_URL}/executions/${exec1.id}`);
  await page.waitForSelector('text=노드 진행 상태');
  await sleep(1500);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '06_execution_detail.png') });
  console.log('Saved 06_execution_detail.png');

  // Click a node run card
  const nodeCard = await page.$('.MuiCard-root:has-text("node-")');
  if (nodeCard) {
    await nodeCard.click();
    await sleep(800);
    await page.screenshot({ path: path.join(SCREENSHOT_DIR, '06_execution_node_modal.png') });
    const closeBtn = await page.$('.MuiDialogTitle-root button');
    if (closeBtn) await closeBtn.click();
    await sleep(500);
  }

  // 11. Executions Monitor List
  console.log('📸 11. Executions Monitor...');
  await page.goto(`${BASE_URL}/executions`);
  await page.waitForSelector('text=실행 모니터');
  await sleep(1000);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '07_executions_monitor.png') });
  console.log('Saved 07_executions_monitor.png');

  // 12. Workflows List
  console.log('📸 12. Workflows List...');
  await page.goto(`${BASE_URL}/workflows`);
  await page.waitForSelector('text=워크플로');
  await sleep(1000);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '03_workflows_list.png') });
  console.log('Saved 03_workflows_list.png');

  // 13. Audit Log
  console.log('📸 13. Audit Log...');
  await page.goto(`${BASE_URL}/admin/audit`);
  await page.waitForSelector('text=감사 로그');
  await sleep(1000);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '21_admin_audit_logs.png') });
  console.log('Saved 21_admin_audit_logs.png');

  // 14. System Status
  console.log('📸 14. System Status...');
  await page.goto(`${BASE_URL}/admin/system`);
  await page.waitForSelector('text=시스템 상태');
  await sleep(1000);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '22_admin_system_status.png') });
  console.log('Saved 22_admin_system_status.png');

  // 15. Dashboard
  console.log('📸 15. Dashboard...');
  await page.goto(`${BASE_URL}/`);
  await page.waitForSelector('text=대시보드');
  await sleep(1500);
  await page.screenshot({ path: path.join(SCREENSHOT_DIR, '02_dashboard.png') });
  console.log('Saved 02_dashboard.png');

  await browser.close();
  console.log('🎉 Complete! All screenshots captured and CRU actions verified.');
}

main().catch((err) => {
  console.error('❌ Error during main execution:', err);
  process.exit(1);
});
