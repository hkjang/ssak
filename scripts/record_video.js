const fs = require('fs');
const path = require('path');
const { execSync } = require('child_process');
const { chromium } = require(path.join(__dirname, '..', 'web', 'node_modules', '@playwright', 'test'));

const VIDEO_TMP_DIR = path.join(__dirname, '..', 'tmp_video_record');
const OUTPUT_MP4 = path.join(__dirname, '..', 'docs', 'ssak_overview.mp4');
const FFMPEG_BIN = path.join(__dirname, '..', 'bin', 'ffmpeg');

if (!fs.existsSync(VIDEO_TMP_DIR)) {
  fs.mkdirSync(VIDEO_TMP_DIR, { recursive: true });
}

async function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function setSubtitle(page, stepNum, title, desc) {
  await page.evaluate(({ stepNum, title, desc }) => {
    let el = document.getElementById('ssak-video-subtitle');
    if (!el) {
      el = document.createElement('div');
      el.id = 'ssak-video-subtitle';
      el.style.position = 'fixed';
      el.style.bottom = '28px';
      el.style.left = '50%';
      el.style.transform = 'translateX(-50%)';
      el.style.background = 'rgba(6, 38, 35, 0.94)';
      el.style.backdropFilter = 'blur(16px)';
      el.style.border = '2px solid #ff9f57';
      el.style.borderRadius = '16px';
      el.style.padding = '14px 32px';
      el.style.color = '#ffffff';
      el.style.boxShadow = '0 16px 48px rgba(0, 0, 0, 0.6)';
      el.style.zIndex = '999999';
      el.style.maxWidth = '960px';
      el.style.width = '85%';
      el.style.textAlign = 'center';
      el.style.fontFamily = "'Pretendard', sans-serif";
      el.style.transition = 'all 0.3s cubic-bezier(0.4, 0, 0.2, 1)';
      document.body.appendChild(el);
    }
    el.innerHTML = `
      <div style="display:flex;align-items:center;justify-content:center;gap:10px;margin-bottom:4px;">
        <span style="background:#ff9f57;color:#15302d;font-weight:900;font-size:12px;padding:2px 8px;border-radius:6px;">${stepNum}</span>
        <span style="font-size:19px;font-weight:850;color:#ff9f57;letter-spacing:-0.3px;">${title}</span>
      </div>
      <div style="font-size:15px;color:#e8f4f2;font-weight:550;line-height:1.5;">${desc}</div>
    `;
  }, { stepNum, title, desc });
}

async function smoothScroll(page, distance, steps = 10) {
  for (let i = 0; i < steps; i++) {
    await page.evaluate((d) => window.scrollBy(0, d), distance / steps);
    await sleep(60);
  }
}

