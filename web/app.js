
const $=s=>document.querySelector(s), main=$('main'), user=()=>{if(!$('#accounts').value)throw Error('Выберите аккаунт');return '/users/'+$('#accounts').value}
async function api(url,method='GET',body){let r=await fetch(url,{method,headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});if(!r.ok)throw Error(await r.text());return r.json()}
function el(tag,text,parent=main){let n=document.createElement(tag);n.textContent=text;parent.append(n);return n}
function button(p,t,fn){el('button',t,p).onclick=fn}
window.onunhandledrejection=e=>{$('#msg').textContent=e.reason.message}
async function accounts(){let p=$('#accounts');p.replaceChildren();for(let u of await api('/users'))el('option',u.name,p).value=u.id}
$('#create').onclick=async()=>{let u=await api('/users','POST',{name:$('#username').value});await accounts();$('#accounts').value=u.id;await library()}
async function games(list){main.replaceChildren();for(let item of list){let g=item.game||item,p=el('article','');p.dataset.genre=g.genre||'';el('h3',g.title,p);el('p',[g.genre,g.age,...(g.tags||[])].filter(Boolean).join(' · '),p);if(g.description)el('p',g.description,p);if(g.cover&&/^https?:/.test(g.cover)){let img=el('img','',p);img.src=g.cover;img.width=100}if(item.reasons)el('p',item.reasons.join(', '),p);button(p,'Добавить',async()=>{await api(user()+'/library','POST',{game_id:g.id});await library()});button(p,'Статистика',async()=>{$('#msg').textContent=await summary(g)})}if(!list.length)el('p','Подходящих игр пока нет')}
async function library(){view('Моя библиотека');let path=user()+'/library',list=await api(path);main.replaceChildren();for(let e of list){let g=await api('/games/'+e.game_id),p=el('article','');el('b',g.title,p);let st=el('select','',p);for(let [k,v] of Object.entries({planned:'Запланирована',playing:'Играю',completed:'Пройдена',dropped:'Заброшена'}))el('option',v,st).value=k;st.value=e.Status;let h=el('input','',el('label','Часы',p));h.type='number';h.value=e.Hours;let r=el('input','',el('label','Оценка',p));r.type='number';r.value=e.Rating??'';let f=el('input','',el('label','Избранное',p));f.type='checkbox';f.checked=e.Favorite;button(p,'Сохранить',async()=>{await api(path+'/'+g.id,'PATCH',{Status:st.value,Hours:+h.value,Rating:r.value?+r.value:null,Favorite:f.checked});$('#msg').textContent='Сохранено'});button(p,'Похожие игры',async()=>{const list=await api(user()+'/recommendations?game_id='+g.id);view('Похожие на '+g.title);games(list)});button(p,'Удалить',async()=>{await api(path+'/'+g.id,'DELETE');await library()})}if(!list.length)el('p','Библиотека пуста. Добавьте игру из каталога.')}
$('#gameform').onsubmit=async e=>{e.preventDefault();let data=Object.fromEntries(new FormData(e.target));data.tags=data.tags.split(',').map(t=>t.trim()).filter(Boolean);await api('/games','POST',data);e.target.reset();$('#catalog').click()}

let catalogItems = [];
function view(title) {
  $('#view-title').textContent = title;
  $('#filters').hidden = title !== 'Каталог игр';
  $('#catalog').setAttribute('aria-pressed', title === 'Каталог игр');
  $('#library').setAttribute('aria-pressed', title === 'Моя библиотека');
  $('#msg').textContent = '';
}
async function summary(game) {
  const stats = await api('/games/' + game.id + '/stats');
  return game.title + ' · Прохождений: ' + stats.completed + ' · Средняя оценка: ' + (stats.average_rating ?? 'пока нет');
}
function filterCatalog() {
  const query = $('#search').value.trim().toLocaleLowerCase();
  const genre = $('#genre').value;
  const list = catalogItems.filter(g => g.title.toLocaleLowerCase().includes(query) && (!genre || g.genre === genre));
  $('#count').textContent = list.length + ' из ' + catalogItems.length;
  games(list);
}
async function openCatalog() {
  catalogItems = await api('/games');
  const select = $('#genre'), previous = select.value;
  select.replaceChildren();
  el('option','Все жанры',select).value = '';
  for(const genre of [...new Set(catalogItems.map(g=>g.genre))].sort()) el('option',genre,select).value = genre;
  select.value = previous;
  view('Каталог игр');
  filterCatalog();
}
$('#search').oninput = filterCatalog;
$('#genre').onchange = filterCatalog;
$('#accounts').onchange = library;
$('#library').onclick = library;
$('#catalog').onclick = openCatalog;
accounts().then(openCatalog);
