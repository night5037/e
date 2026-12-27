'use strict'
const form = document.querySelector('form')
const pick = document.querySelector('#pick')
const list = document.querySelector('ul')
const statusLine = document.querySelector('[role=status]')
const count = document.querySelector('h2 span')
let rev = 0
let expiry
const localTime = value => new Date(value).toLocaleString()
async function request(path, options) {
  const response = await fetch('/pictures/items' + path, options)
  if (!response.ok) {
    if (response.status === 401) { list.replaceChildren(); count.textContent = '' }
    throw new Error(await response.text())
  }
  return response
}
function render(item) {
  const li = document.createElement('li')
  const link = document.createElement('a')
  link.href = '/pictures/items/' + item.Key
  const img = document.createElement('img')
  img.alt = 'Open picture uploaded ' + localTime(item.Added)
  img.src = link.href
  link.append(img)
  const caption = document.createElement('p')
  caption.textContent = Math.ceil(item.Size / 1024) + ' KiB · Expires ' + localTime(item.Expires)
  const remove = document.createElement('button')
  remove.textContent = 'Delete'
  remove.setAttribute('aria-label', 'Delete picture uploaded ' + localTime(item.Added))
  remove.onclick = async () => {
    if (!confirm('Delete this picture permanently?')) return
    remove.disabled = true
    try {
      await request('/' + item.Key, {method:'DELETE'})
      li.remove()
      document.querySelector('h2').focus()
      await refresh('Picture deleted.')
    } catch (error) { statusLine.textContent = error.message; remove.disabled = false }
  }
  li.append(link, caption, remove)
  return li
}
async function refresh(message = '') {
  const current = ++rev
  try {
    const response = await request('')
    const items = await response.json()
    if (rev !== current) return
    list.replaceChildren(...items.map(render))
    count.textContent = items.length + ' / 8'
    statusLine.textContent = message || (items.length ? '' : 'No pictures yet.')
    clearTimeout(expiry)
    if (items.length) {
      const next = Math.min(...items.map(i => Date.parse(i.Expires)))
      const now = Date.parse(response.headers.get('Date')) || Date.now()
      expiry = setTimeout(() => refresh(), Math.max(2000, next - now + 500))
    }
  } catch (error) { if (rev === current) statusLine.textContent = error.message }
}
form.onsubmit = async event => {
  event.preventDefault()
  const file = pick.files[0]
  if (!file || file.size > 2097152) { statusLine.textContent = 'Choose a file up to 2 MiB.'; return }
  const submit = form.querySelector('button')
  submit.disabled = true
  statusLine.textContent = 'Uploading…'
  try {
    await request('?ttl=' + document.querySelector('#ttl').value, {method:'POST', body:file})
    form.reset()
    await refresh('Picture uploaded.')
  } catch (error) { statusLine.textContent = error.message }
  finally { submit.disabled = false }
}
window.addEventListener('pagehide', () => { ++rev; clearTimeout(expiry); list.replaceChildren(); form.reset() })
window.addEventListener('pageshow', () => refresh())
document.addEventListener('visibilitychange', () => { if (!document.hidden) refresh() })
