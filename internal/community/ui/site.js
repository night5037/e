'use strict';
const el=id=>document.getElementById(id);
async function api(url,method='GET'){
 const response=await fetch(url,{method});
 if(!response.ok) throw Error('Request unavailable');
 return response.status===204?null:response.json();
}
api('/api/v1/status').then(s=>el('health').textContent='Website online · v'+s.version+' · Twitch chat · '+s.twitch).catch(()=>el('health').textContent='Unable to check website status.');
function node(tag,text,cls){
 const n=document.createElement(tag);n.textContent=text||'';if(cls)n.className=cls;return n;
}
function copyButton(value){
 const b=node('button',value), label=node('span','Copy');
 b.setAttribute('aria-label','Copy '+value);
 b.append(label);
 b.onclick=async()=>{
  try{await navigator.clipboard.writeText(value);label.textContent='Copied';el('copyResult').textContent='Copied '+value;}
  catch{label.textContent='Select text to copy';el('copyResult').textContent='Copy failed. Select the text manually.';}
  setTimeout(()=>label.textContent='Copy',2000);
 };
 return b;
}
async function directory(){
 const commands=await api('/api/v1/commands');
 const query=el('query'), category=el('category');
 const scope=el('scope');
 el('availability').textContent=commands.filter(c=>c.live).length+' Twitch · '+commands.length+' desktop';
 for(const c of [...new Set(commands.map(x=>x.category))].sort())category.add(new Option(c,c));
 const full=new URLSearchParams(location.search).get('view')==='all';
 const size=full?Math.max(1,commands.length):9;
 if(full){
  scope.value='all';
  el('prev').parentElement.style.display='none';
 }
 let page=0;
 function render(){
 const q=query.value.trim().toLowerCase().replace(/^\?/,'');
 const available=commands.filter(c=>scope.value==='all'||(scope.value==='live')===c.live);
 el('total').textContent=available.length;
 const rows=available.filter(c=>(!category.value||c.category===category.value)&&[c.command,...(c.aliases||[]),c.purpose,c.category].join(' ').toLowerCase().includes(q));
 const start=page*size;
 el('found').textContent=rows.length?'Showing '+(start+1)+'–'+Math.min(rows.length,start+size)+' of '+rows.length:'No matches. Try another term or category.';
 el('results').replaceChildren();
 for(const c of rows.slice(start,start+size)){
 const card=node('article'), key=node('div','','key');
 key.append(node('h3','?'+(c.command==='quiet'?'mute':c.command)),node('span',c.category));
 card.append(key,node('p',c.purpose));
 if(c.aliases?.length)card.append(node('small',c.aliases.map(a=>'?'+(c.command==='quiet'&&a==='mute'?'quiet':a)).join(' · ')));
 if(c.live&&c.access==='Opt-in'){
 const feature=({AI:'ai',Profiles:'profile',Achievements:'profile',Cookies:'cookies',Stats:'stats',Reminders:'incoming'})[c.category];
 if(feature)card.append(node('small','Enabled by default · ?optout '+c.command));
 }
 card.append(node('small',(c.live?'Twitch + desktop':'Desktop')+' · '+c.mode+' · '+(c.live&&c.access==='Opt-in'?'Enabled by default':c.access)),copyButton(c.example));el('results').append(card);
 }
 el('page').textContent=rows.length?(page+1)+' / '+Math.ceil(rows.length/size):'0 / 0';
 el('prev').disabled=!page;el('next').disabled=start+size>=rows.length;
 }
 query.oninput=category.onchange=scope.onchange=()=>{page=0;render()};
 for(const [key,offset] of [['prev',-1],['next',1]])el(key).onclick=()=>{page+=offset;render();query.focus()};
 render();
}
directory().catch(()=>el('found').textContent='Directory unavailable. Reload to retry.');
async function signin(){
 const session=await api('/auth/session'),account=el('account');
 if(!session.enabled){account.append(node('span','Sign-in offline','pill'));return}
 if(session.login){account.append(node('span',session.login+' · '+session.role));}
 if(session.login){const a=node('a','Pictures');a.href='/pictures/';account.append(a)}
 if(session.login){const a=node('a','My space');a.href='/member/';account.append(a)}
 const button=node('button',session.login?'Sign out':'Sign in with Twitch');
 account.append(button);
 if(location.search.includes('signin='))account.append(node('span','Sign-in incomplete.'));
 button.onclick=async()=>{
  button.disabled=true;
  try{
   if(session.login){await api('/auth/logout','POST');location.replace('/')}
   else{const {url}=await api('/auth/login','POST'); location.assign(url)}
  }catch{button.textContent='Unable to connect · Retry';button.disabled=false}
 }
}
signin().catch(()=>el('account').textContent='Sign-in unavailable');
async function emoteList(attempt=0){
 const data=await api('/api/v1/emotes');
 showSources(data);
 const query=el('emoteFilter'),filter=el('provider');
 let limit=20;
 function draw(){
  const term=query.value.toLowerCase().trim();
  const rows=data.Items.filter(e=>(!filter.value||filter.value===e.Provider)&&e.Name.toLowerCase().includes(term));
  el('matches').textContent=rows.length+' matches · Select a spelling to copy';
  el('names').replaceChildren();
  for(const e of rows.slice(0,limit)){
   const slot=node('div'),source=node('a',e.Provider+' ↗︎');
   if(e.URL.startsWith('https://')){source.href=e.URL;source.rel='noreferrer'}
   slot.append(copyButton(e.Name),source);el('names').append(slot);
  }
  el('more').hidden=rows.length<=limit;
 }
 query.oninput=filter.onchange=()=>{limit=20;draw()};
 el('more').onclick=()=>{limit+=20;draw()};
 draw();
 if(attempt<2&&!Object.keys(data.Sources).length)setTimeout(()=>emoteList(attempt+1).catch(()=>{}),3500);
}
emoteList().catch(()=>{el('providers').textContent='Provider checks unavailable.';el('matches').textContent='Emotes unavailable. Reload to retry.'});
async function archive(){
 const cards=await api('/api/v1/archive');
 const input=el('searchLore'),mode=el('archiveFilter');
 function render(all=false){
  const words=input.value.trim().toLowerCase().split(/\s+/);
  const found=cards.filter(c=>{
   const term=c.Tags.split(' ').includes('term');
   if(mode.value==='term'&&!term||mode.value==='dated'&&(!c.Date||term))return false;
   const text=[c.Key,c.Date,c.Tags,c.Text].join(' ').toLowerCase();
   return words.every(word=>text.includes(word));
  });
  el('lore').replaceChildren();
  el('loreCount').textContent=found.length+' matches';
  for(const c of found.slice(0,all?found.length:3)){
   const card=node('article'),a=node('a','View source ↗︎');
   a.href=c.URL;a.rel='noreferrer';
   card.append(node('h3',c.Key),node('small',c.Date||'Undated'),node('p',c.Text),a,copyButton('?source '+c.Key));
   el('lore').append(card);
  }
  el('loreMore').hidden=all||found.length<=3;
 }
 input.oninput=mode.onchange=()=>render();
 el('loreMore').onclick=()=>render(true);
 render();
}
archive().catch(()=>el('loreCount').textContent='Archive unavailable. Reload to retry.');
function showSources(data){
 const panel=el('providers');
 panel.replaceChildren();
 if(!Object.keys(data.Sources).length){panel.textContent='Checking emote providers…';return}
 for(const [name,status] of Object.entries(data.Sources)){
  const row=node('div');
  row.append(node('strong',name),node('span',status));panel.append(row);
 }
 panel.append(node('small','Snapshot checked '+new Date(data.Checked).toLocaleString()));
}
el('recheck').onclick=async()=>{
 el('recheck').disabled=true;
 try{
  const status=await api('/api/v1/status');
  el('health').textContent='Website online · v'+status.version+' · Twitch chat · '+status.twitch;
  await emoteList();
 }catch{el('health').textContent='Unable to verify service status.'}
 finally{el('recheck').disabled=false}
};
