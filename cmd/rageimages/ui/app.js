'use strict';
const el = id => document.getElementById(id);
const token = el('token'), file = el('file'), drop = el('drop'), image = el('image');
let selected, blob, deleteURL, source, busy = false;
const crop = el('crop'), side = el('side'), x = el('left'), y = el('top');
const sizes = document.querySelectorAll('.sizes button');

function paint() {
  if (!source || !crop.checked) return;
  const size = Number(side.value);
  const dx = source.naturalWidth - size, dy = source.naturalHeight - size;
  x.disabled = !dx;
  y.disabled = !dy;
  el('sideValue').textContent = size + ' × ' + size + ' px';
  el('quality').textContent = size < 112 ? 'This crop will be enlarged and may look soft.' : '';
  for (const button of sizes) {
    const canvas = button.querySelector('canvas');
    const ctx = canvas.getContext('2d');
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.imageSmoothingQuality = 'high';
    ctx.drawImage(source, Math.round(dx * x.value / 100), Math.round(dy * y.value / 100),
      size, size, 0, 0, canvas.width, canvas.height);
  }
}
for (const slider of [side, x, y]) slider.oninput = paint;
crop.onchange = () => {
  el('tools').hidden = !crop.checked;
  paint();
  render();
};
function exportPNG(canvas) {
  return new Promise((resolve, reject) => {
    canvas.toBlob(data => {
      if (!data || data.type !== 'image/png' || !data.size || data.size > 5 * 1024 ** 2 ||
          canvas.width !== canvas.height || ![28, 56, 112].includes(canvas.width)) {
        reject(new Error('Invalid export'));
      } else resolve(data);
    }, 'image/png');
  });
}
for (const button of sizes) {
  button.onclick = async () => {
    if (busy || !source || !crop.checked) return;
    try {
      const png = await exportPNG(button.querySelector('canvas'));
      const link = document.createElement('a');
      link.href = URL.createObjectURL(png);
      link.download = 'emote-' + button.dataset.size + '.png';
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href), 10000);
    } catch {
      report('Could not export the crop as PNG.', true);
    }
  };
}

function report(text, error = false) {
  el('status').classList.toggle('error', error);
  el('status').textContent = text;
}
function render() {
  const saved = !!deleteURL;
  el('editor').hidden = el('upload').hidden = saved;
  el('result').hidden = el('copy').hidden = el('remove').hidden = !saved;
  el('preview').hidden = !blob && !saved;
  for (const control of [token, drop, file, el('clear'), el('remove')]) control.disabled = busy;
  el('studio').hidden = !source;
  el('gifHint').hidden = !selected || !!source;
  crop.disabled = el('tools').disabled = busy;
  el('upload').textContent = crop.checked ? 'Upload 112 px PNG' : 'Upload';
  el('upload').disabled = busy || !selected || !token.value.trim();
}
function release() {
  if (blob) URL.revokeObjectURL(blob);
  selected = blob = source = null;
  crop.checked = false;
  el('tools').hidden = true;
  for (const canvas of document.querySelectorAll('.sizes canvas')) {
    canvas.getContext('2d').clearRect(0, 0, canvas.width, canvas.height);
  }
  image.removeAttribute('src');
  file.value = '';
  el('info').textContent = '';
}
function clear() {
  release();
  deleteURL = null;
  token.value = el('link').value = '';
  report('');
  render();
  token.focus();
}
function choose(files) {
  if (busy || deleteURL || !files.length) return;
  const candidate = files[0];
  release();
  render();
  if (files.length !== 1 || !['image/png', 'image/jpeg', 'image/gif'].includes(candidate.type) ||
      !candidate.size || candidate.size > 5 * 1024 ** 2) {
    report('Choose one PNG, JPEG or GIF up to 5 MiB.', true);
    return;
  }
  report('Checking the image…');
  const url = blob = URL.createObjectURL(candidate);
  const probe = new Image();
  probe.onload = async () => {
    if (blob !== url) return;
    let signature;
    try {
      signature = new Uint8Array(await candidate.slice(0, 8).arrayBuffer());
    } catch {
      probe.onerror();
      return;
    }
    if (blob !== url) return;
    if (probe.naturalWidth > 8192 || probe.naturalHeight > 8192 || probe.naturalWidth * probe.naturalHeight > 12000000) {
      release();
      report('Use 12 megapixels or less with at most 8192 pixels per side.', true);
    } else {
      selected = candidate;
      image.src = url;
      // Offer cropping only for actual PNG/JPEG images. Preserve GIF frames.
      const isPNG = [137,80,78,71,13,10,26,10].every((byte,i) => signature[i] === byte);
      const isJPEG = signature[0] === 255 && signature[1] === 216 && signature[2] === 255;
      if ((isPNG || isJPEG) && candidate.type !== 'image/gif') {
        source = probe;
        const max = Math.min(source.naturalWidth, source.naturalHeight);
        side.max = String(max);
        side.value = String(max);
        side.disabled = max === 1;
        x.value = y.value = '50';
      }
      el('info').textContent = candidate.name + ' · ' + probe.naturalWidth + ' × ' + probe.naturalHeight;
      report(token.value.trim() ? 'Ready to upload.' : 'Enter the upload token to continue.');
    }
    render();
  };
  probe.onerror = () => {
    if (blob !== url) return;
    release();
    render();
    report('The selected image could not be read.', true);
  };
  probe.src = url;
}
token.oninput = () => {
  render();
  if (selected) report(token.value.trim() ? 'Ready to upload.' : 'Enter the upload token to continue.');
};
drop.onclick = () => file.click();
file.onchange = () => choose(Array.from(file.files));
document.ondragover = event => {
  event.preventDefault();
  if (!busy && !deleteURL) drop.classList.add('active');
};
document.ondragleave = () => drop.classList.remove('active');
document.ondrop = event => {
  event.preventDefault();
  drop.classList.remove('active');
  choose(event.dataTransfer.files);
};
document.onpaste = event => {
  if (event.clipboardData?.files.length) {
    event.preventDefault();
    choose(event.clipboardData.files);
  }
};

