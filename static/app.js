/* ============================================================
   CoolCalc AI — Frontend Logic
   Multi-turn chat · Session management · Dynamic project panel
   ============================================================ */

'use strict';

// ── State ──────────────────────────────────────────────────────
let sessionId   = null;
let isLoading   = false;

// ── DOM refs ───────────────────────────────────────────────────
const chatMessages  = document.getElementById('chatMessages');
const chatInput     = document.getElementById('chatInput');
const sendBtn       = document.getElementById('sendBtn');
const statusDot     = document.getElementById('statusDot');
const statusText    = document.getElementById('statusText');

const projectEmpty  = document.getElementById('projectEmpty');
const templateCard  = document.getElementById('templateCard');
const progressCard  = document.getElementById('progressCard');
const dataCard      = document.getElementById('dataCard');
const missingCard   = document.getElementById('missingCard');

// ── Textarea: auto-resize ──────────────────────────────────────
chatInput.addEventListener('input', () => {
  chatInput.style.height = 'auto';
  chatInput.style.height = Math.min(chatInput.scrollHeight, 120) + 'px';
});

// ── Keyboard: Enter = send, Shift+Enter = newline ──────────────
chatInput.addEventListener('keydown', (e) => {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault();
    sendMessage();
  }
});

// ── Example prompts (click to fill input) ─────────────────────
document.querySelectorAll('.examples li').forEach((li) => {
  li.addEventListener('click', () => {
    const text = li.textContent.replace(/[""]/g, '').trim();
    chatInput.value = text;
    chatInput.focus();
    chatInput.style.height = 'auto';
    chatInput.style.height = Math.min(chatInput.scrollHeight, 120) + 'px';
  });
});

// ── Core: send message ─────────────────────────────────────────
async function sendMessage() {
  const message = chatInput.value.trim();
  if (!message || isLoading) return;

  appendMessage('user', message);
  chatInput.value = '';
  chatInput.style.height = 'auto';

  setLoading(true);
  const typingEl = appendTypingIndicator();

  try {
    const res = await fetch('/api/chat', {
      method:  'POST',
      headers: { 'Content-Type': 'application/json' },
      body:    JSON.stringify({ session_id: sessionId || '', message }),
    });

    const data = await res.json();
    typingEl.remove();
    setLoading(false);

    if (data.error) {
      appendMessage('assistant', `⚠️ ${data.error}`);
      setStatus('error', 'Error');
      return;
    }

    if (data.session_id) sessionId = data.session_id;

    if (data.assistant_message) {
      appendMessage('assistant', data.assistant_message);
    }

    updateProjectPanel(data);

  } catch (err) {
    typingEl.remove();
    setLoading(false);
    appendMessage('assistant', '⚠️ Could not reach the server. Make sure the Go backend is running on port 8080.');
    setStatus('error', 'Disconnected');
  }
}

// ── Append a chat bubble ───────────────────────────────────────
function appendMessage(role, content) {
  const el    = document.createElement('div');
  el.className = `message ${role}`;

  const avatar = role === 'assistant' ? 'AI' : 'You';
  const time   = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });

  el.innerHTML = `
    <div class="message-avatar">${avatar}</div>
    <div class="message-body">
      <div class="message-bubble">${renderMarkdown(content)}</div>
      <div class="message-time">${time}</div>
    </div>`;

  chatMessages.appendChild(el);
  scrollToBottom();
  return el;
}

// ── Typing indicator ───────────────────────────────────────────
function appendTypingIndicator() {
  const el    = document.createElement('div');
  el.className = 'typing-indicator';
  el.innerHTML = `
    <div class="message-avatar" style="
      background: linear-gradient(135deg,#3b82f6,#06b6d4);
      color:#fff; font-size:10px; font-weight:700;
      width:34px; height:34px; border-radius:12px;
      display:flex; align-items:center; justify-content:center;
      flex-shrink:0;">AI</div>
    <div class="typing-dots">
      <div class="typing-dot"></div>
      <div class="typing-dot"></div>
      <div class="typing-dot"></div>
    </div>`;
  chatMessages.appendChild(el);
  scrollToBottom();
  return el;
}

