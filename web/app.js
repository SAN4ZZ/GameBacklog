
const $=s=>document.querySelector(s), main=$('main'), user=()=>{if(!$('#accounts').value)throw Error('Выберите аккаунт');return '/users/'+$('#accounts').value}
async function api(url,method='GET',body){let r=await fetch(url,{method,headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});if(!r.ok)throw Error(await r.text());return r.json()}
function el(tag,text,parent=main){let n=document.createElement(tag);n.textContent=text;parent.append(n);return n}
function button(p,t,fn){el('button',t,p).onclick=fn}
const statuses = {planned:'Запланирована',playing:'Играю',completed:'Пройдена',dropped:'Заброшена'};
const editor = $('#editor'), profiles = $('#profiles'), fields = $('#progress').elements;
let editing, revision = 0;
for (const [value,name] of Object.entries(statuses)) el('option',name,fields.status).value = value;
window.onunhandledrejection = event => {
  const target = editor.open ? '#edit-msg' : profiles.open ? '#profile-msg' : '#msg';
  $(target).textContent = event.reason.message;
};
async function accounts(selected = localStorage.getItem('gamebacklog-profile')) {
  const list = await api('/users'), select = $('#accounts');
  select.replaceChildren();
  for (const account of list) el('option',account.name,select).value = account.id;
  if (list.some(account=>String(account.id)===String(selected))) select.value = selected;
  showProfile();
}
function showProfile() {
  const select = $('#accounts'), name = select.selectedOptions[0]?.textContent || 'Профиль';
  $('#profile-name').textContent = name;
  $('#avatar').textContent = name.slice(0,1).toUpperCase();
  $('#avatar-file').disabled = !select.value;
  localStorage.setItem('gamebacklog-profile', select.value);
  if (select.value) {
    const img = new Image();
    img.onload = () => {if(select.value===img.dataset.account) $('#avatar').replaceChildren(img)};
    img.dataset.account = select.value;
    img.src = user()+'/avatar?v='+Date.now();
  }
}
$('#profile').onclick = () => {$('#profile-msg').textContent='';profiles.showModal()};
$('#accounts').onchange = () => {showProfile();profiles.close();library()};
$('#new-profile').onsubmit = async event => {
  event.preventDefault();
  const account = await api('/users','POST',{name:$('#username').value});
  await accounts(account.id); event.target.reset(); profiles.close(); await library();
};
$('#avatar-file').onchange = async event => {
  const file=event.target.files[0], path=user();
  if(!file) return;
  event.target.value='';
  if(file.size>8*1024*1024) throw Error('Выберите изображение до 8 МБ');
  const bitmap=await createImageBitmap(file), canvas=document.createElement('canvas');
  canvas.width=canvas.height=256;
  const side=Math.min(bitmap.width,bitmap.height);
  canvas.getContext('2d').drawImage(bitmap,(bitmap.width-side)/2,(bitmap.height-side)/2,side,side,0,0,256,256);
  bitmap.close();
  const body=await new Promise(resolve=>canvas.toBlob(resolve,'image/jpeg',0.9));
  const result=await fetch(path+'/avatar',{method:'PUT',body});
  if(!result.ok) throw Error(await result.text());
  showProfile(); $('#profile-msg').textContent='Аватар сохранён';
};
function cover(parent,game) {
  if(!game.cover) return;
  const img=el('img','',parent);img.className='cover';img.alt='';img.loading='lazy';img.src=game.cover;
}
function games(list) {
  main.replaceChildren();
  for(const item of list) {
    const game=item.game||item, card=el('article','');
    cover(card,game);el('h3',game.title,card);
    el('small',[game.genre,game.age,...(game.tags||[])].filter(Boolean).join(' · '),card);
    el('p',game.description||'',card);
    if(item.reasons) el('p',item.reasons.join(', '),card);
    button(card,'Добавить',async()=>{if(!$('#accounts').value){profiles.showModal();return}await api(user()+'/library','POST',{game_id:game.id});await library()});
    button(card,'Статистика',async()=>{$('#msg').textContent=await summary(game)});
  }
  if(!list.length) el('p','Подходящих игр пока нет');
}
async function library() {
  view('Моя библиотека'); const version=revision; main.replaceChildren();
  if(!$('#accounts').value){el('p','Создайте профиль, чтобы собрать свою библиотеку.');return}
  const [list,games]=await Promise.all([api(user()+'/library'),api('/games')]);
  if(version!==revision)return;
  const byId=new Map(games.map(game=>[game.id,game]));
  for(const entry of list) {
    const game=byId.get(entry.game_id);if(!game)continue;
    const card=el('button','');card.className='collection-card';
    cover(card,game);el('small',statuses[entry.Status]+(entry.Favorite?' · ★ Избранное':''),card);
    el('strong',game.title,card);
    el('span',entry.Hours+' ч  ·  '+(entry.Rating==null?'Без оценки':entry.Rating+'/10'),card);
    card.onclick=()=>{
      editing={path:user()+'/library/'+game.id,game};
      $('#edit-title').textContent=game.title;$('#edit-msg').textContent='';
      fields.status.value=entry.Status;fields.hours.value=entry.Hours;
      fields.rating.value=entry.Rating??'';fields.favorite.checked=entry.Favorite;
      editor.showModal();
    };
  }
  if(!list.length)el('p','Библиотека пуста. Добавьте игру из каталога.');
}
$('#progress').onsubmit=async event=>{
  event.preventDefault();
  await api(editing.path,'PATCH',{Status:fields.status.value,Hours:+fields.hours.value,Rating:fields.rating.value?+fields.rating.value:null,Favorite:fields.favorite.checked});
  editor.close();await library();
};
$('#similar').onclick=async()=>{
  const game=editing.game,list=await api(user()+'/recommendations?game_id='+game.id);
  editor.close();view('Похожие на '+game.title);games(list);
};
$('#remove').onclick=async()=>{
  if(!confirm('Удалить «'+editing.game.title+'» из библиотеки?'))return;
  await api(editing.path,'DELETE');editor.close();await library();
};
$('#gameform').onsubmit=async e=>{e.preventDefault();let data=Object.fromEntries(new FormData(e.target));data.tags=data.tags.split(',').map(t=>t.trim()).filter(Boolean);await api('/games','POST',data);e.target.reset();$('#catalog').click()}

let catalogItems = [];
function view(title) {
  revision++;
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

$('#library').onclick = library;
$('#catalog').onclick = openCatalog;
accounts().then(openCatalog);
