'use strict';
const title=document.querySelector('h1'), board=document.querySelector('#board'), statusLine=document.querySelector('#state');
function cell(text,style){
 const part=document.createElement('span');
 part.className=style;
 part.textContent=text;
 board.append(part);
}
function render(){
 board.replaceChildren();
 board.className='';
 const state=location.hash.slice(1);
 if(/^c[0XO]{42}$/.test(state)){
  title.textContent='Connect four';
  board.className='grid';
  for(const num of '1234567')cell(num,'');
  for(const token of state.slice(1))cell(token==='0'?'':token,'disc '+token);
  statusLine.textContent='P1 plays X. P2 plays O. Type ?drop and the column number in chat.';
  return;
 }
 const puzzle=/^h([0-6])([a-z]{0,26})-([a-z_]{5})$/.exec(state);
 if(puzzle){
  title.textContent='Letter puzzle';
  board.className='letters';
  const lives=Number(puzzle[1]);
  for(const letter of puzzle[3])cell(letter,letter==='_'?'tile':'tile found');
  cell('♥'.repeat(lives)+'♡'.repeat(6-lives),'heart');
  statusLine.textContent=lives+' misses left. Letters tried • '+(puzzle[2].toUpperCase().split('').join(' ')||'None yet');
  return;
 }
 title.textContent='Board unavailable';
 statusLine.textContent='Open the full link from chat.';
}
window.addEventListener('hashchange',render);
render();
