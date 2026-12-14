(() => {
  'use strict';

  const i18n = {
    fa: {
      rooms: 'اتاق‌های گفتگو',
      newRoomBtn: '+ اتاق',
      onlineUsers: 'افراد آنلاین',
      shareWifi: '📶 QR اشتراک وای‌فای',
      adminPanel: '🛡️ مدیریت میزبان',
      portalHint: 'در حال استفاده از پنجره وای‌فای هستید. آدرس مستقیم مرورگر:',
      copyUrl: 'کپی آدرس',
      copied: 'کپی شد!',
      msgPlaceholder: 'پیام خود را بنویسید...',
      sendBtn: 'ارسال',
      welcomeTitle: 'به چت محلی AirChatOS خوش آمدید',
      welcomeSub: 'برای شروع گفتگو یک نام مستعار انتخاب کنید. نیازی به اینترنت یا ثبت‌نام نیست.',
      nickPlaceholder: 'مثلاً: علی یا Sara',
      enterChat: 'ورود به چت',
      createRoomTitle: 'ساخت اتاق گفتگوی جدید',
      roomNamePh: 'نام اتاق',
      roomTopicPh: 'موضوع (اختیاری)',
      cancel: 'انصراف',
      create: 'ساختن',
      qrTitle: 'اتصال سریع به وای‌فای',
      close: 'بستن',
      adminTitle: 'پنل مدیریت لپ‌تاپ (Host)',
      pinHint: 'پین ۶ رقمی نمایش‌داده‌شده روی صفحه لپ‌تاپ را وارد کنید:',
      unlock: 'ورود',
      wifiSettings: 'تنظیمات وای‌فای اکسس‌پوینت',
      applyWifi: 'ذخیره و ریستارت AP',
      clearRoom: 'پاک کردن پیام‌های این اتاق',
      refresh: 'بروزرسانی',
      connectedUsers: 'کاربران متصل',
      dhcpDevices: 'دستگاه‌های وای‌فای (DHCP)',
      online: 'متصل (WS)',
      polling: 'متصل (HTTP)',
      offline: 'در حال اتصال...',
      typing: 'در حال نوشتن...',
      replyBtn: 'پاسخ',
      banBtn: 'مسدود',
      unbanBtn: 'آزاد',
      openWifi: 'وای‌فای آزاد (بدون رمز)',
      wpaWifi: 'دارای رمز WPA2',
      kickedMsg: 'شما توسط میزبان از چت مسدود شدید.',
      uploadFailed: 'خطا در ارسال فایل',
      badPin: 'پین اشتباه است',
      callPickerTitle: 'تماس صوتی یا تصویری',
      callPickerHint: 'یکی از افراد آنلاین را برای تماس انتخاب کنید:',
      noPeersOnline: 'فعلاً کاربر دیگری آنلاین نیست.',
      voiceCall: 'تماس صوتی',
      videoCall: 'تماس تصویری',
      incomingVoice: 'تماس صوتی ورودی...',
      incomingVideo: 'تماس تصویری ورودی...',
      answerCall: 'پاسخ',
      declineCall: 'رد تماس',
      callingWait: 'در حال زنگ زدن...',
      callConnected: 'متصل',
      callEnded: 'تماس پایان یافت',
      callBusy: 'کاربر در حال تماس دیگری است',
      callDeclined: 'تماس رد شد',
      callOffline: 'کاربر آفلاین است',
      hangup: 'قطع تماس',
      micDenied: 'دسترسی به میکروفون یا دوربین داده نشد.',
      httpsTitle: 'نیاز به نسخه امن HTTPS برای تماس',
      httpsExplain: 'مرورگر گوشی‌ها برای اجازه دسترسی به میکروفون و دوربین، فقط روی آدرس امن HTTPS کار می‌کند. دکمه زیر را بزنید و در صفحه اخطار امنیتی گزینه ادامه (Proceed) را انتخاب کنید.',
      openHttpsBtn: '🔒 ورود به نسخه امن HTTPS',
      downloadCert: 'دانلود گواهی امنیتی (اختیاری)'
    },
    en: {
      rooms: 'Chat Rooms',
      newRoomBtn: '+ Room',
      onlineUsers: 'Online Users',
      shareWifi: '📶 Share Wi-Fi QR',
      adminPanel: '🛡️ Host Admin',
      portalHint: 'Using Wi-Fi portal window. Direct browser URL:',
      copyUrl: 'Copy URL',
      copied: 'Copied!',
      msgPlaceholder: 'Write a message...',
      sendBtn: 'Send',
      welcomeTitle: 'Welcome to AirChatOS Local Chat',
      welcomeSub: 'Pick a nickname to join the local Wi-Fi chat. No internet required.',
      nickPlaceholder: 'e.g. Ali or Sara',
      enterChat: 'Join Chat',
      createRoomTitle: 'Create New Room',
      roomNamePh: 'Room name',
      roomTopicPh: 'Topic (optional)',
      cancel: 'Cancel',
      create: 'Create',
      qrTitle: 'Quick Wi-Fi Connect',
      close: 'Close',
      adminTitle: 'Laptop Host Admin Panel',
      pinHint: 'Enter the 6-digit PIN shown on the laptop screen:',
      unlock: 'Unlock',
      wifiSettings: 'Wi-Fi Access Point Settings',
      applyWifi: 'Save & Restart AP',
      clearRoom: 'Clear Room Messages',
      refresh: 'Refresh',
      connectedUsers: 'Online Chat Users',
      dhcpDevices: 'Wi-Fi Devices (DHCP)',
      online: 'Live (WS)',
      polling: 'Live (HTTP)',
      offline: 'Connecting...',
      typing: 'is typing...',
      replyBtn: 'Reply',
      banBtn: 'Ban',
      unbanBtn: 'Unban',
      openWifi: 'Open Wi-Fi (No password)',
      wpaWifi: 'WPA2 Protected',
      kickedMsg: 'You were disconnected by the host.',
      uploadFailed: 'File upload failed',
      badPin: 'Invalid PIN',
      callPickerTitle: 'Voice or Video Call',
      callPickerHint: 'Pick an online user to call:',
      noPeersOnline: 'No other users are online right now.',
      voiceCall: 'Voice Call',
      videoCall: 'Video Call',
      incomingVoice: 'Incoming voice call...',
      incomingVideo: 'Incoming video call...',
      answerCall: 'Answer',
      declineCall: 'Decline',
      callingWait: 'Ringing...',
      callConnected: 'Connected',
      callEnded: 'Call ended',
      callBusy: 'User is busy on another call',
      callDeclined: 'Call declined',
      callOffline: 'User is offline',
      hangup: 'Hang Up',
      micDenied: 'Microphone/camera access was denied.',
      httpsTitle: 'HTTPS Required for Calling',
      httpsExplain: 'Mobile browsers require a secure HTTPS URL to grant microphone and camera access. Tap below and choose Proceed on the local certificate notice.',
      openHttpsBtn: '🔒 Switch to HTTPS',
      downloadCert: 'Download Local CA Cert (Optional)'
    }
  };

  const state = {
    lang: localStorage.getItem('airchat_lang') || 'fa',
    theme: localStorage.getItem('airchat_theme') || 'dark',
    clientId: localStorage.getItem('airchat_cid') || genId(),
    nickname: localStorage.getItem('airchat_nick') || '',
    color: localStorage.getItem('airchat_color') || pickColor(),
    room: localStorage.getItem('airchat_room') || 'general',
    rooms: [],
    users: [],
    messages: [],
    lastSeq: 0,
    replyTo: null,
    ws: null,
    wsFailures: 0,
    pollingTimer: null,
    typingTimer: null,
    lastTypingSent: 0,
    adminPin: '',
    gatewayIP: '10.42.0.1',
    httpsPort: 443,
    ssid: 'AirChat-WiFi',
    allowUploads: true,
    allowRooms: true,
    maxUploadMB: 8,
    call: {
      active: false,
      peerId: '',
      peerName: '',
      mode: 'audio',
      pc: null,
      localStream: null,
      remoteStream: null,
      pendingIce: [],
      incoming: null,
      micMuted: false,
      camOff: false,
      timerId: null,
      ringTimer: null,
      audioCtx: null,
      startedAt: 0
    }
  };

  // Restore nick/room/lang if redirected from HTTP -> HTTPS
  if (location.hash && location.hash.length > 1) {
    try {
      const hp = new URLSearchParams(location.hash.slice(1));
      if (hp.get('nick')) {
        state.nickname = hp.get('nick').slice(0, 24);
        localStorage.setItem('airchat_nick', state.nickname);
      }
      if (hp.get('room')) {
        state.room = hp.get('room');
        localStorage.setItem('airchat_room', state.room);
      }
      if (hp.get('lang') === 'fa' || hp.get('lang') === 'en') {
        state.lang = hp.get('lang');
        localStorage.setItem('airchat_lang', state.lang);
      }
      history.replaceState(null, '', location.pathname + location.search);
    } catch (_) {}
  }

  localStorage.setItem('airchat_cid', state.clientId);
  localStorage.setItem('airchat_color', state.color);

  const $ = (id) => document.getElementById(id);

  function genId() {
    return 'u-' + Math.random().toString(36).slice(2, 10) + Date.now().toString(36).slice(-4);
  }

  function pickColor() {
    const colors = ['#38bdf8', '#a78bfa', '#34d399', '#fb7185', '#fbbf24', '#60a5fa', '#2dd4bf'];
    return colors[Math.floor(Math.random() * colors.length)];
  }

  function t(key) {
    return (i18n[state.lang] && i18n[state.lang][key]) || i18n.en[key] || key;
  }

  function applyLangAndTheme() {
    document.documentElement.lang = state.lang;
    document.documentElement.dir = state.lang === 'fa' ? 'rtl' : 'ltr';
    document.documentElement.setAttribute('data-theme', state.theme);
    $('lang-btn').textContent = state.lang === 'fa' ? 'EN' : 'FA';
    $('theme-btn').textContent = state.theme === 'dark' ? '☀️' : '🌙';

    document.querySelectorAll('[data-i18n]').forEach((el) => {
      el.textContent = t(el.dataset.i18n);
    });
    document.querySelectorAll('[data-i18n-placeholder]').forEach((el) => {
      el.placeholder = t(el.dataset.i18nPlaceholder);
    });
  }

  async function init() {
    applyLangAndTheme();
    bindUI();

    try {
      const res = await fetch('/api/info');
      if (res.ok) {
        const info = await res.json();
        state.gatewayIP = info.gateway_ip || '10.42.0.1';
        state.httpsPort = info.https_port || 443;
        state.ssid = info.ssid || 'AirChat-WiFi';
        state.allowUploads = info.allow_file_uploads !== false;
        state.allowRooms = info.allow_custom_rooms !== false;
        state.maxUploadMB = info.max_upload_mb || 8;
        if (!localStorage.getItem('airchat_lang') && info.default_lang) {
          state.lang = info.default_lang;
          applyLangAndTheme();
        }
        $('wifi-badge').textContent = `SSID: ${state.ssid}`;
        $('portal-url-code').textContent = `http://${state.gatewayIP}`;
        if (!state.allowUploads) $('upload-label').classList.add('hidden');
        if (!state.allowRooms) $('new-room-btn').classList.add('hidden');
      }
    } catch (_) {}

    // Show captive portal tip if accessed through hijacked domain or mobile CNA
    const host = location.hostname;
    if (host && host !== state.gatewayIP && host !== 'localhost' && host !== '127.0.0.1' && host !== 'chat.local') {
      $('portal-banner').classList.remove('hidden');
    }

    updateNickUI();
    if (!state.nickname) {
      $('nick-modal').classList.remove('hidden');
      $('nick-input').focus();
    }

    await loadRoomSnapshot(state.room);
    connectRealtime();
  }

  function bindUI() {
    $('menu-btn').onclick = () => {
      $('sidebar').classList.add('open');
      $('sidebar-backdrop').classList.remove('hidden');
    };
    const closeDrawer = () => {
      $('sidebar').classList.remove('open');
      $('sidebar-backdrop').classList.add('hidden');
    };
    $('close-sidebar-btn').onclick = closeDrawer;
    $('sidebar-backdrop').onclick = closeDrawer;

    $('lang-btn').onclick = () => {
      state.lang = state.lang === 'fa' ? 'en' : 'fa';
      localStorage.setItem('airchat_lang', state.lang);
      applyLangAndTheme();
      renderMessages();
    };

    $('theme-btn').onclick = () => {
      state.theme = state.theme === 'dark' ? 'light' : 'dark';
      localStorage.setItem('airchat_theme', state.theme);
      applyLangAndTheme();
    };

    $('nick-chip').onclick = () => {
      $('nick-input').value = state.nickname;
      $('nick-modal').classList.remove('hidden');
      $('nick-input').focus();
    };

    $('nick-form').onsubmit = (e) => {
      e.preventDefault();
      const val = $('nick-input').value.trim();
      if (!val) return;
      state.nickname = val.slice(0, 24);
      localStorage.setItem('airchat_nick', state.nickname);
      updateNickUI();
      $('nick-modal').classList.add('hidden');
      sendPresence();
    };

    $('dismiss-portal-btn').onclick = () => $('portal-banner').classList.add('hidden');
    $('copy-url-btn').onclick = async () => {
      const url = `http://${state.gatewayIP}`;
      try {
        await navigator.clipboard.writeText(url);
        $('copy-url-btn').textContent = t('copied');
        setTimeout(() => ($('copy-url-btn').textContent = t('copyUrl')), 1500);
      } catch (_) {}
    };

    $('new-room-btn').onclick = () => {
      $('room-modal').classList.remove('hidden');
      $('room-name-input').focus();
    };
    $('cancel-room-btn').onclick = () => $('room-modal').classList.add('hidden');
    $('room-form').onsubmit = async (e) => {
      e.preventDefault();
      const name = $('room-name-input').value.trim();
      const topic = $('room-topic-input').value.trim();
      if (!name) return;
      const res = await fetch('/api/rooms', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name, topic })
      });
      if (res.ok) {
        const room = await res.json();
        $('room-modal').classList.add('hidden');
        $('room-name-input').value = '';
        $('room-topic-input').value = '';
        await switchRoom(room.id);
      }
    };

    $('send-btn').onclick = () => submitMessage();
    $('msg-input').addEventListener('keydown', (e) => {
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault();
        submitMessage();
      } else {
        notifyTyping();
      }
    });
    $('msg-input').addEventListener('input', () => {
      const el = $('msg-input');
      el.style.height = 'auto';
      el.style.height = Math.min(el.scrollHeight, 120) + 'px';
    });

    $('file-input').onchange = async (e) => {
      const file = e.target.files[0];
      e.target.value = '';
      if (!file) return;
      if (file.size > state.maxUploadMB * 1024 * 1024) {
        alert(`${t('uploadFailed')} (Max ${state.maxUploadMB} MB)`);
        return;
      }
      const fd = new FormData();
      fd.append('file', file);
      fd.append('client_id', state.clientId);
      fd.append('sender', state.nickname || 'Guest');
      fd.append('color', state.color);
      fd.append('room', state.room);
      if (state.replyTo) fd.append('reply_to', state.replyTo.id);
      const caption = $('msg-input').value.trim();
      if (caption) fd.append('text', caption);

      const res = await fetch('/api/upload', { method: 'POST', body: fd });
      if (!res.ok) {
        alert(t('uploadFailed'));
        return;
      }
      $('msg-input').value = '';
      $('msg-input').style.height = 'auto';
      clearReply();
    };

    $('cancel-reply-btn').onclick = clearReply;

    $('qr-btn').onclick = async () => {
      $('qr-modal').classList.remove('hidden');
      const res = await fetch('/api/wifi-qr');
      if (res.ok) {
        const data = await res.json();
        $('qr-svg-box').innerHTML = data.svg;
        $('qr-ssid-info').textContent = `${data.ssid} • ${data.has_password ? t('wpaWifi') : t('openWifi')}`;
        $('qr-url-info').textContent = data.url;
      }
    };
    $('close-qr-btn').onclick = () => $('qr-modal').classList.add('hidden');
    $('close-img-btn').onclick = () => $('img-modal').classList.add('hidden');
    $('img-modal').onclick = (e) => {
      if (e.target === $('img-modal')) $('img-modal').classList.add('hidden');
    };

    // Admin Modal
    $('admin-btn').onclick = () => {
      $('admin-modal').classList.remove('hidden');
      if (state.adminPin) loadAdminStatus();
    };
    $('close-admin-btn').onclick = () => $('admin-modal').classList.add('hidden');
    $('admin-login-form').onsubmit = async (e) => {
      e.preventDefault();
      state.adminPin = $('admin-pin-input').value.trim();
      const ok = await loadAdminStatus();
      if (!ok) {
        state.adminPin = '';
        $('admin-auth-err').textContent = t('badPin');
        $('admin-auth-err').classList.remove('hidden');
      } else {
        $('admin-auth-err').classList.add('hidden');
      }
    };
    $('adm-refresh-btn').onclick = () => loadAdminStatus();
    $('adm-clear-room-btn').onclick = async () => {
      await fetch('/api/admin/clear', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Admin-PIN': state.adminPin },
        body: JSON.stringify({ room: state.room })
      });
    };
    $('admin-wifi-form').onsubmit = async (e) => {
      e.preventDefault();
      const res = await fetch('/api/admin/wifi', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Admin-PIN': state.adminPin },
        body: JSON.stringify({
          ssid: $('adm-ssid').value.trim(),
          wifi_password: $('adm-pass').value,
          channel: parseInt($('adm-chan').value || '6', 10)
        })
      });
      if (res.ok) {
        loadAdminStatus();
      }
    };

    // Call UI controls
    $('call-picker-btn').onclick = () => {
      renderCallPicker();
      $('call-picker-modal').classList.remove('hidden');
    };
    $('close-call-picker-btn').onclick = () => $('call-picker-modal').classList.add('hidden');
    $('accept-call-btn').onclick = () => acceptIncomingCall();
    $('decline-call-btn').onclick = () => declineIncomingCall();
    $('call-hangup-btn').onclick = () => hangupCall(true);
    $('call-mute-btn').onclick = () => toggleMute();
    $('call-cam-btn').onclick = () => toggleCamera();
    $('close-https-btn').onclick = () => $('https-call-modal').classList.add('hidden');
    $('open-https-btn').onclick = () => {
      const host = location.hostname;
      const portPart = state.httpsPort && state.httpsPort !== 443 ? `:${state.httpsPort}` : '';
      const hash = `#nick=${encodeURIComponent(state.nickname || '')}&room=${encodeURIComponent(state.room)}&lang=${encodeURIComponent(state.lang)}`;
      location.href = `https://${host}${portPart}/${hash}`;
    };
  }

  function updateNickUI() {
    $('nick-label').textContent = state.nickname || (state.lang === 'fa' ? 'مهمان' : 'Guest');
    $('nick-dot').style.background = state.color;
  }

  async function loadRoomSnapshot(roomId) {
    const res = await fetch(`/api/snapshot?room=${encodeURIComponent(roomId)}`);
    if (!res.ok) return;
    const data = await res.json();
    state.room = data.room.id;
    localStorage.setItem('airchat_room', state.room);
    state.rooms = data.rooms || [];
    state.users = data.users || [];
    state.messages = data.messages || [];
    state.lastSeq = data.seq || 0;
    renderRooms();
    renderUsers();
    renderMessages();
    scrollBottom();
  }

  async function switchRoom(roomId) {
    closeSidebarOnMobile();
    clearReply();
    await loadRoomSnapshot(roomId);
    sendPresence();
  }

  function closeSidebarOnMobile() {
    $('sidebar').classList.remove('open');
    $('sidebar-backdrop').classList.add('hidden');
  }

  function connectRealtime() {
    if (state.ws) {
      try { state.ws.close(); } catch (_) {}
      state.ws = null;
    }
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${proto}//${location.host}/ws?cid=${encodeURIComponent(state.clientId)}&room=${encodeURIComponent(state.room)}`;

    let opened = false;
    try {
      const ws = new WebSocket(wsUrl);
      state.ws = ws;

      ws.onopen = () => {
        opened = true;
        state.wsFailures = 0;
        stopPolling();
        setConnStatus('ok', t('online'));
        sendPresence();
      };

      ws.onmessage = (ev) => {
        try {
          handleEvent(JSON.parse(ev.data));
        } catch (_) {}
      };

      ws.onclose = () => {
        state.ws = null;
        if (!opened) state.wsFailures++;
        if (state.wsFailures >= 2) {
          startPolling();
        } else {
          setConnStatus('connecting', t('offline'));
          setTimeout(connectRealtime, 1500);
        }
      };

      ws.onerror = () => {
        try { ws.close(); } catch (_) {}
      };
    } catch (_) {
      startPolling();
    }
  }

  function startPolling() {
    setConnStatus('poll', t('polling'));
    if (state.pollingTimer) return;
    sendPresence();
    state.pollingTimer = setInterval(async () => {
      try {
        const res = await fetch(`/api/events?room=${encodeURIComponent(state.room)}&since=${state.lastSeq}&cid=${encodeURIComponent(state.clientId)}&nick=${encodeURIComponent(state.nickname || 'Guest')}&color=${encodeURIComponent(state.color)}`);
        if (!res.ok) return;
        const data = await res.json();
        if (data.rooms) { state.rooms = data.rooms; renderRooms(); }
        if (data.users) { state.users = data.users; renderUsers(); }
        if (data.messages && data.messages.length) {
          for (const m of data.messages) appendMessage(m);
        }
        if (data.signals && data.signals.length) {
          for (const sig of data.signals) handleEvent(sig);
        }
        if (data.seq && data.seq > state.lastSeq) state.lastSeq = data.seq;
      } catch (_) {}
    }, 1200);
  }

  function stopPolling() {
    if (state.pollingTimer) {
      clearInterval(state.pollingTimer);
      state.pollingTimer = null;
    }
  }

  function setConnStatus(cls, label) {
    const el = $('conn-pill');
    el.className = `conn-pill ${cls}`;
    el.textContent = label;
  }

  function sendWS(obj) {
    if (state.ws && state.ws.readyState === WebSocket.OPEN) {
      state.ws.send(JSON.stringify(obj));
      return true;
    }
    return false;
  }

  function sendPresence() {
    const payload = {
      type: 'presence',
      client_id: state.clientId,
      nickname: state.nickname || 'Guest',
      color: state.color,
      room: state.room
    };
    if (!sendWS(payload)) {
      fetch('/api/presence', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      }).catch(() => {});
    }
  }

  async function submitMessage() {
    const input = $('msg-input');
    const text = input.value.trim();
    if (!text) return;
    if (!state.nickname) {
      $('nick-modal').classList.remove('hidden');
      return;
    }

    const payload = {
      type: 'chat',
      client_id: state.clientId,
      sender: state.nickname,
      color: state.color,
      room: state.room,
      text,
      reply_to: state.replyTo ? state.replyTo.id : ''
    };

    input.value = '';
    input.style.height = 'auto';
    clearReply();

    if (!sendWS(payload)) {
      const res = await fetch('/api/send', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      });
      if (res.ok) {
        const msg = await res.json();
        appendMessage(msg);
      }
    }
  }

  function notifyTyping() {
    const now = Date.now();
    if (now - state.lastTypingSent < 2000) return;
    state.lastTypingSent = now;
    sendWS({ type: 'typing', client_id: state.clientId, sender: state.nickname || 'Guest', room: state.room });
  }

  function handleEvent(ev) {
    if (ev.seq && ev.seq > state.lastSeq) state.lastSeq = ev.seq;

    switch (ev.type) {
      case 'message':
        if (ev.room === state.room && ev.message) {
          appendMessage(ev.message);
        } else if (ev.room !== state.room) {
          loadRoomsOnly();
        }
        break;
      case 'reaction':
        if (ev.room === state.room) {
          const m = state.messages.find((x) => x.id === ev.msg_id);
          if (m) {
            m.reactions = m.reactions || {};
            if (ev.count > 0) m.reactions[ev.emoji] = ev.count;
            else delete m.reactions[ev.emoji];
            renderMessages();
          }
        }
        break;
      case 'presence':
        if (ev.users) { state.users = ev.users; renderUsers(); }
        if (ev.rooms) { state.rooms = ev.rooms; renderRooms(); }
        break;
      case 'room_list':
        if (ev.rooms) { state.rooms = ev.rooms; renderRooms(); }
        break;
      case 'typing':
        if (ev.room === state.room && ev.sender_id !== state.clientId) {
          $('typing-bar').textContent = `${ev.sender} ${t('typing')}`;
          $('typing-bar').classList.remove('hidden');
          clearTimeout(state.typingTimer);
          state.typingTimer = setTimeout(() => $('typing-bar').classList.add('hidden'), 2200);
        }
        break;
      case 'cleared':
        if (ev.room === state.room) {
          state.messages = [];
          renderMessages();
        }
        break;
      case 'kicked':
        alert(t('kickedMsg'));
        stopPolling();
        if (state.ws) state.ws.close();
        break;
      case 'call_offer':
      case 'call_answer':
      case 'call_ice':
      case 'call_reject':
      case 'call_busy':
      case 'call_hangup':
        handleCallSignal(ev);
        break;
    }
  }

  async function loadRoomsOnly() {
    const res = await fetch('/api/snapshot?room=' + encodeURIComponent(state.room));
    if (res.ok) {
      const d = await res.json();
      state.rooms = d.rooms || [];
      renderRooms();
    }
  }

  function appendMessage(msg) {
    if (state.messages.some((m) => m.id === msg.id)) return;
    if (msg.seq > state.lastSeq) state.lastSeq = msg.seq;
    const box = $('messages');
    const nearBottom = box.scrollHeight - box.scrollTop - box.clientHeight < 120;
    state.messages.push(msg);
    if (state.messages.length > 400) state.messages.shift();
    box.appendChild(buildMessageEl(msg));
    if (nearBottom || msg.sender_id === state.clientId) scrollBottom();
  }

  function renderRooms() {
    const list = $('room-list');
    list.innerHTML = '';
    for (const r of state.rooms) {
      const btn = document.createElement('button');
      btn.className = 'room-item' + (r.id === state.room ? ' active' : '');
      btn.onclick = () => switchRoom(r.id);

      const nameSpan = document.createElement('span');
      nameSpan.textContent = `# ${r.name}`;
      const countSpan = document.createElement('span');
      countSpan.className = 'badge';
      countSpan.textContent = r.msg_count || 0;
      btn.append(nameSpan, countSpan);
      list.appendChild(btn);

      if (r.id === state.room) {
        $('current-room-name').textContent = `# ${r.name}`;
        $('current-room-topic').textContent = r.topic || '';
      }
    }
  }

  function renderUsers() {
    const list = $('user-list');
    list.innerHTML = '';
    $('online-count').textContent = state.users.length;
    for (const u of state.users) {
      const row = document.createElement('div');
      row.className = 'user-row';

      const info = document.createElement('div');
      info.className = 'user-info';
      const dot = document.createElement('span');
      dot.className = 'dot';
      dot.style.background = u.color || '#34d399';
      const name = document.createElement('span');
      name.textContent = u.nickname + (u.client_id === state.clientId ? ' ★' : '');
      info.append(dot, name);
      row.appendChild(info);

      if (u.client_id !== state.clientId) {
        const btns = document.createElement('div');
        btns.className = 'user-call-btns';

        const aBtn = document.createElement('button');
        aBtn.className = 'icon-btn small';
        aBtn.title = t('voiceCall');
        aBtn.textContent = '📞';
        aBtn.onclick = () => startCall(u, 'audio');

        const vBtn = document.createElement('button');
        vBtn.className = 'icon-btn small';
        vBtn.title = t('videoCall');
        vBtn.textContent = '📹';
        vBtn.onclick = () => startCall(u, 'video');

        btns.append(aBtn, vBtn);
        row.appendChild(btns);
      }

      list.appendChild(row);
    }
    if (!$('call-picker-modal').classList.contains('hidden')) {
      renderCallPicker();
    }
  }

  function renderCallPicker() {
    const box = $('call-picker-list');
    box.innerHTML = '';
    const peers = state.users.filter((u) => u.client_id !== state.clientId);
    if (!peers.length) {
      const p = document.createElement('p');
      p.className = 'muted';
      p.textContent = t('noPeersOnline');
      box.appendChild(p);
      return;
    }
    for (const u of peers) {
      const row = document.createElement('div');
      row.className = 'admin-item';
      const label = document.createElement('span');
      label.textContent = u.nickname;
      const btns = document.createElement('div');
      btns.className = 'user-call-btns';

      const aBtn = document.createElement('button');
      aBtn.className = 'btn secondary';
      aBtn.textContent = '📞 ' + t('voiceCall');
      aBtn.onclick = () => {
        $('call-picker-modal').classList.add('hidden');
        startCall(u, 'audio');
      };

      const vBtn = document.createElement('button');
      vBtn.className = 'btn primary';
      vBtn.textContent = '📹 ' + t('videoCall');
      vBtn.onclick = () => {
        $('call-picker-modal').classList.add('hidden');
        startCall(u, 'video');
      };

      btns.append(aBtn, vBtn);
      row.append(label, btns);
      box.appendChild(row);
    }
  }

  // --- WebRTC Voice & Video Calling ---
  function canUseWebRTC() {
    return Boolean(navigator.mediaDevices && navigator.mediaDevices.getUserMedia && window.RTCPeerConnection);
  }

  function sendSignal(type, targetId, callMode, payload) {
    const msg = {
      type,
      client_id: state.clientId,
      sender: state.nickname || 'Guest',
      target_id: targetId,
      call_mode: callMode || 'audio',
      payload: payload || null
    };
    if (!sendWS(msg)) {
      fetch('/api/signal', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(msg)
      }).catch(() => {});
    }
  }

  function playTone(freq1, freq2, intervalMs) {
    stopTone();
    try {
      const Ctx = window.AudioContext || window.webkitAudioContext;
      if (!Ctx) return;
      const ctx = new Ctx();
      state.call.audioCtx = ctx;
      const beep = () => {
        if (!state.call.audioCtx) return;
        const now = ctx.currentTime;
        const osc = ctx.createOscillator();
        const gain = ctx.createGain();
        osc.type = 'sine';
        osc.frequency.setValueAtTime(freq1, now);
        if (freq2) osc.frequency.setValueAtTime(freq2, now + 0.18);
        gain.gain.setValueAtTime(0.06, now);
        gain.gain.exponentialRampToValueAtTime(0.001, now + 0.45);
        osc.connect(gain);
        gain.connect(ctx.destination);
        osc.start(now);
        osc.stop(now + 0.46);
      };
      beep();
      state.call.ringTimer = setInterval(beep, intervalMs);
    } catch (_) {}
  }

  function stopTone() {
    if (state.call.ringTimer) {
      clearInterval(state.call.ringTimer);
      state.call.ringTimer = null;
    }
    if (state.call.audioCtx) {
      try { state.call.audioCtx.close(); } catch (_) {}
      state.call.audioCtx = null;
    }
  }

  async function acquireMedia(mode) {
    return navigator.mediaDevices.getUserMedia({
      audio: { echoCancellation: true, noiseSuppression: true },
      video: mode === 'video' ? { facingMode: 'user', width: { ideal: 640 }, height: { ideal: 480 } } : false
    });
  }

  function createPeerConnection(peerId, mode) {
    const pc = new RTCPeerConnection({ iceServers: [] });
    state.call.pc = pc;
    state.call.remoteStream = new MediaStream();
    $('remote-audio').srcObject = state.call.remoteStream;
    $('remote-video').srcObject = state.call.remoteStream;

    if (state.call.localStream) {
      for (const track of state.call.localStream.getTracks()) {
        pc.addTrack(track, state.call.localStream);
      }
    }

    pc.onicecandidate = (ev) => {
      if (ev.candidate) {
        sendSignal('call_ice', peerId, mode, ev.candidate);
      }
    };

    pc.ontrack = (ev) => {
      for (const track of ev.streams[0] ? ev.streams[0].getTracks() : [ev.track]) {
        state.call.remoteStream.addTrack(track);
      }
      if (ev.track.kind === 'video') {
        $('call-audio-stage').classList.add('hidden');
        $('call-video-stage').classList.remove('hidden');
      }
      $('remote-audio').play().catch(() => {});
    };

    pc.onconnectionstatechange = () => {
      const st = pc.connectionState;
      if (st === 'connected') {
        stopTone();
        startCallTimer();
        $('call-status-text').textContent = t('callConnected');
      } else if (st === 'failed' || st === 'closed') {
        if (state.call.active) hangupCall(false);
      }
    };
    return pc;
  }

  async function startCall(peer, mode) {
    closeSidebarOnMobile();
    if (!canUseWebRTC()) {
      $('https-call-modal').classList.remove('hidden');
      return;
    }
    if (state.call.active) return;

    try {
      const stream = await acquireMedia(mode);
      state.call.active = true;
      state.call.peerId = peer.client_id;
      state.call.peerName = peer.nickname;
      state.call.mode = mode;
      state.call.localStream = stream;
      state.call.pendingIce = [];
      state.call.micMuted = false;
      state.call.camOff = false;

      showCallModal(peer.nickname, mode, t('callingWait'), stream);
      playTone(440, 480, 2200);

      const pc = createPeerConnection(peer.client_id, mode);
      const offer = await pc.createOffer();
      await pc.setLocalDescription(offer);
      sendSignal('call_offer', peer.client_id, mode, offer);
    } catch (_) {
      hangupCall(false);
      alert(t('micDenied'));
    }
  }

  async function handleCallSignal(ev) {
    switch (ev.type) {
      case 'call_offer':
        if (state.call.active || state.call.incoming) {
          sendSignal('call_busy', ev.sender_id, ev.call_mode, null);
          return;
        }
        state.call.incoming = ev;
        $('inc-call-name').textContent = ev.sender || 'User';
        $('inc-call-avatar').textContent = ev.call_mode === 'video' ? '📹' : '📞';
        $('inc-call-type').textContent = ev.call_mode === 'video' ? t('incomingVideo') : t('incomingVoice');
        $('incoming-call-modal').classList.remove('hidden');
        playTone(523, 659, 1600);
        break;

      case 'call_answer':
        if (state.call.pc && ev.sender_id === state.call.peerId && ev.payload) {
          stopTone();
          await state.call.pc.setRemoteDescription(new RTCSessionDescription(ev.payload));
          await flushPendingIce();
          startCallTimer();
          $('call-status-text').textContent = t('callConnected');
        }
        break;

      case 'call_ice':
        if (ev.payload) {
          if (state.call.pc && state.call.pc.remoteDescription) {
            try { await state.call.pc.addIceCandidate(new RTCIceCandidate(ev.payload)); } catch (_) {}
          } else {
            state.call.pendingIce.push(ev.payload);
          }
        }
        break;

      case 'call_reject':
        if (state.call.active && ev.sender_id === state.call.peerId) {
          hangupCall(false);
          alert(t('callDeclined'));
        }
        break;

      case 'call_busy':
        if (state.call.active && ev.sender_id === state.call.peerId) {
          hangupCall(false);
          alert(t('callBusy'));
        }
        break;

      case 'call_hangup':
        if (state.call.incoming && ev.sender_id === state.call.incoming.sender_id) {
          stopTone();
          state.call.incoming = null;
          $('incoming-call-modal').classList.add('hidden');
        } else if (state.call.active && ev.sender_id === state.call.peerId) {
          const wasOffline = ev.reason === 'offline';
          hangupCall(false);
          if (wasOffline) alert(t('callOffline'));
        }
        break;
    }
  }

  async function acceptIncomingCall() {
    const ev = state.call.incoming;
    if (!ev) return;
    stopTone();
    $('incoming-call-modal').classList.add('hidden');
    state.call.incoming = null;

    if (!canUseWebRTC()) {
      sendSignal('call_reject', ev.sender_id, ev.call_mode, null);
      $('https-call-modal').classList.remove('hidden');
      return;
    }

    const mode = ev.call_mode === 'video' ? 'video' : 'audio';
    try {
      const stream = await acquireMedia(mode);
      state.call.active = true;
      state.call.peerId = ev.sender_id;
      state.call.peerName = ev.sender || 'User';
      state.call.mode = mode;
      state.call.localStream = stream;
      state.call.micMuted = false;
      state.call.camOff = false;

      showCallModal(state.call.peerName, mode, t('callConnected'), stream);
      const pc = createPeerConnection(ev.sender_id, mode);
      await pc.setRemoteDescription(new RTCSessionDescription(ev.payload));
      await flushPendingIce();
      const answer = await pc.createAnswer();
      await pc.setLocalDescription(answer);
      sendSignal('call_answer', ev.sender_id, mode, answer);
      startCallTimer();
    } catch (_) {
      sendSignal('call_reject', ev.sender_id, mode, null);
      hangupCall(false);
      alert(t('micDenied'));
    }
  }

  function declineIncomingCall() {
    const ev = state.call.incoming;
    stopTone();
    $('incoming-call-modal').classList.add('hidden');
    state.call.incoming = null;
    if (ev) sendSignal('call_reject', ev.sender_id, ev.call_mode, null);
  }

  async function flushPendingIce() {
    if (!state.call.pc) return;
    while (state.call.pendingIce.length) {
      const cand = state.call.pendingIce.shift();
      try { await state.call.pc.addIceCandidate(new RTCIceCandidate(cand)); } catch (_) {}
    }
  }

  function showCallModal(peerName, mode, statusText, localStream) {
    $('call-peer-name').textContent = peerName;
    $('call-status-text').textContent = statusText;
    $('call-timer').textContent = '00:00';
    $('call-mute-btn').classList.remove('muted-off');
    $('call-cam-btn').classList.remove('muted-off');
    if (mode === 'video') {
      $('call-audio-stage').classList.add('hidden');
      $('call-video-stage').classList.remove('hidden');
      $('call-cam-btn').classList.remove('hidden');
      $('local-video').srcObject = localStream;
    } else {
      $('call-audio-stage').classList.remove('hidden');
      $('call-video-stage').classList.add('hidden');
      $('call-cam-btn').classList.add('hidden');
    }
    $('call-modal').classList.remove('hidden');
  }

  function startCallTimer() {
    if (state.call.timerId) return;
    state.call.startedAt = Date.now();
    state.call.timerId = setInterval(() => {
      const sec = Math.floor((Date.now() - state.call.startedAt) / 1000);
      const mm = String(Math.floor(sec / 60)).padStart(2, '0');
      const ss = String(sec % 60).padStart(2, '0');
      $('call-timer').textContent = `${mm}:${ss}`;
    }, 1000);
  }

  function toggleMute() {
    if (!state.call.localStream) return;
    state.call.micMuted = !state.call.micMuted;
    for (const tr of state.call.localStream.getAudioTracks()) {
      tr.enabled = !state.call.micMuted;
    }
    $('call-mute-btn').classList.toggle('muted-off', state.call.micMuted);
  }

  function toggleCamera() {
    if (!state.call.localStream) return;
    state.call.camOff = !state.call.camOff;
    for (const tr of state.call.localStream.getVideoTracks()) {
      tr.enabled = !state.call.camOff;
    }
    $('call-cam-btn').classList.toggle('muted-off', state.call.camOff);
  }

  function hangupCall(notifyPeer) {
    stopTone();
    if (notifyPeer && state.call.peerId) {
      sendSignal('call_hangup', state.call.peerId, state.call.mode, null);
    }
    if (state.call.timerId) {
      clearInterval(state.call.timerId);
      state.call.timerId = null;
    }
    if (state.call.pc) {
      try { state.call.pc.close(); } catch (_) {}
      state.call.pc = null;
    }
    if (state.call.localStream) {
      for (const tr of state.call.localStream.getTracks()) tr.stop();
      state.call.localStream = null;
    }
    state.call.remoteStream = null;
    state.call.active = false;
    state.call.peerId = '';
    state.call.peerName = '';
    state.call.pendingIce = [];
    $('remote-audio').srcObject = null;
    $('remote-video').srcObject = null;
    $('local-video').srcObject = null;
    $('call-modal').classList.add('hidden');
  }

  function renderMessages() {
    const box = $('messages');
    box.innerHTML = '';
    for (const m of state.messages) {
      box.appendChild(buildMessageEl(m));
    }
  }

  function buildMessageEl(m) {
    const own = m.sender_id === state.clientId;
    const wrap = document.createElement('div');
    wrap.className = 'msg-wrap' + (own ? ' own' : '');

    const bubble = document.createElement('div');
    bubble.className = 'msg-bubble';

    const meta = document.createElement('div');
    meta.className = 'msg-meta';
    const sender = document.createElement('span');
    sender.className = 'msg-sender';
    sender.textContent = m.sender;
    if (!own) sender.style.color = m.color || 'var(--primary)';

    const time = document.createElement('span');
    time.className = 'msg-time';
    time.textContent = formatTime(m.created_at);
    meta.append(sender, time);
    bubble.appendChild(meta);

    if (m.reply_to) {
      const rq = document.createElement('div');
      rq.className = 'msg-reply-quote';
      rq.textContent = `${m.reply_from}: ${m.reply_text}`;
      bubble.appendChild(rq);
    }

    if (m.text) {
      const txt = document.createElement('div');
      txt.className = 'msg-text';
      txt.textContent = m.text;
      bubble.appendChild(txt);
    }

    if (m.media) {
      const mw = document.createElement('div');
      mw.className = 'msg-media';
      if (m.media.is_image) {
        const img = document.createElement('img');
        img.className = 'msg-img';
        img.src = m.media.url;
        img.alt = m.media.filename;
        img.loading = 'lazy';
        img.onclick = () => {
          $('lightbox-img').src = m.media.url;
          $('img-modal').classList.remove('hidden');
        };
        mw.appendChild(img);
      } else {
        const a = document.createElement('a');
        a.className = 'msg-file';
        a.href = m.media.url;
        a.download = m.media.filename;
        a.textContent = `📎 ${m.media.filename} (${formatSize(m.media.size)})`;
        mw.appendChild(a);
      }
      bubble.appendChild(mw);
    }

    wrap.appendChild(bubble);

    const actions = document.createElement('div');
    actions.className = 'msg-actions';

    if (m.reactions) {
      for (const [emoji, cnt] of Object.entries(m.reactions)) {
        if (cnt > 0) {
          const rc = document.createElement('button');
          rc.className = 'react-chip';
          rc.textContent = `${emoji} ${cnt}`;
          rc.onclick = () => toggleReaction(m.id, emoji);
          actions.appendChild(rc);
        }
      }
    }

    const tools = document.createElement('span');
    tools.className = 'msg-quick-tools';
    for (const em of ['❤️', '👍', '😂']) {
      const rb = document.createElement('button');
      rb.className = 'react-chip';
      rb.textContent = em;
      rb.onclick = () => toggleReaction(m.id, em);
      tools.appendChild(rb);
    }
    const repBtn = document.createElement('button');
    repBtn.className = 'react-chip';
    repBtn.textContent = t('replyBtn');
    repBtn.onclick = () => setReply(m);
    tools.appendChild(repBtn);

    actions.appendChild(tools);
    wrap.appendChild(actions);
    return wrap;
  }

  function toggleReaction(msgId, emoji) {
    const payload = { type: 'reaction', client_id: state.clientId, room: state.room, msg_id: msgId, emoji };
    if (!sendWS(payload)) {
      fetch('/api/react', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
      }).then(() => loadRoomSnapshot(state.room));
    }
  }

  function setReply(m) {
    state.replyTo = m;
    $('reply-author').textContent = m.sender;
    $('reply-snippet').textContent = m.text || (m.media ? `📎 ${m.media.filename}` : '');
    $('reply-bar').classList.remove('hidden');
    $('msg-input').focus();
  }

  function clearReply() {
    state.replyTo = null;
    $('reply-bar').classList.add('hidden');
  }

  async function loadAdminStatus() {
    const res = await fetch('/api/admin/status', {
      headers: { 'X-Admin-PIN': state.adminPin }
    });
    if (!res.ok) return false;
    const data = await res.json();
    $('admin-auth-box').classList.add('hidden');
    $('admin-body').classList.remove('hidden');

    const sys = data.system || {};
    $('adm-ssid').value = sys.ssid || '';
    $('adm-chan').value = sys.channel || 6;

    const statsEl = $('admin-sys-stats');
    statsEl.innerHTML = '';
    const cards = [
      ['AP', sys.ap_state || '-'],
      ['Interface', sys.interface || '-'],
      ['RAM', sys.mem_total_mb ? `${sys.mem_used_mb}/${sys.mem_total_mb} MB` : 'Preview'],
      ['Uptime', sys.uptime || '-'],
      ['Users', String(data.online_users || 0)],
      ['Messages', String(data.total_messages || 0)]
    ];
    for (const [k, v] of cards) {
      const c = document.createElement('div');
      c.className = 'sys-stat';
      c.innerHTML = `<span>${k}</span><b></b>`;
      c.querySelector('b').textContent = v;
      statsEl.appendChild(c);
    }

    const uList = $('admin-users-list');
    uList.innerHTML = '';
    for (const u of data.users || []) {
      const row = document.createElement('div');
      row.className = 'admin-item';
      const info = document.createElement('span');
      info.textContent = `${u.nickname} (${u.ip}) • #${u.room}`;
      const banBtn = document.createElement('button');
      banBtn.className = 'btn danger';
      banBtn.textContent = t('banBtn');
      banBtn.onclick = async () => {
        await fetch('/api/admin/ban', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', 'X-Admin-PIN': state.adminPin },
          body: JSON.stringify({ ip: u.ip })
        });
        loadAdminStatus();
      };
      row.append(info, banBtn);
      uList.appendChild(row);
    }

    const lList = $('admin-leases-list');
    lList.innerHTML = '';
    for (const l of sys.leases || []) {
      const row = document.createElement('div');
      row.className = 'admin-item';
      row.textContent = `${l.hostname || 'Device'} • ${l.ip} • ${l.mac}`;
      lList.appendChild(row);
    }
    return true;
  }

  function scrollBottom() {
    const box = $('messages');
    box.scrollTop = box.scrollHeight;
  }

  function formatTime(iso) {
    try {
      const d = new Date(iso);
      return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    } catch (_) {
      return '';
    }
  }

  function formatSize(bytes) {
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
  }

  init();
})();
