'use strict';
const el = id => document.getElementById(id);
let current, busy = false, ended = false, generation = 0;
function message(who, text, cls = '') {
  const log = el('transcript'), item = document.createElement('div'), tag = document.createElement('strong');
  tag.textContent = who;
  tag.className = cls;
  item.append(tag, document.createTextNode(text));
  log.append(item);
  if (log.children.length > 60) log.firstElementChild.remove();
  log.scrollTop = log.scrollHeight;
}
function reset() {
  el('transcript').replaceChildren();
  message('RageGPT','Try ~afk dinner, switch to @guest and type @you. Use ~help remind for timer syntax.','bot');
}
let showAll = false;
function library() {
  if (!current) return;
  const filter = el('filter').value.trim().toLowerCase(), list = el('catalog');
  const full = current.catalog;
  const category = el('category').value;
  const scope = el('scope').value;
  const toggle = el('toggleDirectory');
  toggle.hidden = ((scope || category) && !filter) || full.length <= current.Commands.length;
  toggle.textContent = filter ? 'Clear search' : showAll ? 'Show implemented' : 'Show all';
  const rows = document.createDocumentFragment();
  for (const entry of full) {
    const ready = entry.stage === 'Preview';
    if (category && category !== entry.category) continue;
    if (!filter && !scope && !category && !showAll && !ready) continue;
    const name = '~'+entry.command;
    const aliases = entry.aliases.map(alias=>'~'+alias);
    const usage = [name,entry.arguments,aliases.length ? '('+aliases.join(', ')+')' : ''].filter(Boolean).join(' ');
    const description = entry.purpose;
    if (filter && ![name,...aliases].some(token => token.toLowerCase().includes(filter))) continue;
    const key = name === '~commands' ? 'help' : name === '~ping' ? 'ping' : ready ? 'starter' : '';
    if (scope && scope !== (key ? 'ready' : 'planned')) continue;
    const row = document.createElement('div'), body = document.createElement('div');
    const label = document.createElement('b'), note = document.createElement('p'), status = document.createElement('span');
    row.className = 'item';
    label.textContent = usage;
    note.textContent = description;
    status.textContent = !key ? entry.stage : key !== 'starter' && !current.Settings[key] ? 'Off' : current.Settings.paused ? 'Paused' : 'Enabled';
    if (status.textContent === 'Enabled') status.className = 'enabled';
    body.append(label,note);
    row.append(body,status);
    rows.append(row);
  }
  list.replaceChildren(rows);
  const count = list.children.length + ' / ' + full.length;
  if (el('count').textContent !== count) el('count').textContent = count;
  if (!list.children.length) list.textContent = 'No matching commands.';
}
function lock() {
  document.querySelectorAll('button:not(.link), #line, #actor').forEach(b => {
    if (b.id === 'emergency') { b.disabled = ended || stopping; return; }
    const test = b.closest('#test');
    b.disabled = ended || busy || (!current && b.id !== 'quit' && !b.closest('dialog')) ||
      Boolean(test && current?.Settings.paused);
  });
}
function clock() {
  if (!current || ended) return;
  const n = Math.max(0,Math.floor(Date.now()/1000)-current.Started);
  el('uptime').textContent = Math.floor(n/3600)+'h '+Math.floor(n%3600/60)+'m '+(n%60)+'s';
}
function error(text) {
  el('error').hidden = !text;
  el('error').textContent = text;
}
let pollTimer;
function scheduleRefresh() {
  clearTimeout(pollTimer);
  if (!busy && !ended && !document.hidden) pollTimer = setTimeout(refresh,5000);
}
async function refresh() {
  if (ended) return;
  clearTimeout(pollTimer);
  const id = ++generation;
  let state, status;
  try {
    const response = await fetch('/state',{signal:AbortSignal.timeout(8000)});
    status = response.status;
    if (!response.ok) throw Error();
    state = await response.json();
    if (current?.Version === state.Version) state.catalog = current.catalog;
    else {
      const catalog = await fetch('/catalog',{signal:AbortSignal.timeout(8000)});
      if (!catalog.ok) throw Error();
      state.catalog = await catalog.json();
    }
  } catch {
    if (id === generation && !ended) {
      disconnected(status);
      scheduleRefresh();
    }
    return;
  }
  if (id !== generation || ended) return;
  const redraw = !current || current.Version !== state.Version ||
    ['ping','help','paused'].some(k => current.Settings[k] !== state.Settings[k]);
  if (!current) error('');
  el('recovery').hidden = !state.Recovery;
  if (!current || current.Recovery !== state.Recovery) {
    el('saved').textContent = state.Recovery ? 'Changes apply only until you quit.' : 'Settings save on this device.';
  }
  if (current?.Version !== state.Version) {
    const categories = [...new Set(state.catalog.map(c=>c.category))].sort();
    el('category').replaceChildren(new Option('All categories',''), ...categories.map(c=>new Option(c,c)));
  }
  el('activeCount').textContent = state.Commands.length;
  current = state;
  const m = state.Monitor, q = m.Queue;
  el('twitch').textContent = m.Twitch;
  el('service').textContent = 'Service · '+m.Service;
  el('service').classList.toggle('warn',m.Service !== 'Ready');
  el('queue').textContent = 'Reminders across both profiles · '+q.Scheduled+' scheduled · '+q.Due+' due · '+q.Unconfirmed+' awaiting confirmation';
  const alerts = [];
  if (q.Overdue) alerts.push(q.Overdue+' overdue (oldest '+Math.floor(q.OldestDueSeconds/60)+' min)');
  if (q.SlowReceipts) alerts.push(q.SlowReceipts+' unconfirmed for at least a minute');
  el('delay').hidden = !alerts.length;
  el('delay').textContent = alerts.join(' · ')+'. '+(m.Paused ? 'Delivery is paused.' : 'Select the waiting profile and keep this tab visible.');
  el('enabled').textContent = (state.Commands.length - [state.Settings.ping,state.Settings.help].filter(v=>!v).length)+' / '+state.Commands.length;
  el('totals').textContent = state.Tests+' / '+state.Replies;
  el('stopInfo').textContent = state.Recovery ? 'Stops immediately. Recovery settings are temporary.' : 'Stops immediately and saves a paused restart.';
  el('version').textContent = 'v'+state.Version;
  el('channel').textContent = state.Channel;
  el('state').textContent = state.Settings.paused ? 'Paused' : 'Running locally';
  el('state').classList.toggle('paused',state.Settings.paused);
  el('pause').textContent = state.Settings.paused ? 'Resume preview' : 'Pause preview';
  for (const k of ['ping','help']) el(k).setAttribute('aria-checked',String(state.Settings[k]));
  clock(); if (redraw) library(); lock();
  if (!state.Settings.paused) checkNotices();
  scheduleRefresh();
}
function disconnected(status) {
  current = null;
  el('state').textContent = 'Disconnected';
  el('service').textContent = 'Service · Unknown';
  el('queue').textContent = 'Reminder status unavailable';
  el('twitch').textContent = '—';
  el('delay').hidden = true;
  el('state').classList.add('paused');
  for (const id of ['uptime','enabled','totals']) el(id).textContent = '—';
  el('catalog').replaceChildren();
  el('toggleDirectory').hidden = true;
  el('count').textContent = '';
  error(status >= 500
    ? 'RageGPT had trouble loading the preview. Retrying automatically.'
    : 'Connection lost. Retrying automatically while this tab is visible.');
  lock();
}
// Keep only opaque receipts in browser storage. Serialize delivery across tabs.
const receipts = new Map();
async function checkNotices() {
  const user = el('actor').value, key = 'ragegpt.receipt.'+user;
  const active = () => current && !current.Settings.paused && !ended && !stopping &&
    !document.hidden && el('actor').value === user;
  async function receive() {
    if (!active()) return;
    let ack = receipts.get(user) || '';
    try { ack = localStorage.getItem(key) || ack; } catch {}
    const res = await fetch('/notices',{method:'POST',signal:AbortSignal.timeout(5000),redirect:'error',
      headers:{'X-RageGPT':'preview','X-RageGPT-User':user,'X-RageGPT-Receipt':ack}});
    if (!res.ok) throw Error();
    el('delivery').hidden = true;
    if (res.status === 204) return;
    const batch = await res.json();
    if (!active() || batch.ID === ack) return;
    for (const text of batch.Messages) message('Reminder for @'+user,text,'bot');
    receipts.set(user,batch.ID);
    try { localStorage.setItem(key,batch.ID); } catch {}
  }
  try {
    if (navigator.locks) await navigator.locks.request(key,receive);
    else await receive();
  } catch {
    if (!active()) return;
    el('delivery').textContent = 'Reminder check failed. Retrying automatically. Check access to channel.local.json if this continues.';
    el('delivery').hidden = false;
  }
}
el('actor').onchange=checkNotices;
let stopping = false;
async function post(path, body = '') {
  const user = el('actor').value;
  const emergency = path === '/emergency';
  if (ended || stopping || (busy && !emergency)) return;
  stopping = emergency;
  clearTimeout(pollTimer);
  busy = true; generation++; lock(); error('');
  try {
    const r = await fetch(path,{method:'POST',signal:AbortSignal.timeout(10000),redirect:'error',headers:{'X-RageGPT':'preview','X-RageGPT-User':user,'X-RageGPT-Zone':path==='/try' && /^~(?:awayuntil|remindat|repeatreminder)\s/i.test(body) ? Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC' : ''},body});
    if (stopping && !emergency) return;
    if (emergency && !r.ok) throw Error();
    if (!r.ok) {
      if (path.startsWith('/settings/') && current?.Recovery) {
        error('Could not apply the temporary setting. Please try again.');
      } else if (path.startsWith('/settings/')) {
        el('saved').textContent = 'Settings were not saved.';
        error('Could not save settings. Check write access to your configuration folder.');
      } else if (r.status >= 500) {
        error(path === '/quit' ? 'RageGPT could not stop. Try quitting again.' : 'The preview could not process this command. Please try again.');
      } else error('Request failed. Please retry.');
      return;
    }
    if (path === '/quit' || emergency) {
      ended = true;
      clearInterval(clockTimer);
      clearTimeout(pollTimer);
      document.querySelector('main').replaceChildren();
      const done = document.createElement('h1');
      done.textContent = 'RageGPT stopped';
      const pause = r.headers.get('X-RageGPT-Pause');
      const detail = pause === 'saved' ? 'The preview will start paused next time.' :
        pause === 'temporary' ? 'Temporary recovery settings were discarded.' :
        emergency ? 'Could not save the pause. Check settings before testing again.' : 'You can close this tab.';
      document.querySelector('main').append(done,detail);
      return;
    }
    if (path === '/try') {
      const answer = await r.text();
      if (stopping) return;
      const diagnostic = r.headers.get('X-RageGPT-Preview')?.trim();
      message('@'+user,body);
      if (answer) message('RageGPT',answer,'bot');
      if (diagnostic) message('Preview',diagnostic,'note');
      else if (!answer && body.startsWith('~')) message('Preview','No reply. Check the command name, arguments and enabled switches.','note');
    } else {
      el('saved').textContent = current?.Recovery ? 'Temporary change applied until you quit.' : 'Changes saved on this device.';
    }
    await refresh();
  } catch {
    if (!ended && (!stopping || emergency)) {
      if (path.startsWith('/settings/')) el('saved').textContent = 'Change unconfirmed. Check the switches after reconnecting.';
      if (path === '/try') message('Preview','No confirmation received. The command will not be resent.','note');
      disconnected();
      if (emergency) error('Stop unconfirmed. Check whether RageGPT is still running before restarting.');
    }
  } finally {
    if (emergency) stopping = false;
    if (!stopping) { busy = false; lock(); scheduleRefresh(); }
  }
}
for (const key of ['ping','help','paused']) {
  el(key === 'paused' ? 'pause' : key).onclick = () => {
    if (current) post('/settings/'+key+'/'+(current.Settings[key]?'off':'on'));
  };
}
el('test').onsubmit = async event => {
  event.preventDefault();
  const value = el('line').value;
  if (!value.trim() || busy) return;
  el('line').value='';
  await post('/try',value);
  if (!ended) el('line').focus();
};
document.querySelectorAll('.chips button').forEach(b=>b.onclick=()=>{
  el('line').value=b.textContent; el('test').requestSubmit();
});
el('scope').onchange=library;
el('category').onchange=library;
el('emergency').onclick=()=>post('/emergency');
el('filter').oninput=library;
el('toggleDirectory').onclick=()=>{
  const search = el('filter');
  if (search.value.trim()) {
    search.value = '';
    search.focus();
  } else showAll = !showAll;
  library();
};
el('clear').onclick=reset;
el('quit').onclick=()=>el('confirm').showModal();
el('cancel').onclick=()=>el('confirm').close();
el('stop').onclick=()=>{el('confirm').close();post('/quit');};
reset();lock();
const clockTimer = setInterval(clock,1000);
function resume() {
  clearTimeout(pollTimer);
  if (!document.hidden && !busy && !ended) refresh();
}
document.addEventListener('visibilitychange',resume);
window.addEventListener('online',resume);
window.addEventListener('pageshow',event=>{if (event.persisted) resume();});
refresh();
