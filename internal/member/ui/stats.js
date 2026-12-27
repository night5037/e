export function mount({section,text}) {
  const counts = text('p','')
  const period = text('small','')
  section.append(text('h2','Collector activity'), period, counts,
    text('p','Only listed collectors with new bookmarks still saved in this 24-hour window count. A topic saved by two people counts as two bookmarks and one topic. Totals reset on restart.'))
  return ({From,Through,Members,Bookmarks,Topics}) => {
    const date = s => new Date(s).toISOString().slice(0,16).replace('T',' ')
    period.textContent = date(From) + ' – ' + date(Through) + ' UTC'
    counts.textContent = 'Collectors ' + Members + '   /   Bookmarks ' + Bookmarks + '   /   Topics ' + Topics
  }
}