// ── Minimal markdown renderer ──────────────────────────────────
// Supports: **bold**, *accent/em*, plain text → <p>
function renderMarkdown(text) {
  // Escape HTML first
  text = text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');

  // Inline: **bold**
  text = text.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>');
  // Inline: *accent*
  text = text.replace(/\*(.+?)\*/g, '<em>$1</em>');

  // Split by newlines into paragraphs
  const paras = text.split(/\n+/).map(p => p.trim()).filter(Boolean);
  return paras.map(p => `<p>${p}</p>`).join('');
}

// ── Scroll chat to bottom ──────────────────────────────────────
function scrollToBottom() {
  requestAnimationFrame(() => {
    chatMessages.scrollTop = chatMessages.scrollHeight;
  });
}

// ── Loading state ──────────────────────────────────────────────
function setLoading(on) {
  isLoading        = on;
  sendBtn.disabled = on;
  chatInput.disabled = on;
  setStatus(on ? 'loading' : 'ready', on ? 'Processing…' : 'Ready');
}

// ── Status indicator ───────────────────────────────────────────
function setStatus(type, label) {
  statusDot.className = `status-dot${type !== 'ready' ? ' ' + type : ''}`;
  statusText.textContent = label;
}

// ── Template icon map ──────────────────────────────────────────
const TEMPLATE_ICONS = {
  install_central_hvac:          '🏠',
  replace_central_hvac:          '🔄',
  install_central_ac:            '❄',
  replace_central_ac:            '🔄',
  install_central_ac_furnace:    '🔥',
  replace_central_ac_furnace:    '🔄',
  install_hybrid_heat:           '⚡',
  replace_hybrid_heat:           '🔄',
  install_mini_split:            '💨',
  install_single_zone_mini_split:'💨',
  improve_iaq:                   '🌿',
  replace_thermostat:            '🌡',
};

// ── Update right-side project panel ───────────────────────────
function updateProjectPanel(data) {
  const hasTemplate = Boolean(data.template);

  // Empty state
  projectEmpty.style.display = hasTemplate ? 'none' : 'flex';

  if (!hasTemplate) return;

  // ── Template card ──────────────────────────────────────────
  templateCard.classList.remove('hidden');

  const icon = TEMPLATE_ICONS[data.template.key] || '❄';
  document.getElementById('templateIcon').textContent = icon;
  document.getElementById('templateTitle').textContent      = data.template.title;
  document.getElementById('templateDescription').textContent = data.template.description;
  document.getElementById('workscopeId').textContent        = JSON.stringify(data.template.workscope_id);

  // ── Progress card ──────────────────────────────────────────
  progressCard.classList.remove('hidden');

  const pct = data.progress ?? 0;
  document.getElementById('progressPct').textContent    = `${pct}%`;
  document.getElementById('progressFill').style.width   = `${pct}%`;

  const pctEl = document.getElementById('progressPct');
  if (data.status === 'complete') {
    pctEl.style.color = 'var(--green)';
    document.getElementById('progressMeta').textContent = '✅ All information collected!';
  } else {
    pctEl.style.color = 'var(--green)';
    const rem = (data.missing_fields ?? []).length;
    document.getElementById('progressMeta').textContent =
      rem === 1 ? '1 field remaining' : `${rem} fields remaining`;
  }

  // ── Collected data card ────────────────────────────────────
  const fields = data.collected_fields ?? [];
  if (fields.length > 0) {
    dataCard.classList.remove('hidden');
    document.getElementById('dataBadge').textContent =
      `${fields.length} field${fields.length !== 1 ? 's' : ''}`;

    const container = document.getElementById('dataFields');
    container.innerHTML = '';

    fields.forEach((f) => {
      const row  = document.createElement('div');
      row.className = 'data-field';

      const valDisplay = formatFieldValue(f.value);

      row.innerHTML = `
        <span class="data-field-label">${escHtml(f.label)}</span>
        <span class="data-field-right">
          <span class="data-field-value">${escHtml(valDisplay)}</span>
          ${f.unit ? `<span class="data-field-unit">${escHtml(f.unit)}</span>` : ''}
          <span class="data-field-check">✓</span>
        </span>`;

      container.appendChild(row);
    });
  } else {
    dataCard.classList.add('hidden');
  }

  // ── Missing fields card ────────────────────────────────────
  const missing = data.missing_fields ?? [];
  if (missing.length > 0 && data.status !== 'complete') {
    missingCard.classList.remove('hidden');
    const container = document.getElementById('missingFields');
    container.innerHTML = '';

    missing.forEach((key) => {
      const isCurrent = key === data.current_field;
      const row = document.createElement('div');
      row.className = `missing-field${isCurrent ? ' current' : ''}`;

      const label = humanizeKey(key);
      row.innerHTML = `
        <div class="missing-dot"></div>
        <span>${escHtml(label)}</span>
        ${isCurrent ? '<span class="missing-asking">← asking now</span>' : ''}`;

      container.appendChild(row);
    });
  } else {
    missingCard.classList.add('hidden');
  }

  // ── Complete banner ────────────────────────────────────────
  if (data.status === 'complete') {
    missingCard.classList.add('hidden');
    renderCompleteBanner();
  }
}