function localURL(raw) {
  const url = new URL(raw);
  if (url.origin !== location.origin || url.protocol !== location.protocol || url.username || url.password) {
    throw new Error('Invalid local link');
  }
  return url.href;
}
el('upload').onclick = async () => {
  if (busy || !selected || !token.value.trim()) return;
  busy = true;
  render();
  report('Uploading…');
  try {
    const body = new FormData();
    const payload = crop.checked ? await exportPNG(el('tools').querySelector('[data-size="112"] canvas')) : selected;
    body.append('file', payload, 'image');
    const response = await fetch('/upload', {
      method: 'POST', body, headers: {Authorization: 'Bearer ' + token.value.trim()},
      credentials: 'omit', redirect: 'error', signal: AbortSignal.timeout(30000)
    });
    if (!response.ok) {
      const messages = {
        401: 'Check your upload token.', 403: 'Check your upload token.',
        413: 'This image exceeds the server limit.', 415: 'Use a PNG, JPEG or GIF up to 12 MP and 8192 pixels per side.',
        429: 'Too many uploads. Wait a moment and retry.'
      };
      report(messages[response.status] || 'Upload rejected. Check the file and server settings.', true);
      return;
    }
    const data = await response.json();
    const viewURL = localURL(data.url);
    deleteURL = localURL(data.delete_url);
    token.value = '';
    release();
    image.src = el('link').value = viewURL;
    report('Saved locally for seven days. Keep this tab open to delete the image.');
    render();
    el('copy').focus();
  } catch {
    report('Upload could not be confirmed. Check the local server.', true);
  } finally {
    busy = false;
    render();
  }
};
el('copy').onclick = async () => {
  const url = el('link').value;
  try {
    await navigator.clipboard.writeText(url);
    if (url === el('link').value) report('Local link copied.');
  } catch {
    el('link').select();
    report('Copy the selected local link manually.');
  }
};
el('clear').onclick = () => {
  if (!deleteURL || confirm('Clear this tab and lose the delete button? The image will stay on disk until expiry.')) clear();
};
el('remove').onclick = async () => {
  if (busy || !deleteURL || !confirm('Delete the saved image from this computer?')) return;
  busy = true;
  render();
  report('Deleting…');
  try {
    const response = await fetch(deleteURL, {
      method: 'DELETE', credentials: 'omit', redirect: 'error', signal: AbortSignal.timeout(10000)
    });
    if (!response.ok) throw new Error();
    clear();
    report('Image deleted.');
  } catch {
    report('Deletion could not be confirmed. Keep this tab open and retry.', true);
  } finally {
    busy = false;
    render();
  }
};
render();
