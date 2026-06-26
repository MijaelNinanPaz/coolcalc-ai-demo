/* ============================================================
   CoolCalc AI — Frontend Logic v2
   4-Stage HVAC Intake Agent
   ============================================================ */

'use strict';

// ── State ──────────────────────────────────────────────────────
let sessionId      = null;
let isLoading      = false;
let currentStage   = 0;
let totalCandidates = 0;  // initial candidate count for disambiguation bar

// ── DOM refs ───────────────────────────────────────────────────
const chatMessages    = document.getElementById('chatMessages');
const chatInput       = document.getElementById('chatInput');
const sendBtn         = document.getElementById('sendBtn');
const statusDot       = document.getElementById('statusDot');
const statusText      = document.getElementById('statusText');

const projectEmpty    = document.getElementById('projectEmpty');
const templateCard    = document.getElementById('templateCard');
const disambigCard    = document.getElementById('disambigCard');
const configCard      = document.getElementById('configCard');
const progressCard    = document.getElementById('progressCard');
const dataCard        = document.getElementById('dataCard');
const missingCard     = document.getElementById('missingCard');

// Stage progress steps (index 0–3 = stages 1–4)
const steps       = [1, 2, 3, 4].map(n => document.getElementById(`step${n}`));
const connectors  = document.querySelectorAll('.step-connector');

// ── Template Icons ─────────────────────────────────────────────
const TEMPLATE_ICONS = {
  install_furnace:               '🔥',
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

// ── Input auto-resize ──────────────────────────────────────────
chatInput.addEventListener('input', () => {
  chatInput.style.height = 'auto';
  chatInput.style.height = Math.min(chatInput.scrollHeight, 120) + 'px';
});

// ── Keyboard: Enter = send, Shift+Enter = newline ──────────────
chatInput.addEventListener('keydown', (e) => {
  if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); sendMessage(); }
});

// ── Example prompt clicks ──────────────────────────────────────
function attachExampleListeners() {
  document.querySelectorAll('.examples li').forEach((li) => {
    li.addEventListener('click', () => {
      chatInput.value = li.textContent.replace(/[""]/g, '').trim();
      chatInput.focus();
      chatInput.style.height = 'auto';
      chatInput.style.height = Math.min(chatInput.scrollHeight, 120) + 'px';
    });
  });
}
attachExampleListeners();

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
console.log(data)
    if (data.assistant_message) {
      const badge = stageBadge(data.stage, data.status);
      appendMessage('assistant', data.assistant_message, badge);
    }

    updateProjectPanel(data);
    updateStageProgress(data.stage);

  } catch (err) {
    typingEl.remove();
    setLoading(false);
    appendMessage('assistant', '⚠️ Could not reach the server. Make sure the Go backend is running on port 8080.');
    setStatus('error', 'Disconnected');
  }
}

// ── Append a chat bubble ───────────────────────────────────────
function appendMessage(role, content, badgeHtml = '') {
  const el     = document.createElement('div');
  el.className = `message ${role}`;

  const avatar = role === 'assistant' ? 'AI' : 'You';
  const time   = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });

  el.innerHTML = `
    <div class="message-avatar">${avatar}</div>
    <div class="message-body">
      ${badgeHtml ? `<div>${badgeHtml}</div>` : ''}
      <div class="message-bubble">${renderMarkdown(content)}</div>
      <div class="message-time">${time}</div>
    </div>`;

  chatMessages.appendChild(el);
  scrollToBottom();
  return el;
}

// ── Typing indicator ───────────────────────────────────────────
function appendTypingIndicator() {
  const el     = document.createElement('div');
  el.className = 'typing-indicator';
  el.innerHTML = `
    <div class="message-avatar" style="
      background:linear-gradient(135deg,#3b82f6,#06b6d4);color:#fff;
      font-size:10px;font-weight:700;width:32px;height:32px;border-radius:12px;
      display:flex;align-items:center;justify-content:center;flex-shrink:0">AI</div>
    <div class="typing-dots">
      <div class="typing-dot"></div><div class="typing-dot"></div><div class="typing-dot"></div>
    </div>`;
  chatMessages.appendChild(el);
  scrollToBottom();
  return el;
}

// ── Stage badge HTML ───────────────────────────────────────────
function stageBadge(stage, status) {
  if (!stage || stage < 2) return '';
  const badges = {
    resolving:  { cls: 'resolving',  icon: '🔍', label: 'Narrowing Configuration' },
    collecting: { cls: 'collecting', icon: '📋', label: 'Collecting Details' },
    complete:   { cls: 'complete',   icon: '✅', label: 'Project Complete' },
  };
  const b = badges[status];
  if (!b) return '';
  return `<span class="stage-badge ${b.cls}">${b.icon} ${b.label}</span>`;
}

