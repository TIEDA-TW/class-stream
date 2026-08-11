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
}

function setLang(lang) {
  localStorage.setItem('broadcaster-lang', lang);
  applyI18n();
}

document.addEventListener('DOMContentLoaded', applyI18n);