// ── Complete banner (rendered once) ───────────────────────────
function renderCompleteBanner() {
  if (document.getElementById('completeBanner')) return;

  const banner = document.createElement('div');
  banner.id        = 'completeBanner';
  banner.className = 'complete-banner';
  banner.innerHTML = `
    <div class="complete-icon">🎉</div>
    <div class="complete-title">Project Complete!</div>
    <div class="complete-sub">All required information has been collected successfully.</div>
    <button class="new-project-btn" id="newProjectBtn">
      ＋ &nbsp;Start New Project
    </button>`;

  document.getElementById('projectPanel').appendChild(banner);
  document.getElementById('newProjectBtn').addEventListener('click', resetConversation);
}

// ── Reset to initial state ─────────────────────────────────────
function resetConversation() {
  sessionId = null;

  // Clear chat — restore welcome message
  chatMessages.innerHTML = `
    <div class="message assistant" id="welcomeMsg">
      <div class="message-avatar">AI</div>
      <div class="message-body">
        <div class="message-bubble">
          <p>Hello! I'm your <strong>CoolCalc AI</strong> assistant. I'll help you set up a new HVAC project by asking a few targeted questions.</p>
          <p>Start by describing what you need — for example:</p>
          <ul class="examples">
            <li><em>"I need to install a mini-split for two bedrooms"</em></li>
            <li><em>"My central AC is 15 years old and needs replacing"</em></li>
            <li><em>"I want to improve the air quality in my home"</em></li>
          </ul>
        </div>
        <div class="message-time">Just now</div>
      </div>
    </div>`;

  // Re-attach example click handlers
  document.querySelectorAll('.examples li').forEach((li) => {
    li.addEventListener('click', () => {
      const text = li.textContent.replace(/[""]/g, '').trim();
      chatInput.value = text;
      chatInput.focus();
      chatInput.style.height = 'auto';
      chatInput.style.height = Math.min(chatInput.scrollHeight, 120) + 'px';
    });
  });

  // Reset project panel
  projectEmpty.style.display = 'flex';
  templateCard.classList.add('hidden');
  progressCard.classList.add('hidden');
  dataCard.classList.add('hidden');
  missingCard.classList.add('hidden');

  const banner = document.getElementById('completeBanner');
  if (banner) banner.remove();

  setStatus('ready', 'Ready');
  chatInput.focus();
}

// ── Helpers ────────────────────────────────────────────────────

/** Format a raw field value for display */
function formatFieldValue(val) {
  if (val === null || val === undefined) return '–';
  if (typeof val === 'number') {
    // Display integers without decimals, floats with 1dp
    return Number.isInteger(val) ? val.toLocaleString() : val.toFixed(1);
  }
  if (typeof val === 'string') {
    // Convert snake_case enum values to readable labels
    return val.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase());
  }
  return String(val);
}

/** Convert a snake_case field key to a human-readable label */
function humanizeKey(key) {
  return key
    .replace(/_/g, ' ')
    .replace(/\b\w/g, c => c.toUpperCase());
}

/** Minimal HTML escaping for dynamic text inserted via innerHTML */
function escHtml(str) {
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

// ── Init ───────────────────────────────────────────────────────
window.addEventListener('load', () => {
  chatInput.focus();
});