// ── Minimal markdown renderer ──────────────────────────────────
function renderMarkdown(text) {
  text = text.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
  text = text.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>');
  text = text.replace(/\*(.+?)\*/g, '<em>$1</em>');
  return text.split(/\n+/).map(p => p.trim()).filter(Boolean).map(p => `<p>${p}</p>`).join('');
}

// ── Scroll chat to bottom ──────────────────────────────────────
function scrollToBottom() {
  requestAnimationFrame(() => { chatMessages.scrollTop = chatMessages.scrollHeight; });
}

// ── Loading state ──────────────────────────────────────────────
function setLoading(on) {
  isLoading = on;
  sendBtn.disabled = on;
  chatInput.disabled = on;
  setStatus(on ? 'loading' : 'ready', on ? 'Processing…' : 'Ready');
}

function setStatus(type, label) {
  statusDot.className = `status-dot${type !== 'ready' ? ' ' + type : ''}`;
  statusText.textContent = label;
}

// ── Stage Progress Bar ─────────────────────────────────────────
function updateStageProgress(stage) {
  if (!stage) return;
  currentStage = stage;

  steps.forEach((step, i) => {
    const stageNum = i + 1;
    step.classList.remove('active', 'done');
    if (stageNum < stage)      step.classList.add('done');
    else if (stageNum === stage) step.classList.add('active');
  });

  connectors.forEach((conn, i) => {
    conn.classList.toggle('done', i + 1 < stage);
  });
}

