export function mount({section,send,text,button,get}) {
  section.innerHTML = '<h2>Private notes</h2><p>Up to 16 notes. Only this page shows reminders. Keep it open or return before expiry.</p><form><label>Note<input name="note" required maxlength="180" autocomplete="off"></label><label>Remind me in minutes (optional)<input name="minutes" type="number" min="1" max="1380" placeholder="1–1380"></label><button>Save note</button></form><p role="status"></p><ul></ul>'
  const form = section.querySelector('form')
  const list = section.querySelector('ul')
  const status = section.querySelector('[role=status]')
  let reminders = [], offset = 0
  const clock = () => Math.floor((Date.now() + offset) / 1000)
  form.onsubmit = async e => {
    e.preventDefault()
    const delay = Number(form.elements.minutes.value)
    const due = delay ? clock() + delay * 60 : 0
    if (await send('notes.add', form.elements.note.value, due)) form.reset()
  }
  function tick() {
    let due = 0
    for (const [time,label] of reminders) {
      if (time <= clock()) { label.textContent = 'Due now'; due++ }
    }
    const message = due ? 'Reminders due • ' + due : ''
    if (message !== status.textContent) status.textContent = message
  }
  setInterval(tick, 5000)
  return (notes,now) => {
    reminders = []
    offset = Date.parse(now) - Date.now()
    list.replaceChildren(...notes.map(({ID,Text,Due}) => {
      const li = document.createElement('li')
      li.append(text('span',Text))
      if (Due) {
        const label = text('time',new Date(Due * 1000).toLocaleString())
        reminders.push([Due,label])
        li.append(label)
      }
      const remove = button('Delete', () => send('notes.delete','',ID))
      remove.setAttribute('aria-label','Delete note ' + ID)
      li.append(remove)
      return li
    }))
    tick()
  }
}
