// mcp-my-tg Web UI — vanilla JS, no build step

const $ = (sel, ctx = document) => ctx.querySelector(sel);
const $$ = (sel, ctx = document) => [...ctx.querySelectorAll(sel)];

const api = {
  async get(path) {
    const res = await fetch(`/api${path}`);
    return res.json();
  },
  async post(path, body) {
    const res = await fetch(`/api${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
    return res.json();
  },
  async put(path, body) {
    const res = await fetch(`/api${path}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
    return res.json();
  },
};

function toast(msg) {
  let el = $('#toast');
  if (!el) {
    el = document.createElement('div');
    el.id = 'toast';
    el.className = 'toast';
    document.body.appendChild(el);
  }
  el.textContent = msg;
  el.classList.add('show');
  setTimeout(() => el.classList.remove('show'), 2000);
}

// --- Pages ---

const pages = {
  async dashboard() {
    const [status, authState] = await Promise.all([
      api.get('/status'),
      api.get('/auth/status'),
    ]);

    let cacheStats = { file_count: 0, total_size: 0 };
    try { cacheStats = await api.get('/media/cache/stats'); } catch {}

    return `
      <h2>Dashboard</h2>
      <div class="card">
        <div class="card-row">
          <span>Telegram Connection</span>
          <span><span class="status-dot ${status.connected ? 'online' : 'offline'}"></span>${status.connected ? 'Connected' : 'Disconnected'}</span>
        </div>
        <div class="card-row">
          <span>Authenticated</span>
          <span>${authState.authenticated ? '&#10003; ' + (authState.phone || 'Yes') : '&#10007; No'}</span>
        </div>
        <div class="card-row">
          <span>Mode</span>
          <span class="tag ${status.mode}">${status.mode || 'readonly'}</span>
        </div>
        <div class="card-row">
          <span>Allowed Folders</span>
          <span>${status.folders || 0} ${status.folders === 0 ? '(all)' : ''}</span>
        </div>
        <div class="card-row">
          <span>Allowed Chats</span>
          <span>${status.chats || 0} ${status.chats === 0 ? '(all)' : ''}</span>
        </div>
        <div class="card-row">
          <span>Media Cache</span>
          <span>${cacheStats.file_count} files (${formatBytes(cacheStats.total_size)})</span>
        </div>
        <div class="card-row">
          <span>Setup</span>
          <span>${status.setup_done ? '&#10003; Complete' : 'Not complete — <a href="#" data-page="setup">Run wizard</a>'}</span>
        </div>
      </div>
      ${!status.setup_done ? '<p>Run the <a href="#" data-page="setup">Setup Wizard</a> to get started.</p>' : ''}

      <h3>MCP Configuration</h3>
      <div class="card">
        <p style="color: var(--text-dim); margin-bottom: 12px;">Add to <code>~/.claude/settings.json</code> or <code>.cursor/mcp.json</code>:</p>
        <div class="snippet" id="dash-snippet">
{
  "mcpServers": {
    "my-telegram": {
      "command": "mcp-my-tg",
      "args": ["serve"]
    }
  }
}<button class="btn-sm copy-btn" onclick="copyDashSnippet()">Copy</button>
        </div>
      </div>
    `;
  },

  async folders() {
    try {
      const fResult = await api.get('/folders');
      const cResult = await api.get('/chats?limit=200');
      if (!Array.isArray(fResult)) throw new Error(fResult.error || 'Failed to load folders');
      if (!Array.isArray(cResult)) throw new Error(cResult.error || 'Failed to load chats');
      cachedFolders = fResult;
      cachedChats = cResult;
      selectedFolderFilter = null;
    } catch (e) {
      return `<h2>Folders & Chats</h2><div class="card"><p>Connect to Telegram first. ${e.message || ''}</p><p style="margin-top:8px">Run <code>./mcp-my-tg web</code> and complete auth.</p></div>`;
    }

    const enabledFolderCount = cachedFolders.filter(f => f.enabled).length;
    const enabledChatCount = cachedChats.filter(c => c.enabled).length;
    const allFoldersOn = enabledFolderCount === cachedFolders.length;
    const allChatsOn = enabledChatCount === cachedChats.length;

    return `
      <h2>Folders & Chats</h2>
      <div style="display: flex; gap: 16px;">
        <div style="flex: 1; min-width: 250px;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
            <h3 style="margin:0">Folders</h3>
            <div style="display: flex; gap: 6px;">
              <button class="btn-sm btn-outline" onclick="toggleAllFolders(true)">All on</button>
              <button class="btn-sm btn-outline" onclick="toggleAllFolders(false)">All off</button>
            </div>
          </div>
          <div class="card" id="folders-container">
            ${cachedFolders.length === 0 ? '<p style="color: var(--text-dim)">No folders found</p>' :
              cachedFolders.map(f => `
                <div class="chat-item folder-item ${selectedFolderFilter === f.id ? 'selected' : ''}" data-folder-id="${f.id}">
                  <label class="toggle" onclick="event.stopPropagation()">
                    <input type="checkbox" data-folder="${f.title}" ${f.enabled ? 'checked' : ''} onchange="toggleFolder(this)">
                    <span class="slider"></span>
                  </label>
                  <span class="chat-title" style="cursor:pointer" onclick="selectFolderFilter(${f.id}, '${f.title}')">${f.emoji || ''} ${f.title}</span>
                  <span class="chat-type">${f.chat_count}</span>
                </div>
              `).join('')}
          </div>
          <p style="color: var(--text-dim); font-size: 12px; margin-top: 8px;">Click folder name to filter chats. Toggle to allow/deny AI access.</p>
        </div>
        <div style="flex: 1.5;">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px;">
            <h3 style="margin:0" id="chats-header">Chats <span style="color: var(--text-dim); font-size: 13px;">(${cachedChats.length})</span></h3>
            <div style="display: flex; gap: 6px;">
              <button class="btn-sm btn-outline" onclick="toggleAllVisibleChats(true)">All on</button>
              <button class="btn-sm btn-outline" onclick="toggleAllVisibleChats(false)">All off</button>
            </div>
          </div>
          <div class="field">
            <input type="text" id="chat-search" placeholder="Search chats..." oninput="filterChats(this.value)">
          </div>
          <div class="card chat-list" id="chats-container">
            ${renderChats(cachedChats)}
          </div>
        </div>
      </div>
    `;
  },

  async settings() {
    const cfg = await api.get('/config');
    const mediaCfg = await api.get('/config/media');

    return `
      <h2>Settings</h2>

      <h3>Telegram API</h3>
      <div class="card">
        <div class="card-row">
          <span>API ID</span>
          <span>${cfg.telegram.api_id || 'Not set'}</span>
        </div>
        <div class="card-row">
          <span>API Hash</span>
          <span>${cfg.telegram.has_hash ? '&#8226;&#8226;&#8226;&#8226;&#8226;&#8226;&#8226;&#8226; (set)' : 'Not set'}</span>
        </div>
        <div class="card-row">
          <span></span>
          <button class="btn-sm btn-outline" onclick="navigateTo('setup')">Change credentials</button>
        </div>
      </div>

      <h3>Access Mode</h3>
      <div class="card">
        <div class="card-row">
          <span>Mode</span>
          <div>
            <select id="mode-select" onchange="updateMode(this.value)">
              <option value="readonly" ${cfg.access.mode === 'readonly' ? 'selected' : ''}>Read Only</option>
              <option value="readwrite" ${cfg.access.mode === 'readwrite' ? 'selected' : ''}>Read & Write</option>
            </select>
          </div>
        </div>
      </div>

      <h3>Transcription</h3>
      <div class="card">
        <div class="card-row">
          <span>Enabled</span>
          <label class="toggle">
            <input type="checkbox" id="transcription-enabled" ${mediaCfg.transcription.enabled ? 'checked' : ''} onchange="updateTranscription()">
            <span class="slider"></span>
          </label>
        </div>
        <div class="field" style="margin-top: 12px">
          <label>Provider Preset</label>
          <div class="presets">
            <button class="preset" onclick="setPreset('openai')">OpenAI</button>
            <button class="preset" onclick="setPreset('polza')">polza.ai</button>
            <button class="preset" onclick="setPreset('groq')">Groq</button>
            <button class="preset" onclick="setPreset('custom')">Custom</button>
          </div>
        </div>
        <div class="field">
          <label>Base URL</label>
          <input type="text" id="transcription-url" value="${mediaCfg.transcription.base_url || ''}" onchange="updateTranscription()">
        </div>
        <div class="field">
          <label>API Key</label>
          <div style="display: flex; gap: 8px;">
            <input type="password" id="transcription-key" placeholder="${mediaCfg.transcription.has_api_key ? '••••••••' : 'Enter API key'}" onchange="updateTranscription()">
            <button class="btn-sm btn-outline" onclick="toggleKeyVisibility()">Show</button>
          </div>
        </div>
        <div class="field">
          <label>Model</label>
          <input type="text" id="transcription-model" value="${mediaCfg.transcription.model || ''}" onchange="updateTranscription()">
        </div>
        <button class="btn-sm" onclick="testTranscription()">Test Connection</button>
      </div>

      <h3>Auto-transcribe Voice</h3>
      <div class="card">
        <div class="card-row">
          <span>Automatically transcribe voice messages when reading chats</span>
          <label class="toggle">
            <input type="checkbox" id="auto-transcribe" ${mediaCfg.auto_transcribe_voice ? 'checked' : ''} onchange="updateAutoTranscribe()">
            <span class="slider"></span>
          </label>
        </div>
      </div>

      <h3>Media Cache</h3>
      <div class="card" id="cache-card"></div>
    `;
  },

  async setup() {
    return `
      <h2>Setup Wizard</h2>
      <div class="steps-indicator" id="steps-indicator"></div>
      <div id="wizard">
        ${wizardStep(1, 'Telegram API Credentials', `
          <p style="color: var(--text-dim); margin-bottom: 16px;">
            Get your API credentials at <a href="https://my.telegram.org" target="_blank" style="color: var(--accent)">my.telegram.org</a>
            &rarr; API development tools &rarr; Create application
          </p>
          <div class="field">
            <label>API ID</label>
            <input type="number" id="w-api-id" placeholder="12345678">
          </div>
          <div class="field">
            <label>API Hash</label>
            <input type="text" id="w-api-hash" placeholder="abcdef1234567890">
          </div>
        `)}
        ${wizardStep(2, 'Phone Verification', `
          <div class="field">
            <label>Phone Number (with country code)</label>
            <input type="tel" id="w-phone" placeholder="+79991234567">
          </div>
          <div id="w-code-section" style="display: none;">
            <div class="field">
              <label>Verification Code</label>
              <input type="text" id="w-code" placeholder="12345" maxlength="6">
            </div>
          </div>
          <div id="w-2fa-section" style="display: none;">
            <div class="field">
              <label>2FA Password</label>
              <input type="password" id="w-2fa" placeholder="Your 2FA password">
            </div>
          </div>
          <div id="w-auth-status" style="margin-top: 8px;"></div>
        `)}
        ${wizardStep(3, 'Transcription (Optional)', `
          <p style="color: var(--text-dim); margin-bottom: 16px;">
            Configure voice message transcription. You can skip this and set it up later.
          </p>
          <div class="presets" style="margin-bottom: 16px;">
            <button class="preset" onclick="setWizardPreset('openai')">OpenAI</button>
            <button class="preset" onclick="setWizardPreset('polza')">polza.ai</button>
            <button class="preset" onclick="setWizardPreset('groq')">Groq</button>
            <button class="preset" onclick="setWizardPreset('custom')">Custom</button>
          </div>
          <div class="field">
            <label>Base URL</label>
            <input type="text" id="w-tr-url" value="https://api.openai.com/v1">
          </div>
          <div class="field">
            <label>API Key</label>
            <input type="password" id="w-tr-key" placeholder="sk-...">
          </div>
          <div class="field">
            <label>Model</label>
            <input type="text" id="w-tr-model" value="whisper-1">
          </div>
        `)}
        ${wizardStep(4, 'Access Mode', `
          <div class="field">
            <label>Mode</label>
            <select id="w-mode">
              <option value="readonly" selected>Read Only — AI can only read your messages</option>
              <option value="readwrite">Read & Write — AI can also send messages as you</option>
            </select>
          </div>
          <p style="color: var(--text-dim); margin-top: 8px;">You can configure folder/chat access on the Folders page after setup.</p>
        `)}
        ${wizardStep(5, 'Done!', `
          <p style="margin-bottom: 16px;">Add this to your Claude Code settings:</p>
          <div class="snippet" id="w-snippet">
{
  "mcpServers": {
    "my-telegram": {
      "command": "mcp-my-tg",
      "args": ["serve"]
    }
  }
}<button class="btn-sm copy-btn" onclick="copySnippet()">Copy</button>
          </div>
          <p style="color: var(--text-dim); margin-top: 16px;">
            Paste into <code>~/.claude/settings.json</code> or <code>.cursor/mcp.json</code>
          </p>
        `)}
      </div>
      <div style="display: flex; gap: 12px; margin-top: 24px;">
        <button id="w-prev" class="btn-outline" onclick="wizardPrev()" style="display: none;">Back</button>
        <button id="w-next" onclick="wizardNext()">Next</button>
      </div>
    `;
  },
};

// --- Wizard ---

let wizardCurrentStep = 1;
const WIZARD_TOTAL = 5;

function wizardStep(n, title, content) {
  return `<div class="wizard-step card" data-step="${n}"><h3>Step ${n}: ${title}</h3>${content}</div>`;
}

function updateWizardUI() {
  $$('.wizard-step').forEach(el => {
    el.classList.toggle('active', parseInt(el.dataset.step) === wizardCurrentStep);
  });

  const indicator = $('#steps-indicator');
  if (indicator) {
    indicator.innerHTML = Array.from({ length: WIZARD_TOTAL }, (_, i) => {
      const n = i + 1;
      const cls = n < wizardCurrentStep ? 'done' : n === wizardCurrentStep ? 'current' : '';
      return `<div class="step-dot ${cls}"></div>`;
    }).join('');
  }

  const prev = $('#w-prev');
  const next = $('#w-next');
  if (prev) prev.style.display = wizardCurrentStep > 1 ? '' : 'none';
  if (next) {
    next.textContent = wizardCurrentStep === WIZARD_TOTAL ? 'Finish' : wizardCurrentStep === 3 ? 'Skip / Next' : 'Next';
  }
}

async function wizardNext() {
  try {
    if (wizardCurrentStep === 1) {
      const apiId = parseInt($('#w-api-id').value);
      const apiHash = $('#w-api-hash').value.trim();
      if (!apiId || !apiHash) { toast('Fill in API ID and Hash'); return; }
      await api.post('/auth/credentials', { api_id: apiId, api_hash: apiHash });
      toast('Credentials saved');
    }
    if (wizardCurrentStep === 2) {
      // Check if already authenticated.
      const authStatus = await api.get('/auth/status');
      if (!authStatus.authenticated) {
        const phone = $('#w-phone').value.trim();
        const codeSection = $('#w-code-section');
        const code = $('#w-code')?.value?.trim();
        const twoFa = $('#w-2fa')?.value?.trim();

        if (!code && codeSection.style.display === 'none') {
          if (!phone) { toast('Enter phone number'); return; }
          await api.post('/auth/phone', { phone });
          codeSection.style.display = 'block';
          $('#w-auth-status').textContent = 'Code sent! Check Telegram or SMS.';
          toast('Code sent');
          return;
        }

        if (code && !twoFa) {
          const result = await api.post('/auth/code', { code });
          if (result.status === 'need_2fa') {
            $('#w-2fa-section').style.display = 'block';
            $('#w-auth-status').textContent = '2FA required. Enter your password.';
            return;
          }
          if (result.error) { toast(result.error); return; }
          toast('Authenticated!');
        }

        if (twoFa) {
          const result = await api.post('/auth/2fa', { password: twoFa });
          if (result.error) { toast(result.error); return; }
          toast('Authenticated!');
        }
      }
    }
    if (wizardCurrentStep === 3) {
      const url = $('#w-tr-url').value.trim();
      const key = $('#w-tr-key').value.trim();
      const model = $('#w-tr-model').value.trim();
      if (key) {
        await api.put('/config/media', {
          transcription: { enabled: true, base_url: url, api_key: key, model: model },
        });
        toast('Transcription configured');
      }
    }
    if (wizardCurrentStep === 4) {
      const mode = $('#w-mode').value;
      await api.put('/config', { mode });
      toast('Mode saved');
    }
    if (wizardCurrentStep === WIZARD_TOTAL) {
      await api.post('/setup/complete');
      toast('Setup complete!');
      navigateTo('dashboard');
      return;
    }
  } catch (err) {
    toast('Error: ' + err.message);
    return;
  }

  wizardCurrentStep++;
  updateWizardUI();
}

function wizardPrev() {
  if (wizardCurrentStep > 1) {
    wizardCurrentStep--;
    updateWizardUI();
  }
}

// --- Preset helpers ---

const presets = {
  openai:  { url: 'https://api.openai.com/v1', model: 'whisper-1' },
  polza:   { url: 'https://api.polza.ai/api/v1', model: 'whisper-1' },
  groq:    { url: 'https://api.groq.com/openai/v1', model: 'whisper-large-v3-turbo' },
  custom:  { url: '', model: '' },
};

function setPreset(name) {
  const p = presets[name];
  const urlEl = $('#transcription-url');
  const modelEl = $('#transcription-model');
  if (urlEl) urlEl.value = p.url;
  if (modelEl) modelEl.value = p.model;
  $$('.presets .preset').forEach(el => el.classList.remove('active'));
  event.target.classList.add('active');
  updateTranscription();
}

function setWizardPreset(name) {
  const p = presets[name];
  const urlEl = $('#w-tr-url');
  const modelEl = $('#w-tr-model');
  if (urlEl) urlEl.value = p.url;
  if (modelEl) modelEl.value = p.model;
}

// --- Settings actions ---

async function updateMode(mode) {
  await api.put('/config', { mode });
  toast('Mode updated');
}

async function updateTranscription() {
  const enabled = $('#transcription-enabled')?.checked;
  const url = $('#transcription-url')?.value;
  const key = $('#transcription-key')?.value;
  const model = $('#transcription-model')?.value;

  const body = { transcription: { enabled } };
  if (url) body.transcription.base_url = url;
  if (key) body.transcription.api_key = key;
  if (model) body.transcription.model = model;

  await api.put('/config/media', body);
  toast('Saved');
}

async function updateAutoTranscribe() {
  const enabled = $('#auto-transcribe')?.checked;
  await api.put('/config/media', { auto_transcribe_voice: enabled });
  toast('Saved');
}

async function testTranscription() {
  const res = await api.post('/media/test-transcribe');
  toast(res.message || res.error || 'Test complete');
}

function toggleKeyVisibility() {
  const input = $('#transcription-key');
  input.type = input.type === 'password' ? 'text' : 'password';
}

function copySnippet() {
  const text = $('#w-snippet')?.textContent?.replace('Copy', '').trim();
  navigator.clipboard.writeText(text);
  toast('Copied!');
}

function copyDashSnippet() {
  const text = $('#dash-snippet')?.textContent?.replace('Copy', '').trim();
  navigator.clipboard.writeText(text);
  toast('Copied!');
}

// --- Folder/Chat toggles ---

let cachedFolders = [];
let cachedChats = [];
let selectedFolderFilter = null;
let savePending = null;

// When config has never been explicitly configured (empty lists = "all allowed"),
// materialize full explicit lists so that removing items actually persists.
function ensureExplicitLists(cfg) {
  const folders = cfg.access?.folders || [];
  const chats = cfg.access?.chats || [];
  if (cfg.access?.configured) {
    return { folders: [...folders], chats: [...chats] };
  }
  // Not yet configured: treat as all enabled.
  return {
    folders: cachedFolders.map(f => f.title),
    chats: cachedChats.map(c => String(c.id)),
  };
}

function renderChats(chats) {
  if (chats.length === 0) return '<p style="color: var(--text-dim); padding: 8px;">No chats</p>';
  return chats.map(c => `
    <div class="chat-item" data-title="${c.title?.toLowerCase() || ''}" data-chat-id="${c.id}">
      <label class="toggle">
        <input type="checkbox" data-chat="${c.id}" ${c.enabled ? 'checked' : ''} onchange="toggleChat(this)">
        <span class="slider"></span>
      </label>
      <span class="chat-title">${c.title || 'Unknown'}</span>
      <span class="chat-type">${c.type}</span>
      ${c.unread_count > 0 ? `<span class="tag">${c.unread_count}</span>` : ''}
    </div>
  `).join('');
}

function filterChats(query) {
  const q = query.toLowerCase();
  $$('#chats-container .chat-item').forEach(el => {
    el.style.display = el.dataset.title.includes(q) ? '' : 'none';
  });
}

// Select a folder to filter chats panel (just visual, no API calls).
function selectFolderFilter(folderId, folderTitle) {
  selectedFolderFilter = selectedFolderFilter === folderId ? null : folderId;

  // Highlight selected folder.
  $$('.folder-item').forEach(el => {
    el.classList.toggle('selected', parseInt(el.dataset.folderId) === selectedFolderFilter);
  });

  const header = $('#chats-header');
  if (selectedFolderFilter) {
    // Filter cached chats by folder's chat_ids.
    const folder = cachedFolders.find(f => f.id === folderId);
    const idSet = new Set((folder?.chat_ids || []).map(Number));
    const filtered = cachedChats.filter(c => idSet.has(c.id));
    $('#chats-container').innerHTML = renderChats(filtered);
    if (header) header.innerHTML = `Chats in "${folderTitle}" <span style="color: var(--text-dim); font-size: 13px;">(${filtered.length})</span>`;
  } else {
    $('#chats-container').innerHTML = renderChats(cachedChats);
    if (header) header.innerHTML = `Chats <span style="color: var(--text-dim); font-size: 13px;">(${cachedChats.length})</span>`;
  }
}

// Debounced save to avoid spamming API on bulk toggle.
function debouncedSave(data) {
  clearTimeout(savePending);
  savePending = setTimeout(async () => {
    await api.put('/config', data);
    toast('Saved');
  }, 300);
}

async function toggleFolder(el) {
  const folderName = el.dataset.folder;
  const folderId = parseInt(el.closest('.folder-item')?.dataset?.folderId);

  // Get chat IDs from cached folder data (no extra API call).
  const folder = cachedFolders.find(f => f.id === folderId);
  const folderChatIds = (folder?.chat_ids || []).map(String);

  const cfg = await api.get('/config');
  let { folders, chats } = ensureExplicitLists(cfg);

  if (el.checked) {
    if (!folders.includes(folderName)) folders.push(folderName);
    const set = new Set(chats);
    folderChatIds.forEach(id => set.add(id));
    chats = [...set];
  } else {
    folders = folders.filter(f => f !== folderName);
    const removeSet = new Set(folderChatIds);
    chats = chats.filter(c => !removeSet.has(c));
  }

  await api.put('/config', { folders, chats });

  // Update chat checkboxes in UI.
  const enable = el.checked;
  folderChatIds.forEach(id => {
    const cb = $(`#chats-container input[data-chat="${id}"]`);
    if (cb) cb.checked = enable;
  });

  toast(enable ? `${folderName}: ${folderChatIds.length} chats enabled` : `${folderName}: chats disabled`);
}

async function toggleChat(el) {
  const chatId = el.dataset.chat;
  const cfg = await api.get('/config');
  let { folders, chats } = ensureExplicitLists(cfg);

  if (el.checked) {
    if (!chats.includes(chatId)) chats.push(chatId);
  } else {
    chats = chats.filter(c => c !== chatId);
  }

  debouncedSave({ folders, chats });
}

async function toggleAllFolders(enable) {
  const folders = enable ? cachedFolders.map(f => f.title) : [];
  const chats = enable ? cachedChats.map(c => String(c.id)) : [];

  await api.put('/config', { folders, chats });

  // Update all UI checkboxes.
  $$('.folder-item input[type="checkbox"]').forEach(el => { el.checked = enable; });
  $$('#chats-container input[type="checkbox"]').forEach(el => { el.checked = enable; });

  toast(enable ? `All folders & ${cachedChats.length} chats enabled` : 'All folders & chats disabled');
}

async function toggleAllVisibleChats(enable) {
  // Get IDs of currently visible chats.
  const visibleIds = [];
  $$('#chats-container .chat-item').forEach(el => {
    if (el.style.display !== 'none') {
      visibleIds.push(el.dataset.chatId);
    }
  });

  const cfg = await api.get('/config');
  let { folders, chats } = ensureExplicitLists(cfg);

  if (enable) {
    const set = new Set(chats);
    visibleIds.forEach(id => set.add(id));
    chats = [...set];
  } else {
    const removeSet = new Set(visibleIds);
    chats = chats.filter(c => !removeSet.has(c));
  }

  await api.put('/config', { folders, chats });

  // Update UI checkboxes.
  $$('#chats-container .chat-item').forEach(el => {
    if (el.style.display !== 'none') {
      const cb = el.querySelector('input[type="checkbox"]');
      if (cb) cb.checked = enable;
    }
  });

  toast(enable ? `${visibleIds.length} chats enabled` : `${visibleIds.length} chats disabled`);
}

// --- Navigation ---

async function navigateTo(page) {
  const content = $('#content');
  if (!pages[page]) page = 'dashboard';

  $$('#sidebar a').forEach(a => a.classList.toggle('active', a.dataset.page === page));

  content.innerHTML = '<p style="color: var(--text-dim)">Loading...</p>';
  try {
    content.innerHTML = await pages[page]();

    // Post-render hooks.
    if (page === 'setup') {
      wizardCurrentStep = 1;
      updateWizardUI();
    }
    if (page === 'settings') {
      loadCacheCard();
    }
  } catch (err) {
    content.innerHTML = `<div class="card"><p style="color: var(--danger)">Error: ${err.message}</p></div>`;
  }
}

async function loadCacheCard() {
  const card = $('#cache-card');
  if (!card) return;
  try {
    const stats = await api.get('/media/cache/stats');
    card.innerHTML = `
      <div class="card-row">
        <span>Files cached</span>
        <span>${stats.file_count}</span>
      </div>
      <div class="card-row">
        <span>Size</span>
        <span>${formatBytes(stats.total_size)} / ${formatBytes(stats.max_size)}</span>
      </div>
      <div class="card-row">
        <span></span>
        <button class="btn-sm btn-danger" onclick="clearCache()">Clear Cache</button>
      </div>
    `;
  } catch {}
}

async function clearCache() {
  await api.post('/media/cache/clear');
  toast('Cache cleared');
  loadCacheCard();
}

function formatBytes(bytes) {
  if (!bytes) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
}

// --- Init ---

document.addEventListener('click', (e) => {
  const link = e.target.closest('[data-page]');
  if (link) {
    e.preventDefault();
    navigateTo(link.dataset.page);
  }
});

// Auto-redirect to setup if not configured.
(async () => {
  try {
    const status = await api.get('/status');
    navigateTo(status.setup_done ? 'dashboard' : 'setup');
  } catch {
    navigateTo('dashboard');
  }
})();