// ── Project Panel ──────────────────────────────────────────────
function updateProjectPanel(data) {
  const hasTemplate = Boolean(data.template);
  projectEmpty.style.display = hasTemplate ? 'none' : 'flex';
  if (!hasTemplate) return;

  // ── Template card ──────────────────────────────────────────
  templateCard.classList.remove('hidden');
  const icon = TEMPLATE_ICONS[data.template.key] || '❄';
  document.getElementById('templateIcon').textContent        = icon;
  document.getElementById('templateTitle').textContent       = data.template.title;
  document.getElementById('templateDescription').textContent = data.template.description;
  document.getElementById('workscopeId').textContent         = JSON.stringify(data.template.workscope_id);
  const check = document.getElementById('templateCheck');
  if (data.stage >= 2) check.classList.remove('hidden');

  // ── Disambiguation card (Stage 2 only) ─────────────────────
  if (data.stage === 2 && data.status === 'resolving') {
    disambigCard.classList.remove('hidden');
    configCard.classList.add('hidden');

    const remaining = data.candidates_remaining || 0;
    document.getElementById('disambigCount').textContent = remaining;

    // Store initial total on first time entering Stage 2
    if (totalCandidates === 0 && remaining > 0) totalCandidates = remaining + 2;

    // Disambiguation progress bar: how many have been eliminated
    const eliminated = Math.max(0, totalCandidates - remaining);
    const pct = totalCandidates > 0 ? Math.min(100, (eliminated / (totalCandidates - 1)) * 100) : 0;
    document.getElementById('disambigFill').style.width = pct + '%';

    // Color the count as it decreases
    const countEl = document.getElementById('disambigCount');
    if (remaining <= 2) countEl.style.color = 'var(--green)';
    else if (remaining <= 4) countEl.style.color = 'var(--blue)';
    else countEl.style.color = 'var(--purple)';
  } else {
    disambigCard.classList.add('hidden');
  }

  // ── Resolved config card (Stage 3+) ────────────────────────
  if (data.resolved_config) {
    configCard.classList.remove('hidden');
    document.getElementById('configDescription').textContent = data.resolved_config.description;
    document.getElementById('configSearchEngine').textContent = data.resolved_config.search_engine;

    const compWrap = document.getElementById('configComponentsWrap');
    const compEl   = document.getElementById('configComponents');
    const comps    = data.resolved_config.component_types || [];
    if (comps.length > 0) {
      compWrap.classList.remove('hidden');
      compEl.innerHTML = comps.map(c => `<span class="config-tag">${escHtml(c)}</span>`).join('');
    } else {
      compWrap.classList.add('hidden');
    }
  } else if (data.stage < 3) {
    configCard.classList.add('hidden');
  }

  // ── Progress card (Stage 3+) ───────────────────────────────
  if (data.stage >= 3) {
    progressCard.classList.remove('hidden');
    const pct = data.progress ?? 0;
    document.getElementById('progressPct').textContent  = `${pct}%`;
    document.getElementById('progressFill').style.width = `${pct}%`;

    const rem = (data.missing_required ?? []).length;
    const meta = data.status === 'complete'
      ? '✅ All required information collected!'
      : rem === 1 ? '1 required field remaining' : `${rem} required fields remaining`;
    document.getElementById('progressMeta').textContent = meta;
  } else {
    progressCard.classList.add('hidden');
  }

  // ── Collected data card ─────────────────────────────────────
  const fields = data.collected_fields ?? [];
  if (fields.length > 0 && data.stage >= 3) {
    dataCard.classList.remove('hidden');
    document.getElementById('dataBadge').textContent =
      `${fields.length} field${fields.length !== 1 ? 's' : ''}`;

    const container = document.getElementById('dataFields');
    // Track existing keys to detect updates (corrections)
    const existingKeys = new Set(
      [...container.querySelectorAll('.data-field')].map(el => el.dataset.key)
    );

    container.innerHTML = '';
    fields.forEach((f) => {
      const row  = document.createElement('div');
      const isOptional = f.optional === true;
      row.className  = `data-field${isOptional ? ' optional' : ''}`;
      row.dataset.key = f.key;
      // Animate as "updated" if key already existed (correction)
      if (existingKeys.has(f.key)) row.classList.add('updated');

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

  // ── Missing fields card ─────────────────────────────────────
  const missing = data.missing_required ?? [];
  if (missing.length > 0 && data.stage === 3) {
    missingCard.classList.remove('hidden');
    const container = document.getElementById('missingFields');
    container.innerHTML = '';
    missing.forEach((key, idx) => {
      const isCurrent = idx === 0;
      const row = document.createElement('div');
      row.className = `missing-field${isCurrent ? ' current' : ''}`;
      row.innerHTML = `
        <div class="missing-dot"></div>
        <span>${escHtml(humanizeKey(key))}</span>`;
      container.appendChild(row);
    });
  } else {
    missingCard.classList.add('hidden');
  }

  // ── Complete banner ─────────────────────────────────────────
  if (data.status === 'complete') {
    missingCard.classList.add('hidden');
    renderCompleteBanner();
  }
}

// ── Complete banner ────────────────────────────────────────────
function renderCompleteBanner() {
  if (document.getElementById('completeBanner')) return;
  const banner = document.createElement('div');
  banner.id        = 'completeBanner';
  banner.className = 'complete-banner';
  banner.innerHTML = `
    <div class="complete-icon">🎉</div>
    <div class="complete-title">Project Complete!</div>
    <div class="complete-sub">All required information has been collected successfully.</div>
    <button class="new-project-btn" id="newProjectBtn">＋ &nbsp;Start New Project</button>`;
  document.getElementById('projectPanel').appendChild(banner);
  document.getElementById('newProjectBtn').addEventListener('click', resetConversation);
}

// ── Reset ──────────────────────────────────────────────────────
function resetConversation() {
  sessionId       = null;
  currentStage    = 0;
  totalCandidates = 0;

  chatMessages.innerHTML = `
    <div class="message assistant" id="welcomeMsg">
      <div class="message-avatar">AI</div>
      <div class="message-body">
        <div class="message-bubble">
          <p>Hello! I'm your <strong>CoolCalc AI</strong> intake specialist. I'll guide you through selecting the right HVAC configuration and gathering all the project details.</p>
          <p>Start by describing what you need, for example:</p>
          <ul class="examples">
            <li><em>"I need to install a mini-split for two bedrooms"</em></li>
            <li><em>"My central AC is 15 years old and needs replacing"</em></li>
            <li><em>"I want to install a new gas furnace"</em></li>
            <li><em>"I want to improve indoor air quality"</em></li>
          </ul>
        </div>
        <div class="message-time">Just now</div>
      </div>
    </div>`;
  attachExampleListeners();

  projectEmpty.style.display = 'flex';
  [templateCard, disambigCard, configCard, progressCard, dataCard, missingCard].forEach(c => c.classList.add('hidden'));
  const banner = document.getElementById('completeBanner');
  if (banner) banner.remove();

  steps.forEach(s => s.classList.remove('active', 'done'));
  connectors.forEach(c => c.classList.remove('done'));

  setStatus('ready', 'Ready');
  chatInput.focus();
}

// ── Helpers ────────────────────────────────────────────────────
function formatFieldValue(val) {
  if (val === null || val === undefined) return '–';
  if (typeof val === 'number') return Number.isInteger(val) ? val.toLocaleString() : val.toFixed(1);
  if (typeof val === 'string') return val.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase());
  return String(val);
}

function humanizeKey(key) {
  return key.replace(/_/g, ' ').replace(/\b\w/g, c => c.toUpperCase());
}

function escHtml(str) {
  return String(str)
    .replace(/&/g,'&amp;').replace(/</g,'&lt;')
    .replace(/>/g,'&gt;').replace(/"/g,'&quot;');
}

// ── Init ───────────────────────────────────────────────────────
window.addEventListener('load', () => { chatInput.focus(); });