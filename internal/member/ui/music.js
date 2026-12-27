export function mount({section,send,text,button}) {
  section.innerHTML = '<h2>Artist matches</h2><p>Enter up to eight artists, separated by commas. Saving changes turns matching off. When enabled, other participants can see your Twitch name and shared picks if you match.</p><form><label>Artists<input required maxlength="334" autocomplete="off" placeholder="Artist one, Artist two"></label><button>Save picks</button></form>'
  const form = section.querySelector('form')
  const field = form.querySelector('input')
  const picks = text('p','')
  const actions = document.createElement('div')
  actions.className = 'row'
  const matches = document.createElement('ul')
  section.append(picks, actions, matches)
  form.onsubmit = async e => {
    e.preventDefault()
    if (await send('music.set',field.value)) form.reset()
  }
  return ({Artists,Shared,Matches}) => {
    picks.textContent = Artists?.length ? Artists.join(' · ') : 'No picks saved.'
    actions.replaceChildren()
    if (Artists?.length) {
      actions.append(button(Shared ? 'Stop matching' : 'Enable matching', () => send(Shared ? 'music.hide' : 'music.share')),
        button('Clear picks', () => send('music.clear')))
    }
    matches.replaceChildren(...(Matches || []).map(({Login,Common}) => text('li','@' + Login + ' • ' + Common.join(', '))))
    if (Shared && !Matches?.length) matches.append(text('li','No shared picks yet.'))
  }
}
