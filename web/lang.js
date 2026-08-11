// 極簡雙語切換：data-i18n 屬性 + 字典，無框架、無建置流程（符合 SPEC.md 純 vanilla 原則）。
// 切換後存在 localStorage，預設繁體中文。
const I18N = {
  'zh-Hant': {
    hostTitle: '老師端（Phase 1 驗證版）',
    hostBrowserNote: '此頁需要 <b>Chrome 或 Edge</b>（Safari 桌面版不支援 getDisplayMedia 螢幕擷取）。<br><b>學生端不受此限制</b>——iPad 用 Chrome 或內建瀏覽器都可以觀看畫面。',
    joinHint: '學生請掃描 QR Code，或輸入以下網址：',
    startBtn: '開始廣播',
    stopBtn: '結束廣播',
    statusIdle: '尚未開始',
    statusRequesting: '請求螢幕擷取權限...',
    statusWaiting: '已連線，等待學生加入...',
    statusBroadcasting: '廣播中',
    statusStopped: '廣播已停止',
    helpLink: '📖 使用說明（含連線疑難排解）',
    viewerCount: '目前連線學生數：',
    viewerTitle: '學生端 — 觀看畫面 (Phase 1 驗證版)',
    connecting: '連線中...',
    connected: '已連線',
    disconnectedRetry: '連線中斷，3 秒後重試...',
    notBroadcasting: '尚未開播，請稍候再試: ',
    playBlocked: '畫面已連線但播放被瀏覽器擋下，請點擊畫面: ',
    helpTitle: '使用說明',
    helpBack: '← 返回老師端',

    helpTeacherHeading: '老師端操作流程',
    helpTeacherStep1: '雙擊執行檔（Windows：<code>broadcaster-windows-amd64.exe</code>；macOS：對應晶片版本），會自動開啟瀏覽器並顯示老師頁。',
    helpTeacherStep2: '<b>Windows 首次執行</b>：可能跳出藍色的「Windows 已保護您的電腦」畫面（SmartScreen），這是因為執行檔沒有付費數位簽章，屬正常現象。點「其他資訊」→「仍要執行」即可。',
    helpTeacherStep3: '<b>macOS 首次執行</b>：可能顯示「無法打開，因為來自不明開發者」。請在執行檔上按右鍵（或按住 Control 點擊）→「打開」→ 再次點「打開」確認即可，之後不會再出現。',
    helpTeacherStep4: '<b>Windows 防火牆</b>：可能跳出「Windows 安全性快訊」詢問，請勾選「私人網路」與「公用網路」後按「允許存取」。',
    helpTeacherStep5: '老師頁請務必用 <b>Chrome 或 Edge</b> 開啟（Safari 桌面版不支援螢幕擷取）。',
    helpTeacherStep6: '點擊「開始廣播」，選擇要分享的視窗（例如 Roblox Studio），確認分享。',
    helpTeacherStep7: '老師頁會顯示 QR Code 與網址，請學生掃描或輸入網址加入。',
    helpTeacherStep8: '要結束時點擊「結束廣播」，或直接點瀏覽器分享列上的「停止分享」。',

    helpStudentHeading: '學生端連線流程',
    helpStudentStep1: '掃描老師頁顯示的 QR Code，或在瀏覽器輸入老師提供的網址（例如 <code>https://192.168.0.81:8443/viewer</code>）。',
    helpStudentStep2: '因為使用的是自行產生的安全憑證，瀏覽器會顯示「<b>不安全</b>」或「<b>您的連線不是私人連線</b>」等警告，這是<b>正常現象</b>，不代表有安全風險——因為所有連線都在教室內部網路，不會離開教室。',
    helpStudentStep3: '依照下方各瀏覽器的步驟，點選「繼續前往」即可，之後同一台設備不會再顯示警告。',

    helpWarnIOS: '<b>iOS Safari：</b> 網址列會顯示紅色「不安全」。點一下網址列的警告圖示 → 「顯示詳細資訊」→ 「造訪此網站」→ 再次確認「造訪網站」。',
    helpWarnAndroid: '<b>Android Chrome：</b> 頁面顯示「你的連線不是私人連線」。點選「進階」→ 「繼續前往（不安全）」。',
    helpWarnDesktop: '<b>桌面版 Chrome / Edge：</b> 網址列顯示「不安全」。點頁面上的「進階」連結 → 「繼續前往...（不安全）」。',

    helpTroubleHeading: '連不上怎麼辦',
    helpTroubleWifi: '<b>確認同一個 Wi-Fi：</b> 老師與學生的設備必須連在同一個路由器（或同一個網段）下。若教室有 Wi-Fi 訊號延伸器，請確認延伸器是「中繼模式」而非「獨立路由模式」，否則學生端會被分到不同網段而連不上。',
    helpTroubleFirewall: '<b>Windows 防火牆：</b> 若老師電腦第一次執行時不小心按了「取消」，或只勾選了「公用網路」，可到「Windows 安全性」→「防火牆與網路保護」→「允許應用程式通過防火牆」，找到 <code>broadcaster.exe</code>，把「私人」欄位勾起來。',
    helpTroubleBlack: '<b>黑畫面但顯示已連線：</b> 稍等 3 秒讓系統自動請求關鍵影格；若持續黑畫面，請重新整理學生端頁面。',

    classroomLabelPlaceholder: '教室名稱（例如：教室A / 王老師）',
    errorPrefix: '錯誤: ',
  },
  en: {
    hostTitle: 'Teacher Console (Phase 1 Validation)',
    hostBrowserNote: 'This page requires <b>Chrome or Edge</b> (desktop Safari does not support getDisplayMedia screen capture).<br><b>Students are not affected by this restriction</b> — iPad users can watch with Chrome or the built-in browser.',
    joinHint: 'Students: scan the QR code or enter this URL:',
    startBtn: 'Start Broadcast',
    stopBtn: 'Stop Broadcast',
    statusIdle: 'Not started',
    statusRequesting: 'Requesting screen capture permission...',
    statusWaiting: 'Connected, waiting for students...',
    statusBroadcasting: 'Broadcasting',
    statusStopped: 'Broadcast stopped',
    helpLink: '📖 Help & Connection Troubleshooting',
    viewerCount: 'Connected students: ',
    viewerTitle: 'Student View (Phase 1 Validation)',
    connecting: 'Connecting...',
    connected: 'Connected',
    disconnectedRetry: 'Disconnected, retrying in 3s...',
    notBroadcasting: 'Broadcast not started yet, please wait: ',
    playBlocked: 'Connected but playback was blocked by the browser, tap the screen: ',
    helpTitle: 'Help',
    helpBack: '← Back to Teacher Console',

    helpTeacherHeading: 'Teacher: Getting Started',
    helpTeacherStep1: 'Double-click the executable (Windows: <code>broadcaster-windows-amd64.exe</code>; macOS: the build matching your chip). Your browser will open automatically to the teacher page.',
    helpTeacherStep2: '<b>Windows, first run</b>: you may see a blue "Windows protected your PC" (SmartScreen) screen. This is expected because the executable is not signed with a paid certificate. Click "More info" → "Run anyway".',
    helpTeacherStep3: '<b>macOS, first run</b>: you may see "cannot be opened because it is from an unidentified developer". Right-click (or Control-click) the file → "Open" → confirm "Open" again. This only happens once.',
    helpTeacherStep4: '<b>Windows Firewall</b>: a "Windows Security Alert" may appear. Check both "Private networks" and "Public networks", then click "Allow access".',
    helpTeacherStep5: 'Open the teacher page in <b>Chrome or Edge</b> (desktop Safari does not support screen capture).',
    helpTeacherStep6: 'Click "Start Broadcast" and choose the window to share (e.g. Roblox Studio), then confirm.',
    helpTeacherStep7: 'The teacher page shows a QR code and URL — have students scan it or type in the URL to join.',
    helpTeacherStep8: 'To end the session, click "Stop Broadcast", or use "Stop sharing" in the browser\'s native share bar.',

    helpStudentHeading: 'Student: Connecting',
    helpStudentStep1: 'Scan the QR code shown on the teacher page, or type the URL your teacher gives you (e.g. <code>https://192.168.0.81:8443/viewer</code>).',
    helpStudentStep2: 'Because the server uses a self-signed certificate, your browser will show a "<b>Not secure</b>" or "<b>Your connection is not private</b>" warning. This is <b>expected</b> and not a security risk — all traffic stays inside the classroom network and never leaves it.',
    helpStudentStep3: 'Follow the steps below for your browser and tap through to the site. The same device will not show this warning again.',

    helpWarnIOS: '<b>iOS Safari:</b> the address bar shows a red "Not Secure" mark. Tap the warning icon in the address bar → "Show Details" → "visit this website" → confirm "Visit Website" again.',
    helpWarnAndroid: '<b>Android Chrome:</b> the page shows "Your connection is not private". Tap "Advanced" → "Proceed to ... (unsafe)".',
    helpWarnDesktop: '<b>Desktop Chrome / Edge:</b> the address bar shows "Not secure". Click "Advanced" on the page → "Proceed to ... (unsafe)".',

    helpTroubleHeading: 'Troubleshooting Connection Issues',
    helpTroubleWifi: '<b>Same Wi-Fi network:</b> the teacher and students must be on the same router (or same subnet). If the classroom uses a Wi-Fi extender, make sure it runs in "repeater/bridge mode" rather than "standalone router mode" — otherwise students land on a different subnet and cannot connect.',
    helpTroubleFirewall: '<b>Windows Firewall:</b> if "Cancel" was clicked by mistake on first run, or only "Public networks" was checked, go to "Windows Security" → "Firewall & network protection" → "Allow an app through firewall", find <code>broadcaster.exe</code>, and check the "Private" column.',
    helpTroubleBlack: '<b>Connected but black screen:</b> wait about 3 seconds for the system to request a keyframe automatically. If it stays black, refresh the student page.',

    classroomLabelPlaceholder: 'Classroom name (e.g. Room A / Mr. Wang)',
    errorPrefix: 'Error: ',
  },
};

function currentLang() {
  return localStorage.getItem('broadcaster-lang') || 'zh-Hant';
}

function t(key) {
  const dict = I18N[currentLang()] || I18N['zh-Hant'];
  return dict[key] || key;
}

function applyI18n() {
  document.documentElement.lang = currentLang() === 'en' ? 'en' : 'zh-Hant';
  document.querySelectorAll('[data-i18n]').forEach(el => {
    el.innerHTML = t(el.getAttribute('data-i18n'));
  });
  document.querySelectorAll('[data-i18n-placeholder]').forEach(el => {
    el.placeholder = t(el.getAttribute('data-i18n-placeholder'));
  });
}

function setLang(lang) {
  localStorage.setItem('broadcaster-lang', lang);
  applyI18n();
}

document.addEventListener('DOMContentLoaded', applyI18n);
