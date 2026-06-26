// ─────────────────────────────────────────────────────────────────────────────
// CoolCalc AI — Frontend Logic (Simplified)
// ─────────────────────────────────────────────────────────────────────────────

const API_URL = '/api/chat';

let sessionId = null;
let isLoading = false;

// ── DOM References ───────────────────────────────────────────────────────────

const chatForm = document.getElementById('chatForm');
const chatInput = document.getElementById('chatInput');
const chatMessages = document.getElementById('chatMessages');
const sendBtn = document.getElementById('sendBtn');

const systemConfigCard = document.getElementById('systemConfigCard');
const systemConfigItems = document.getElementById('systemConfigItems');
const collectedCard = document.getElementById('collectedCard');
const collectedFields = document.getElementById('collectedFields');
const missingCard = document.getElementById('missingCard');
const missingFields = document.getElementById('missingFields');
const engineCard = document.getElementById('engineCard');
const engineValue = document.getElementById('engineValue');
const componentTypes = document.getElementById('componentTypes');
const completionBanner = document.getElementById('completionBanner');
const ringFill = document.getElementById('ringFill');
const ringText = document.getElementById('ringText');

// ── Chat Form Handler ────────────────────────────────────────────────────────

chatForm.addEventListener('submit', async (e) => {
  e.preventDefault();
  const message = chatInput.value.trim();
  if (!message || isLoading) return;

  addMessage('user', message);
  chatInput.value = '';
  setLoading(true);

  try {
    const response = await fetch(API_URL, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ session_id: sessionId || '', message }),
    });

    const data = await response.json();

    if (data.error) {
      addMessage('assistant', '⚠️ ' + data.error);
      setLoading(false);
      return;
    }

    sessionId = data.session_id;
    addMessage('assistant', data.message);
    updateSidebar(data);
    updateProgress(data.stage);

  } catch (err) {
    addMessage('assistant', '⚠️ Connection error. Is the server running?');
  }

  setLoading(false);
});

// ── Message Rendering ────────────────────────────────────────────────────────

function addMessage(role, content) {
  // Remove any loading indicator.
  const loadingEl = chatMessages.querySelector('.loading-msg');
  if (loadingEl) loadingEl.remove();

  const div = document.createElement('div');
  div.className = `message ${role}`;

  const bubble = document.createElement('div');
  bubble.className = 'message-bubble';
  bubble.innerHTML = formatMarkdown(content);

  div.appendChild(bubble);
  chatMessages.appendChild(div);
  chatMessages.scrollTop = chatMessages.scrollHeight;
}

function formatMarkdown(text) {
  return text
    .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
    .replace(/\*(.+?)\*/g, '<em>$1</em>')
    .replace(/\n/g, '<br>');
}

function setLoading(loading) {
  isLoading = loading;
  sendBtn.disabled = loading;
  chatInput.disabled = loading;

  if (loading) {
    const div = document.createElement('div');
    div.className = 'message assistant loading-msg';
    div.innerHTML = `<div class="message-bubble"><div class="loading-dots"><span></span><span></span><span></span></div></div>`;
    chatMessages.appendChild(div);
    chatMessages.scrollTop = chatMessages.scrollHeight;
  }

  if (!loading) chatInput.focus();
}

// ── Sidebar Updates ──────────────────────────────────────────────────────────

function updateSidebar(data) {
  // System Configuration Card.
  if (data.system_config && Object.keys(data.system_config).length > 0) {
    systemConfigCard.style.display = '';
    systemConfigItems.innerHTML = '';
    for (const [key, value] of Object.entries(data.system_config)) {
      const item = document.createElement('div');
      item.className = 'config-item';
      item.innerHTML = `
        <span class="check">✓</span>
        <span class="config-label">${formatLabel(key)}</span>
        <span class="config-value">${value}</span>
      `;
      systemConfigItems.appendChild(item);
    }
  }

  // Collected Data Card.
  if (data.collected_fields && data.collected_fields.length > 0) {
    collectedCard.style.display = '';
    collectedFields.innerHTML = '';
    for (const field of data.collected_fields) {
      const item = document.createElement('div');
      item.className = 'field-item collected';
      item.innerHTML = `
        <span class="field-label">${field.label}</span>
        <span class="field-value">${field.value}</span>
      `;
      collectedFields.appendChild(item);
    }
  }

  // Update progress ring.
  const progress = data.progress || 0;
  const circumference = 220;
  const offset = circumference - (progress / 100) * circumference;
  ringFill.style.strokeDashoffset = offset;
  ringText.textContent = progress + '%';

  if (progress >= 100) {
    ringFill.classList.add('complete');
    ringText.classList.add('complete');
  }

  // Missing Fields Card.
  if (data.missing_fields && data.missing_fields.length > 0) {
    missingCard.style.display = '';
    missingFields.innerHTML = '';
    for (const label of data.missing_fields) {
      const item = document.createElement('div');
      item.className = 'field-item missing';
      item.textContent = label;
      missingFields.appendChild(item);
    }
  } else {
    missingCard.style.display = 'none';
  }

  // Search Engine Card.
  if (data.search_engine) {
    engineCard.style.display = '';
    engineValue.textContent = data.search_engine;
    componentTypes.innerHTML = '';
    if (data.component_types) {
      for (const ct of data.component_types) {
        const tag = document.createElement('span');
        tag.className = 'component-tag';
        tag.textContent = ct;
        componentTypes.appendChild(tag);
      }
    }
  }

  // Completion Banner.
  if (data.stage === 3) {
    completionBanner.style.display = '';
  }
}

// ── Progress Bar Update ──────────────────────────────────────────────────────

function updateProgress(stage) {
  const steps = document.querySelectorAll('.progress-step');
  const lines = document.querySelectorAll('.progress-line');

  steps.forEach((step, i) => {
    const stepNum = i + 1;
    step.classList.remove('active', 'done');
    if (stepNum < stage) {
      step.classList.add('done');
      step.querySelector('.step-dot').textContent = '✓';
    } else if (stepNum === stage) {
      step.classList.add('active');
    }
  });

  lines.forEach((line, i) => {
    line.classList.toggle('filled', i + 1 < stage);
  });
}

// ── Utilities ────────────────────────────────────────────────────────────────

function formatLabel(key) {
  return key
    .replace(/([A-Z])/g, ' $1')
    .replace(/[_-]/g, ' ')
    .replace(/^\w/, c => c.toUpperCase())
    .trim();
}