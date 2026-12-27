'use strict';
const el=id=>document.getElementById(id);
let active=false, serial=0;
function choose(){
 const channel=el('channel').value;
 el('target').textContent='#'+channel;
 el('verifyLabel').hidden=channel==='ragegpt';
 el('verify').required=channel!=='ragegpt';
 el('verify').value='';el('confirm').checked=false;
}
el('channel').onchange=choose;
choose();
async function request(path,body){
 const id=++serial;
 try{
  const r=await fetch(path,{method:'POST',body,signal:AbortSignal.timeout(4500)});
  if(!r.ok)throw Error(await r.text());
  const s=await r.json();
  if(id!==serial)return;
  active=s.Running;
  el('form').hidden=active;
  el('settings').disabled=active;
  el('stop').hidden=!active;
  el("quit").hidden=active;
  el('state').textContent=(s.Channel?'#'+s.Channel+' · ':'')+s.State;
  el('stats').textContent='Commands seen '+s.Received+' · Sent '+s.Sent+' · Failed '+s.Failed+' · Dropped '+s.Dropped+' · Reconnects '+s.Reconnects;
  if(path!=='/status')el('error').textContent='';
  if(active)el('confirm').checked=false;
 }catch(e){
  if(id!==serial)return;
  el('error').textContent=path==='/status'?'Cannot reach the local helper. Check that it is running.':e.message;
  if(!active)el('settings').disabled=false;
 }
}
el('form').onsubmit=e=>{
 e.preventDefault();
 const data=new URLSearchParams(new FormData(e.target));
 el('settings').disabled=true;
 request('/start',data);
};
el('stop').onclick=()=>request('/stop');
window.addEventListener('pagehide',()=>{if(active)navigator.sendBeacon('/stop','')});
request('/status');
const timer=setInterval(()=>request('/status'),3500);
el('quit').onclick=async()=>{
 try{
  const response=await fetch('/quit',{method:'POST'});
  if(!response.ok)throw Error();
  document.querySelector('main').textContent='Helper closed. You can close this tab.';
  clearInterval(timer);
 }catch{el('error').textContent='Stop chat before quitting.'}
};
