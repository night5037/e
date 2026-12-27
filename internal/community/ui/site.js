'use strict';
const el=id=>document.getElementById(id);
async function api(url,method='GET'){
 const response=await fetch(url,{method});
 if(!response.ok) throw Error('Request unavailable');
 return response.status===204?null:response.json();
}
api('/api/v1/status').then(s=>el('health').textContent='Website online · v'+s.version).catch(()=>el('health').textContent='Unable to check website status.');
