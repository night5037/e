const get = id => document.getElementById(id)
const text = (tag, value) => {
  const node = document.createElement(tag)
  node.textContent = value
  return node
}
const button = (label, act) => {
  const b = text('button', label)
  b.type = 'button'
  b.onclick = act
  return b
}
let state, busy = false
const modules = new Map()
async function send(Action, Value = '', Number = 0) {
  if (busy) return false
  busy = true
  try {
    const response = await fetch('/member/data', Action ? {
      method: 'POST',
      headers: {'Content-Type': 'application/json', 'X-Member': state.login},
      body: JSON.stringify({Action, Value, Number})
    } : {})
    if ([401,403].includes(response.status)) {
      location.replace('/')
      return false
    }
    if (!response.ok) throw new Error(response.status === 503 ? 'Space is full. Try later.' : 'Check your entry and try again.')
    if (Action === 'erase') { location.replace('/'); return true }
    state = await response.json()
    get('login').textContent = '@' + state.login
    get('share').textContent = state.listed ? 'Leave leaderboard' : 'Join leaderboard'
    if (!get('topic').length) state.keys.forEach(key => get('topic').add(new Option(key, key)))
    get('saved').replaceChildren(...Object.keys(state.saved).map(key => {
      const li = text('li', key)
      li.append(button('Remove ' + key, () => send('remove', key)))
      return li
    }))
    get('board').replaceChildren(...state.board.map(({Login,Count},i) => {
      const li = text('li', (i+1) + '. @' + Login)
      li.append(text('strong', Count))
      return li
    }))
    if (!state.board.length) get('board').append(text('li','No collectors have joined yet.'))
    for (const name of ['stats','notes','music']) {
      if (!(name in state)) continue
      if (!modules.has(name)) {
        const feature = await import('./' + name + '.js')
        const section = document.createElement('section')
        get('grid').append(section)
        modules.set(name, feature.mount({section, send, text, button, get}))
      }
      modules.get(name)(state[name], state.now)
    }
    get('content').hidden = false
    get('status').textContent = Action ? 'Changes saved for this preview.' : ''
    return true
  } catch (e) {
    get('status').textContent = e.message
    return false
  } finally { busy = false }
}
get('bookmarks').onsubmit = e => { e.preventDefault(); send('save', get('topic').value) }
get('share').onclick = () => send(state.listed ? 'hide' : 'list')
get('erase').onclick = () => { if (confirm('Erase all your entries and leave the leaderboard?')) send('erase') }
window.addEventListener('pageshow', e => { if (e.persisted) location.reload() })
send()
