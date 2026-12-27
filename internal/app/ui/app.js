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
  message('RageGPT','Try ?afk dinner, switch to @guest and type @you. Use ?help remind for timer syntax.','bot');
}
let showAll = false;
function unavailable(entry) {
  const mode = current.Studio.Online ? 'Live' : 'Offline';
  return (entry.mode !== 'Both' && entry.mode !== mode) || current.Studio.Disabled?.[mode+'/'+entry.category.toLowerCase()] ||
    (entry.command === 'commands' && !current.Settings.help) || (entry.command === 'ping' && !current.Settings.ping);
}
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
    const name = '?'+entry.command;
    const aliases = entry.aliases.map(alias=>'?'+alias);
    const usage = [name,entry.arguments,aliases.length ? '('+aliases.join(', ')+')' : ''].filter(Boolean).join(' ');
    const description = entry.purpose;
    if (filter && ![name,...aliases].some(token => token.toLowerCase().includes(filter))) continue;
    const key = name === '?commands' ? 'help' : name === '?ping' ? 'ping' : ready ? 'starter' : '';
    if (scope && scope !== (key ? 'ready' : 'planned')) continue;
    const row = document.createElement('div'), body = document.createElement('div');
    const label = document.createElement('b'), note = document.createElement('p'), status = document.createElement('span');
    row.className = 'item';
    label.textContent = usage;
    note.textContent = description;
    status.textContent = !key ? entry.stage : unavailable(entry) ? 'Off' : current.Settings.paused ? 'Paused' : 'Enabled';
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
  const redraw = !current || JSON.stringify(current.Studio)!==JSON.stringify(state.Studio) || current.Version !== state.Version ||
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
  localize();
  assistantHealth();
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
  el('enabled').textContent = state.catalog.filter(c=>c.stage==='Preview'&&!unavailable(c)).length+' / '+state.Commands.length;
  if (redraw) renderOperator();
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
    const r = await fetch(path,{method:'POST',signal:AbortSignal.timeout(10000),redirect:'error',headers:{'X-RageGPT':'preview','X-RageGPT-User':user,'X-RageGPT-Zone':path==='/try' && /^\?(?:awayuntil|remindat|repeatreminder)\s/i.test(body) ? Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC' : ''},body});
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
      if (/^\?(?:optout|optin|clearbio|bio|profilecolor|titlebadge)(?:\s|$)/i.test(body)) resetCommunity();
      const diagnostic = r.headers.get('X-RageGPT-Preview')?.trim();
      message('@'+user,body);
      if (answer) message('RageGPT',answer,'bot');
      if (diagnostic) message('Preview',diagnostic,'note');
      else if (!answer && !r.headers.has('X-RageGPT-Silent') && body.startsWith('?')) message('Preview','No reply. Check the command name, arguments and enabled switches.','note');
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

function localize() {
  const es=current?.Languages?.[el('actor').value]==='es';
  el('testTitle').textContent=es?'Canal de prueba':'Test channel';
  el('send').firstChild.textContent=es?'Enviar ':'Run ';
  el('clear').textContent=es?'Borrar':'Clear';
  el('line').placeholder=es?'Escribe un comando o mensaje…':'Type a command or chat message…';
  el('filter').placeholder=es?'Comando o alias':'Command or alias';
}
el('actor').addEventListener('change',localize);
function groupStatus() {
  const mode = current.Studio.Online ? 'Live' : 'Offline';
  const off = current.Studio.Disabled?.[mode+'/'+el('group').value.toLowerCase()];
  el('groupSwitch').textContent = off ? 'Enable group' : 'Disable group';
  return off;
}
function renderOperator() {
  el('operator').hidden = !current.LocalControls;
  if (!current.LocalControls) return;
  el('simulation').textContent = current.Studio.Online ? 'Simulating live' : 'Simulating offline';
  el('mode').value = current.Studio.Online ? 'Live' : 'Offline';
  if (!el('group').options.length) {
    const categories = [...new Set(current.catalog.filter(c=>c.stage==='Preview'&&!['Privacy','Preferences'].includes(c.category)).map(c=>c.category))].sort();
    el('group').replaceChildren(...categories.map(c=>new Option(c,c)));
  }
  groupStatus();
  el('dataWho').textContent = 'Selected profile · @'+el('actor').value;
  el('customList').replaceChildren();
  for (const [key,item] of Object.entries(current.Studio.Custom||{})) {
    const row=document.createElement('div'), edit=document.createElement('button'), remove=document.createElement('button');
    edit.textContent='?'+key+' · '+item.Mode;
    edit.onclick=()=>{el('customName').value=key;el('customText').value=item.Text;el('customMode').value=item.Mode;};
    remove.textContent='Remove';
    remove.onclick=()=>operator('configure',{Action:'remove',Key:key});
    row.append(edit,remove);el('customList').append(row);
  }
}
async function operator(action,params) {
  if (!current?.LocalControls || busy || ended || stopping) return;
  busy=true;lock();
  const result=el('operatorResult');
  try {
    const response=await fetch('/operator/'+action,{method:'POST',headers:{'X-RageGPT':'preview'},body:JSON.stringify(params),signal:AbortSignal.timeout(8000),redirect:'error'});
    if (!response.ok) {renderOperator();result.textContent='Change rejected. Check the name, template, confirmation and file permissions.';return;}
    if (action==='export') {
      const a=document.createElement('a');
      a.href=URL.createObjectURL(await response.blob());a.download='RageGPT-'+params.User+'.json';a.click();
      setTimeout(()=>URL.revokeObjectURL(a.href),5000);
      result.textContent='Exported @'+params.User;
    } else {
      if (action==='forget') {
        reset();receipts.delete(params.User);
        try {localStorage.removeItem('ragegpt.receipt.'+params.User);} catch {}
      }
      if (params.Action==='save') el('customForm').reset();
      if(action==="forget")resetCommunity();
      result.textContent=action==='forget'?'Cleared @'+params.User:'Simulator updated.';
      await refresh();
    }
  } catch {result.textContent='Could not confirm the request. Check the dashboard before retrying.';}
  finally {busy=false;lock();scheduleRefresh();}
}
el('actor').addEventListener('change',()=>{el('dataWho').textContent='Selected profile · @'+el('actor').value;});
el('exportProfile').onclick=()=>operator('export',{User:el('actor').value});
el('eraseProfile').onclick=()=>{
  const User=el('actor').value;
  const Confirmation=prompt('To erase this simulated profile, type DELETE '+User);
  if (Confirmation==='DELETE '+User) operator('forget',{User,Confirmation});
};
el('group').onchange=groupStatus;
el('mode').onchange=()=>operator('configure',{Action:'mode',Mode:el('mode').value});
el('groupSwitch').onclick=()=>operator('configure',{Action:groupStatus()?'enable':'disable',Key:el('group').value,Mode:el('mode').value});
el('customForm').onsubmit=e=>{
  e.preventDefault();
  operator('configure',{Action:'save',Key:el('customName').value,Value:el('customText').value,Mode:el('customMode').value});
};
let loadingStats=false;
el('loadStats').onclick=async()=>{
  if (loadingStats || !current || ended || stopping) return;
  loadingStats=true;
  const period=el('window').value, result=el('analyticsResult');
  result.textContent='Checking public channel totals…';
  try {
    const r=await fetch('/analytics/'+period,{method:'POST',headers:{'X-RageGPT':'preview'},redirect:'error',signal:AbortSignal.timeout(5000)});
    result.textContent=await r.text();
  } catch {result.textContent='No response received. Refresh again later.';}
  finally {loadingStats=false;}
};
for(const form of document.querySelectorAll('.sourceForm')) {
  const status=form.querySelector('p'), hint=status.textContent;
  let pending=false;
  form.onsubmit=async event=>{
    event.preventDefault();
    if(pending||ended||stopping||!current) return;
    pending=true;
    status.textContent='Checking source…';
    try{
      const response=await fetch('/sources/'+form.dataset.provider,{
        method:'POST',headers:{'X-RageGPT':'preview'},body:form.elements.key.value.trim(),
        redirect:'error',signal:AbortSignal.timeout(5500)
      });
      status.textContent=(await response.text()).trim()+' '+hint;
    }catch{status.textContent='Refresh failed. '+hint;}
    finally{pending=false;}
  };
}
el('historyView').onsubmit=async event=>{
  event.preventDefault();
  const result=el('historyResult'),view=el('historyKind').value;
  const period=el(view==='calendar'?'historyMonth':'historyPeriod').value;
  const body=new URLSearchParams({view,period,channel:el('historyChannel').value.trim(),user:el('actor').value,zone:Intl.DateTimeFormat().resolvedOptions().timeZone||'UTC'});
  try{
    const r=await fetch('/history',{method:'POST',headers:{'X-RageGPT':'preview'},body,redirect:'error',signal:AbortSignal.timeout(5000)});
    result.textContent=await r.text();
  }catch{result.textContent='History unavailable.';}
};
function historyFields(){
  const view=el('historyKind').value;
  el('historyMonth').hidden=view!=='calendar';
  el('historyPeriod').hidden=view!=='comparison' && view!=='records';
}
el('historyKind').onchange=historyFields;
historyFields();
let fmRequest=0;
el('actor').addEventListener('change',()=>{
  fmRequest++;
  el('fmLink').removeAttribute('href');
  el('fmLink').hidden=true;
  el('fmStatus').textContent='';
});
function bindMusic(){
  for(const button of document.querySelectorAll('[data-fm]')) button.onclick=async()=>{
    const request=++fmRequest,user=el('actor').value,action=button.dataset.fm;
    const link=el('fmLink'), status=el('fmStatus');
    link.hidden=true;
    link.removeAttribute('href');
    status.textContent='Checking Last.fm…';
    const value=button.dataset.input?el(button.dataset.input).value:'';
    try{
      const r=await fetch('/music',{method:'POST',body:new URLSearchParams({user,action,value}),headers:{'X-RageGPT':'preview'},redirect:'error',signal:AbortSignal.timeout(10500)});
      const data=await r.json();
      if(request!==fmRequest)return;
      status.textContent=data.status;
      if(data.link.startsWith('https://www.last.fm/api/auth/?')){
        link.href=data.link;
        link.hidden=false;
      }
    }catch{if(request===fmRequest)status.textContent='Check the desktop preview and Music controls.';}
  };
}
bindMusic();

let communitySeq=0;
function resetCommunity(){
  el("ideaReview").hidden=el("actor").value!=="you";
  el("ideaNumber").value="";
  communitySeq++;
  el('communityUser').textContent='@'+el('actor').value;
  el('communityResult').textContent='';
  el('cardEditor').hidden=true;
  for(const id of ['bio','favorite','profileName','profileBadge','profileBio']){
    if(el(id).tagName==='INPUT')el(id).value='';
    else el(id).textContent='';
  }
}
el('actor').addEventListener('change',resetCommunity);
resetCommunity();
function paintCard(){
  el('profileArt').dataset.banner=el('banner').value;
  const ctx=el('stripe').getContext('2d');
  ctx.fillStyle=el('accent').value;
  ctx.fillRect(0,0,450,5);
  el('profileBio').textContent=el('bio').value;
}
for(const id of ['accent','banner','bio'])el(id).oninput=paintCard;
for(const button of document.querySelectorAll('[data-community]'))button.onclick=async()=>{
  const User=el('actor').value,Action=button.dataset.community,seq=++communitySeq;
  const body={User,Action,Value:button.dataset.input?el(button.dataset.input).value:''};
  if(Action==='saveCard')Object.assign(body,{Value:el('bio').value,Mode:el('accent').value,Key:el('banner').value,Emote:el('favorite').value});
  const result=el('communityResult');
  try{
    const response=await fetch('/operator/community',{method:'POST',headers:{'X-RageGPT':'preview'},body:JSON.stringify(body),redirect:'error',signal:AbortSignal.timeout(5000)});
    if(!response.ok)throw Error();
    const {Message,Card}=await response.json();
    if(seq!==communitySeq)return;
    result.textContent=Message;
    if(Action==='card')el('cardEditor').hidden=!Card;
    if(Card){
      el('cardEditor').hidden=false;
      el('bio').value=Card.Bio;
      el('favorite').value=Card.Favorite;
      el('banner').value=Card.Banner||'Crimson';
      el('accent').value=Card.Color||'#ff4759';
      el('profileName').textContent='@'+User+(Card.Shared?' · shared':' · private');
      el('profileBadge').textContent=[Card.Badge,Card.Favorite,'Joined '+Card.Joined].filter(Boolean).join(' · ');
      paintCard();
    }
  }catch{if(seq===communitySeq)result.textContent='Resume the desktop preview and retry.';}
};

function assistantHealth(){
 const user=el('actor').value,ai=current?.Assistant?.[user];
 if(!ai)return;
 el('aiConsent').setAttribute('aria-checked',String(ai.Enabled));
 el('aiHealth').textContent='@'+user+' · '+(ai.Enabled?ai.Remaining+' of 12 requests left this minute':'Off for this session')+(current.Settings.paused?' · Preview paused':'');
}
el('actor').addEventListener('change',assistantHealth);
el('aiConsent').onclick=()=>{
 if(current?.Settings.paused){error('Resume the preview to change assistant settings.');return}
 const ai=current?.Assistant?.[el('actor').value];
 if(ai)post('/try',ai.Enabled?'?optout ai':'?optin ai');
};
