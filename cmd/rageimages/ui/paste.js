'use strict';
const el = id => document.getElementById(id);
async function change(remove) {
  const token = el('token').value.trim();
  if (!token) {el('status').textContent = 'Enter the session token.'; return;}
  el('create').disabled = el('remove').disabled = true;
  try {
    const response = await fetch(remove ? el('pasteURL').href : '/pastes', {
      method: remove ? 'DELETE' : 'POST',
      headers: {'Authorization':'Bearer '+token,'X-Expiry':el('expiry').value},
      body: remove ? undefined : el('body').value, redirect:'error'
    });
    if (!response.ok && !(remove && response.status === 404)) {
      el('status').textContent = await response.text();
      return;
    }
    if (remove) {
      el('status').textContent = 'Paste removed or expired.';
      el('pasteURL').removeAttribute('href');
    } else {
      const data = await response.json();
      const link = new URL(data.url);
      if (link.origin !== location.origin || !/^\/p\/[0-9a-f]{32}$/.test(link.pathname)) throw Error();
      el('pasteURL').href = el('pasteURL').textContent = link.href;
      el('status').textContent = 'Expires '+new Date(data.expires).toLocaleString();
      el('body').value = '';
    }
    el('token').value = '';
    el('saved').hidden = remove;
  } catch {el('status').textContent = 'Could not confirm the change.';}
  finally {el('create').disabled = el('remove').disabled = false;}
}
el('create').onclick = () => change(false);
el('remove').onclick = () => change(true);