async function main() {
  console.log('🎬 Starting Playwright High-Definition 3-Minute Video Recording...');
  const browser = await chromium.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--font-render-hinting=none'],
  });

  const context = await browser.newContext({
    viewport: { width: 1920, height: 1080 },
    recordVideo: {
      dir: VIDEO_TMP_DIR,
      size: { width: 1920, height: 1080 },
    },
    locale: 'ko-KR',
  });

  const page = await context.newPage();
  const BASE_URL = 'http://127.0.0.1:8080';

  // SCENE 1: Intro Slide (12s)
  console.log('🎥 Scene 1: Intro Slide...');
  const introPath = 'file://' + path.join(__dirname, 'video_slides', 'intro.html');
  await page.goto(introPath);
  await sleep(12000);

  // SCENE 2: Login Page (10s)
  console.log('🎥 Scene 2: Login Page...');
  await page.goto(`${BASE_URL}/login`);
  await setSubtitle(
    page,
    '01 / 08',
    '인증 및 보안 로그인 (Authentication & SSO)',
    '로컬 부트스트랩 관리자 로그인 및 Keycloak OIDC Single Sign-On 자동 연동을 지원합니다.'
  );
  await sleep(4000);
  await page.fill('input[type="text"]', 'admin');
  await sleep(1500);
  await page.fill('input[type="password"]', 'admin12345678');
  await sleep(1500);
  await page.click('button[type="submit"]');
  await page.waitForURL(`${BASE_URL}/`);

  // SCENE 3: Dashboard Overview (18s)
  console.log('🎥 Scene 3: Dashboard Overview...');
  await setSubtitle(
    page,
    '02 / 08',
    '통합 대시보드 (Real-time Operations Dashboard)',
    '전체 워크플로 수, 실행 중인 인스턴스, 성공/실패율 및 활성 파이프라인 목록을 한눈에 파악합니다.'
  );
  await sleep(5000);
  await smoothScroll(page, 250, 10);
  await sleep(6000);
  await smoothScroll(page, -250, 10);
  await sleep(5000);

  // SCENE 4: Workflows List (12s)
  console.log('🎥 Scene 4: Workflows List...');
  await page.goto(`${BASE_URL}/workflows`);
  await setSubtitle(
    page,
    '03 / 08',
    '워크플로 파이프라인 관리 (Workflows Management)',
    '게시된 불변 버전(v1, v2)과 활성 상태, 최근 실행 결과를 직관적인 관리 테이블로 통제합니다.'
  );
  await sleep(6000);
  await smoothScroll(page, 200, 8);
  await sleep(6000);

  // SCENE 5: Visual Workflow Canvas & Editor (35s)
  console.log('🎥 Scene 5: Visual Workflow Editor...');
  // Find the first workflow
  const cookies = await context.cookies();
  const cookieHeader = cookies.map((c) => `${c.name}=${c.value}`).join('; ');
  const wfRes = await (await fetch(`${BASE_URL}/api/v1/workflows/`, {
    headers: { Cookie: cookieHeader, 'X-SSAK-Request': '1' }
  })).json();
  const targetWfId = wfRes.items[0]?.id;

  await page.goto(`${BASE_URL}/workflows/${targetWfId}`);
  await page.waitForSelector('text=노드 팔레트');
  await setSubtitle(
    page,
    '04 / 08',
    'React Flow 기반 비주얼 캔버스 (Visual Workflow Editor)',
    '11종의 내장 노드(트리거, 변환, 조건 분기, HTTP 요청, 내구 대기, AI)를 드래그 앤 드롭으로 연결합니다.'
  );
  await sleep(8000);

  // Click condition node to show settings panel on the right
  const condNode = await page.$('.react-flow__node:has-text("VIP 회원 조건 분기")');
  if (condNode) {
    await condNode.click();
    await setSubtitle(
      page,
      '04 / 08',
      '노드 파라미터 및 표현식 설정 (Node Inspector)',
      '우측 패널에서 필드 매핑 템플릿과 조건 비교 표현식을 세밀하게 조정합니다.'
    );
    await sleep(8000);
  }

  // Click Validate
  await page.click('button:has-text("검증")');
  await setSubtitle(
    page,
    '04 / 08',
    '사이클 & 스키마 검증 및 불변 버전 게시 (Validate & Publish)',
    '파이프라인 유효성을 실시간 검증하고, ETag 기반 초안 저장 후 불변(Immutable) 버전으로 게시합니다.'
  );
  await sleep(8000);

  // Trigger Execution
  const runBtn = await page.$('button:has-text("실행")');
  if (runBtn && !(await runBtn.isDisabled())) {
    await runBtn.click();
    await page.waitForURL(/\/executions\/[a-f0-9-]+/);
  } else {
    // If already at executions
    const execs = await (await fetch(`${BASE_URL}/api/v1/executions/`, {
      headers: { Cookie: cookieHeader, 'X-SSAK-Request': '1' }
    })).json();
    await page.goto(`${BASE_URL}/executions/${execs.items[0]?.id}`);
  }

  // SCENE 6: Execution Detail & Resilient Recovery (25s)
  console.log('🎥 Scene 6: Execution Detail...');
  await page.waitForSelector('text=노드 진행 상태');
  await setSubtitle(
    page,
    '05 / 08',
    '내구성 실행 & 실시간 SSE 모니터링 (Durable Execution)',
    '트랜잭셔널 아웃박스와 분산 리스 워커가 각 노드를 처리하며, SSE를 통해 실시간 상태를 갱신합니다.'
  );
  await sleep(7000);

  // Open Node Run I/O dialog
  const nodeCard = await page.$('.MuiCard-root:has-text("node-")');
  if (nodeCard) {
    await nodeCard.click();
    await setSubtitle(
      page,
      '05 / 08',
      '스텝별 입출력 JSON 정밀 분석 & 장애 지점 재시도 (Replay)',
      '각 노드의 Input / Output / Error JSON을 즉시 검사하고, 실패 지점부터 이어서 안전하게 재시도합니다.'
    );
    await sleep(8000);
    const closeBtn = await page.$('.MuiDialogTitle-root button');
    if (closeBtn) await closeBtn.click();
    await sleep(2000);
  }

  // SCENE 7: Credentials Vault & Rotation (18s)
  console.log('🎥 Scene 7: Credentials Vault...');
  await page.goto(`${BASE_URL}/credentials`);
  await page.waitForSelector('text=자격증명');
  await setSubtitle(
    page,
    '06 / 08',
    'AES-256 자격증명 금고 & 무중단 키 회전 (Envelope Encryption)',
    'API 키와 클라우드 토큰을 AES-256-GCM으로 암호화 보관하며, 무중단으로 새 버전 회전을 수행합니다.'
  );
  await sleep(6000);

  const rotateBtn = await page.$('button:has-text("회전")');
  if (rotateBtn) {
    await rotateBtn.click();
    await setSubtitle(
      page,
      '06 / 08',
      '무중단 자격증명 회전 (Zero-Downtime Secret Rotation)',
      '기존 워크플로 중단 없이 새 암호화 비밀값을 등록하여 즉시 서비스에 반영합니다.'
    );
    await sleep(6000);
    const closeBtn = await page.$('.MuiDialogActions-root button:has-text("취소")');
    if (closeBtn) await closeBtn.click();
    await sleep(2000);
  }

  // SCENE 8: AI Playground & 256K Tokens (18s)
  console.log('🎥 Scene 8: AI Playground...');
  await page.goto(`${BASE_URL}/ai`);
  await page.waitForSelector('text=AI 플레이그라운드');
  await setSubtitle(
    page,
    '07 / 08',
    'AI 플레이그라운드 & MCP 에이전트 (AI & Model Context Protocol)',
    'OpenAI 호환 SSE 스트리밍 채팅(최대 256K 토큰)과 AI 에이전트 연동용 MCP 엔드포인트를 제공합니다.'
  );
  await sleep(10000);

  // SCENE 9: Admin Settings, Audit Trail & System Health (25s)
  console.log('🎥 Scene 9: Admin & Observability...');
  await page.goto(`${BASE_URL}/admin/settings`);
  await page.waitForSelector('text=일반 설정');
  await setSubtitle(
    page,
    '08 / 08',
    '운영 설정 · 불변 감사 로그 · 시스템 상태 (Enterprise Administration)',
    'Keycloak OIDC Discovery, RBAC 사용자 관리, Trace ID 연계 불변 감사 로그 및 DB 큐 적체량을 진단합니다.'
  );
  await sleep(6000);

  // Click OIDC tab
  await page.click('button[role="tab"]:has-text("Keycloak OIDC")');
  await sleep(5000);

  // Navigate to Audit Log
  await page.goto(`${BASE_URL}/admin/audit`);
  await sleep(6000);

  // Navigate to System Status
  await page.goto(`${BASE_URL}/admin/system`);
  await sleep(6000);

  // SCENE 10: Outro Slide (14s)
  console.log('🎥 Scene 10: Outro Slide...');
  const outroPath = 'file://' + path.join(__dirname, 'video_slides', 'outro.html');
  await page.goto(outroPath);
  await sleep(14000);

  // Close browser to flush video
  console.log('💾 Closing browser and finalizing video stream...');
  const video = page.video();
  await browser.close();

  if (video) {
    const videoPath = await video.path();
    console.log(`Original video saved to: ${videoPath}`);

    // Transcode to clean MP4 using ffmpeg
    console.log(`Transcoding to 1080p MP4: ${OUTPUT_MP4}...`);
    const ffmpegCmd = `"${FFMPEG_BIN}" -y -i "${videoPath}" -c:v libx264 -preset slow -crf 20 -pix_fmt yuv420p -r 30 "${OUTPUT_MP4}"`;
    execSync(ffmpegCmd, { stdio: 'inherit' });
    console.log(`✅ MP4 Video generated successfully: ${OUTPUT_MP4}`);

    // Clean up temporary video dir
    fs.rmSync(VIDEO_TMP_DIR, { recursive: true, force: true });
  }
}

main().catch((err) => {
  console.error('❌ Video generation failed:', err);
  process.exit(1);
});
