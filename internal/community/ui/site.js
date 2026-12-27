'use strict';
const el=id=>document.getElementById(id);
async function api(url,method='GET'){
 const response=await fetch(url,{method});
 if(!response.ok) throw Error('Request unavailable');
 return response.status===204?null:response.json();
}
api('/api/v1/status').then(s=>el('health').textContent='Website online · v'+s.version).catch(()=>el('health').textContent='Unable to check website status.');
function node(tag,text,cls){
 const n=document.createElement(tag);n.textContent=text||'';if(cls)n.className=cls;return n;
}
function copyButton(value){
 const b=node('button',value), label=node('span','Copy');
 b.setAttribute('aria-label','Copy '+value);
 b.append(label);
 b.onclick=async()=>{
  try{await navigator.clipboard.writeText(value);label.textContent='Copied';}
  catch{label.textContent='Select text to copy';}
  setTimeout(()=>label.textContent='Copy',2000);
 };
 return b;
}
async function directory(){
 const commands=await api('/api/v1/commands');
 const query=el('query'), category=el('category');
 el('total').textContent=commands.length;
 for(const c of [...new Set(commands.map(x=>x.category))].sort())category.add(new Option(c,c));
 let page=0;
 function render(){
 const q=query.value.trim().toLowerCase().replace(/^~/,'');
 const rows=commands.filter(c=>(!category.value||c.category===category.value)&&[c.command,...(c.aliases||[]),c.purpose,c.category].join(' ').toLowerCase().includes(q));
 const start=page*9;
 el('found').textContent=rows.length?'Showing '+(start+1)+'–'+Math.min(rows.length,start+9)+' of '+rows.length:'No matches. Try another term or category.';
 el('results').replaceChildren();
 for(const c of rows.slice(start,start+9)){
 const card=node('article'), key=node('div','','key');
 key.append(node('h3','~'+c.command),node('span',c.category));
 card.append(key,node('p',c.purpose));
 if(c.aliases?.length)card.append(node('small',c.aliases.map(a=>'~'+a).join(' · ')));
 card.append(node('small',c.mode+' · '+c.access),copyButton(c.example));el('results').append(card);
 }
 el('page').textContent=rows.length?(page+1)+' / '+Math.ceil(rows.length/9):'0 / 0';
 el('prev').disabled=!page;el('next').disabled=start+9>=rows.length;
 }
 query.oninput=category.onchange=()=>{page=0;render()};
 for(const [key,offset] of [['prev',-1],['next',1]])el(key).onclick=()=>{page+=offset;render();query.focus()};
 render();
}
directory().catch(()=>el('found').textContent='Directory unavailable. Reload to retry.');
