import {buildLibrary,openLibrary,searchBooks} from './library.mjs';
import {initSearch} from './search.mjs';
const $ = id => document.getElementById(id);
const icons = {
  home:'M3 10 12 3 21 10V21H15V14H9V21H3Z',
  book:'M3 4Q8 3 12 6Q16 3 21 4V20Q16 19 12 21Q8 19 3 20Z M12 6V21',
  library:'M3 4H7V20H3Z M10 4H13V20H10Z M16 5L19 4 23 19 20 20Z',
  calendar:'M3 6Q3 5 4 5H20Q21 5 21 6V20H3Z M3 10H21M7 3V7M17 3V7M7 14H9M13 14H15',
  settings:'M10 2H14L15 5 17 6 20 5 22 9 19.5 11V13L22 15 20 19 17 18 15 19 14 22H10L9 19 7 18 4 19 2 15 4.5 13V11L2 9 4 5 7 6 9 5Z M16 12A4 4 0 1 1 8 12 4 4 0 1 1 16 12',
  left:'M15 5 8 12 15 19',right:'M9 5 16 12 9 19',
  sun:'M17 12A5 5 0 1 1 7 12 5 5 0 1 1 17 12M12 1V4M12 20V23M1 12H4M20 12H23M4 4L6 6M18 18L20 20M4 20L6 18M18 6L20 4',
  refresh:'M20 5V11H14 M20 11A8 8 0 1 0 19 17',
  edit:'M13 4H4V20H20V12M17 3L21 7 12 16 8 16 8 12Z',
  magnifier:'M11 3A8 8 0 1 0 11 19 8 8 0 0 0 11 3M16.5 16.5 21 21'
};
for (const el of document.querySelectorAll('[data-icon]')) {
  const svg = document.createElementNS('http://www.w3.org/2000/svg','svg');
  const path = document.createElementNS(svg.namespaceURI,'path');
  svg.setAttribute('viewBox','0 0 24 24');
  svg.setAttribute('aria-hidden','true');
  path.setAttribute('d',icons[el.dataset.icon]);
  svg.append(path);
  el.prepend(svg);
}

async function api(path, body) {
  const res = await fetch('/api/'+path, {
    headers:{'X-JW-Study':'1'}, method:body===undefined?'GET':'POST',body
  });
  if (!res.ok) throw new Error((await res.text()).trim() || 'Falha na consulta.');
  return res.status===204?null:res.json();
}
const get = key => api('db/get/'+encodeURIComponent(key));
const save = (key,value) => api('db/set/'+encodeURIComponent(key),value);
function parse(raw,fallback) {
  try {return raw ? JSON.parse(raw) : fallback;} catch {return fallback;}
}
const pad = n => String(n).padStart(2,'0');
const iso = d => [d.getFullYear(),pad(d.getMonth()+1),pad(d.getDate())].join('-');
const month = d => iso(d).slice(0,7).replace('-','');
const now = new Date();
let day = new Date(now), generation=0, language='T';
let reader, selected, editing, lastIndex, color='yellow';
const validRoute = /^#read\/[a-zA-Z0-9_-]+(?:\/[a-zA-Z0-9_.-]+(?:\/[a-zA-Z0-9_.:-]+)?)?$/;

function row(parent,title,href,icon) {
  const link=document.createElement('a');
  link.textContent=title;
  link.href=href;
  if (icon) {
    const image=new Image(48,48);
    image.alt='';
    image.src='/static/icons/'+icon+'.svg';
    link.prepend(image);
  }
  parent.append(link);
  return link;
}
function markCurrent(link,current) {
  link.classList.toggle('active',current);
  if(current)link.setAttribute('aria-current','page');
  else link.removeAttribute('aria-current');
}
function toggleComment(open) {
  $('dailyComment').hidden=!open;
  $('more').setAttribute('aria-expanded',String(open));
  $('more').textContent=open?'Ocultar comentário':'Ler comentário';
}
$('more').onclick=()=>toggleComment($('dailyComment').hidden);
async function showDay() {
  const date=iso(day);
  const gen=generation;
  $('today').textContent=day.toLocaleDateString('pt-BR',{
    weekday:'long',day:'numeric',month:'long',
    year:day.getFullYear()===new Date().getFullYear()?undefined:'numeric'
  });
  toggleComment(false);
  $('dailyComment').textContent='';
  $('more').hidden=true;
  $('dailyBook').hidden=true;
  $('dailyBook').href='#read/es'+date.slice(2,4);
  $('verse').textContent='Carregando o texto diário…';
  try {
    const daily=await api('daily/'+date);
    if (iso(day)!==date || gen!==generation) return;
    $('verse').textContent=daily.text;
    $('dailyComment').textContent=daily.comment||'';
    $('more').hidden=!daily.comment;
    $('dailyBook').hidden=Boolean(daily.comment);
  } catch (err) {
    if (iso(day)!==date || gen!==generation) return;
    $('verse').textContent=err.message;
    $('dailyBook').hidden=false;
  }
}
$('yesterday').onclick=()=>{day.setDate(day.getDate()-1);showDay();};
$('tomorrow').onclick=()=>{day.setDate(day.getDate()+1);showDay();};
$('today').onclick=()=>{day=new Date();showDay();};
$('magazine').href='#read/w_'+month(now);
$('month').textContent=now.toLocaleDateString('pt-BR',{month:'long',year:'numeric'});
$('meetingMonth').value=iso(now).slice(0,7);

function agenda() {
  const date=new Date(($('meetingMonth').value || iso(now).slice(0,7))+'-01T12:00:00');
  const list=$('agenda');
  list.replaceChildren();
  const pair=new Date(date.getFullYear(),date.getMonth()-date.getMonth()%2,1);
  const study=new Date(date.getFullYear(),date.getMonth()-2,1);
  const view=language==='T'?'/estudo':'';
  row(list,'Nossa Vida e Ministério Cristão — Apostila','#read/mwb_'+month(pair)+view,'workbook');
  row(list,'A Sentinela — edição de estudo','#read/w_'+month(study)+view,'watchtower');
}
$('meetingMonth').onchange=agenda;

let catalog,section,filtered=[],limit=0;
const results=$('results');

function moreResults(){
  for(const book of filtered.slice(limit,limit+70)){
    const reference=language==='T'&&{it:'estudo-perspicaz',nwtstg:'glossario'}[book.code];
    const href=reference?'#library/'+reference:'#read/'+book.code+(book.file?'/'+book.file:'');
    const title=book.file||$('search').value.trim()?book.title:book.shortTitle||book.title;
    const link=row(results,title,href);
    if(!book.file){
      const detail=document.createElement('span');
      detail.className='book-detail';
      detail.textContent=book.code+(book.year&&!book.code.includes('_')?' · '+book.year:'');
      link.append(detail);
      link.title=book.title;
    }
  }
  limit+=70;
  $('nextResults').hidden=limit>=filtered.length;
}

function filterBooks(){
  if(!section)return;
  const q=$('search').value.trim();
  results.replaceChildren();
  results.classList.toggle('directory',!q&&section.children.size>0);
  results.classList.toggle('letters',!q&&Boolean(section.reference));
  if(!q){
    for(const child of section.children.values()){
      row(results,child.title,child.href,section.reference?null:child.icon);
    }
  }
  filtered=q?searchBooks(section,q):section.books;
  $('status').textContent=q?(filtered.length===1?'1 resultado':filtered.length+' resultados'):
    !results.childElementCount&&!filtered.length?'Nenhuma publicação disponível neste idioma.':'';
  limit=0;
  moreResults();
}

$('search').oninput=()=>{
  const query=$('search').value;
  history.replaceState(null,'',section.href+(query?'?q='+encodeURIComponent(query):''));
  filterBooks();
};
$('nextResults').onclick=moreResults;
results.addEventListener('click',event=>{
  const link=event.target.closest('a');
  if(link?.hash.startsWith('#read/')){
    $('readerBack').href=location.hash;
    $('readerBack').textContent='← '+section.title;
  }
});

async function library(refresh=false){
  const gen=generation;
  const [hash,query]=location.hash.split('?');
  const path=hash.split('/').slice(1);
  const crumbs=$('libraryPath');
  crumbs.hidden=true;
  results.replaceChildren();
  $('nextResults').hidden=true;
  $('search').disabled=$('refresh').disabled=true;
  $('search').value=new URLSearchParams(query).get('q')||'';
  $('status').textContent=!catalog||refresh?'Consultando o catálogo… O primeiro download pode levar alguns instantes.':'Carregando…';
  try{
    if(refresh)await api('updateCatalog','');
    if(!catalog||refresh){
      const books=await api('publicationList');
      if(gen!==generation)return;
      catalog=buildLibrary(books,language);
    }
    const trail=await openLibrary(catalog,path,api);
    if(gen!==generation)return;
    section=trail.at(-1);
    crumbs.replaceChildren();
    for(const part of trail){
      const el=document.createElement(part===section?'span':'a');
      if(part!==section)el.href=part.href;
      else el.setAttribute('aria-current','page');
      el.textContent=part.title;
      crumbs.append(el);
    }
    crumbs.hidden=section===catalog;
    document.title='JW Study · '+section.title;
    $('search').disabled=Boolean(section.reference);
    $('search').hidden=Boolean(section.reference);
    $('search').placeholder=section===catalog?'Pesquisar por título ou código':'Pesquisar em '+section.title;
    filterBooks();
  }catch(err){
    if(gen!==generation)return;
    if(refresh&&section)filterBooks();
    else if(path.length)row(results,'Voltar às publicações','#library');
    $('status').textContent=err.message;
  }finally{
    $('refresh').disabled=false;
  }
}
$('refresh').onclick=()=>library(true);
const searchTab=initSearch(api);
async function settings(){
  $('settingsStatus').textContent='Carregando idiomas…';
  const langs=await api('languages');
  $('language').replaceChildren();
  for(const [key,name] of Object.entries(langs).sort((a,b)=>a[1].localeCompare(b[1],'pt-BR'))){
    $('language').add(new Option(name+' ('+key+')',key,false,language===key));
  }
  $('color').value=color;
  $('settingsStatus').textContent='O texto diário está disponível em português, inglês, espanhol e francês.';
}
$('language').onchange=async e=>{
  try{
    await save('lang',e.target.value);
    language=e.target.value;
    lastIndex=null;
    catalog=section=null;
    $('settingsStatus').textContent='Idioma salvo.';
  }catch(err){$('settingsStatus').textContent=err.message;}
};
$('color').onchange=async e=>{
  try{await save('highlight-colors',e.target.value);color=e.target.value;}
  catch(err){$('settingsStatus').textContent=err.message;}
};

function chapterAt(i) {
  if(reader?.chapters[i]) location.hash='read/'+reader.code+'/'+reader.chapters[i].url;
}
$('prev').onclick=()=>chapterAt(reader.index-1);
$('next').onclick=()=>chapterAt(reader.index+1);
$('contents').onchange=e=>chapterAt(Number(e.target.value));
document.addEventListener('keydown',e=>{
  if(!reader||$('editor').open||e.target.matches('input,select,textarea')||e.altKey||e.metaKey)return;
  if(e.key==='ArrowRight')$('next').click();
  if(e.key==='ArrowLeft')$('prev').click();
});

function drawMarks(){
  const page=$('page');
  // Only the server's allowlisted, reconstructed chapter enters this HTML sink.
  page.innerHTML=reader.body;
  const text=document.createTreeWalker(page,NodeFilter.SHOW_TEXT);
  const nodes=[];
  let at=0;
  while(text.nextNode()){
    const node=text.currentNode;
    nodes.push({node,at});
    at+=node.length;
  }
  for(const entry of [...reader.marks].sort((a,b)=>b.start-a.start)){
    for(const {node,at} of nodes){
      const a=Math.max(0,entry.start-at), b=Math.min(node.length,entry.end-at);
      if(a>=b)continue;
      const range=new Range();
      range.setStart(node,a);
      range.setEnd(node,b);
      const mark=document.createElement('mark');
      mark.className=entry.color;
      mark.title=entry.note||'Editar destaque';
      mark.onclick=e=>{e.preventDefault();openEditor(entry);};
      range.surroundContents(mark);
    }
  }
}
function openEditor(entry){
  editing=entry;
  $('memo').value=entry?entry.note:reader.memo;
  $('excerpt').textContent=entry?$('page').textContent.slice(entry.start,entry.end):'Anotação do capítulo';
  $('erase').hidden=!entry;
  $('saveError').textContent='';
  $('editor').showModal();
}
$('note').onclick=()=>openEditor(null);
$('cancel').onclick=()=>$('editor').close();
async function storeChanges(erase){
  const marks=reader.marks.filter(m=>m!==editing);
  const memo=editing?reader.memo:$('memo').value;
  if(editing&&!erase)marks.push({...editing,note:$('memo').value});
  try{
    await save(reader.key,JSON.stringify({marks,memo}));
    Object.assign(reader,{marks,memo});
    $('editor').close();
    drawMarks();
  }catch(err){$('saveError').textContent=err.message;}
}
$('erase').onclick=()=>storeChanges(true);
$('noteForm').onsubmit=e=>{e.preventDefault();storeChanges(false);};
document.addEventListener('selectionchange',()=>{
  const s=getSelection(), page=$('page');
  $('highlight').hidden=true;
  if(!reader||s.isCollapsed||!s.rangeCount||!page.contains(s.anchorNode)||!page.contains(s.focusNode))return;
  const r=s.getRangeAt(0);
  const prefix=new Range();
  prefix.selectNodeContents(page);
  prefix.setEnd(r.startContainer,r.startOffset);
  const start=prefix.toString().length, end=start+r.toString().length;
  if(end<=start||reader.marks.some(m=>m.start<end&&m.end>start))return;
  selected={start,end,color,note:''};
  $('highlight').hidden=false;
});
$('highlight').onmousedown=e=>e.preventDefault();
$('highlight').onclick=()=>openEditor(selected);

let pdfSession;
async function read(code,file,anchor,gen){
  $('page').replaceChildren();
  $('title').textContent='Leitor';
  $('studyViews').hidden=true;
  $('readerStatus').hidden=false;
  $('readerStatus').textContent='Abrindo a publicação… O primeiro acesso pode levar alguns instantes.';
  $('error').hidden=true;
  $('note').hidden=document.querySelector('.tools').hidden=true;
  try {
    if(!validRoute.test(location.hash))throw new Error('Endereço de leitura inválido.');
    const isStudy=language==='T' && /^(w|mwb)_20[0-9]{4}$/.test(code);
    const mode=!isStudy?'auto':file==='pdf'?'pdf':file==='estudo'||file?.startsWith('wol-')?'text':'auto';
    if(isStudy){
      $('studyViews').hidden=false;
      $('studyText').href='#read/'+code+'/estudo';
      $('studyPDF').href='#read/'+code+'/pdf';
      markCurrent($('studyText'),mode==='text');
      markCurrent($('studyPDF'),mode==='pdf');
    }
    const data=lastIndex?.code===code && lastIndex.mode===mode
      ?lastIndex:await api('publications_index/'+code+'?format='+mode);
    if(gen!==generation)return;
    // EPUB titles end with the internal code, such as "(lff-T)".
    data.title=data.title.replace(/\s*\([a-zA-Z0-9]+-[A-Z0-9]+\)$/,'');
    if(isStudy){
      markCurrent($('studyText'),!data.pdf);
      markCurrent($('studyPDF'),Boolean(data.pdf));
    }
    if(data.pdf){
      $('title').textContent=data.title;
      $('readerStatus').textContent='Abrindo PDF…';
      const {openPDF}=await import('./pdf-reader.mjs');
      if(gen!==generation)return;
      pdfSession=new AbortController();
      await openPDF(data.pdf,pdfSession.signal);
      return;
    }
    lastIndex={...data,code,mode};
    const chapters=data.chapters;
    if(!chapters?.length)throw new Error('Não há capítulos disponíveis.');
    if(!file||file==='estudo'||(file.startsWith('wol-')&&!data.study))file=data.start||chapters[0].url;
    const index=chapters.findIndex(c=>c.url===file);
    const key='note:2026:'+language+':'+code+':'+file;
    const [chapter,raw]=await Promise.all([api('publications/'+code+'/'+file),get(key)]);
    if(gen!==generation)return;
    const notes=parse(raw,{});
    reader={code,file,chapters,index,key,body:chapter.body,marks:notes.marks||[],memo:notes.memo||''};
    $('title').textContent=data.title;
    $('contents').replaceChildren(...chapters.map((ch,i)=>new Option(ch.title,i,false,i===index)));
    $('prev').disabled=index<=0;
    $('next').disabled=index<0||index===chapters.length-1;
    $('note').hidden=document.querySelector('.tools').hidden=false;
    $('readerStatus').textContent='Selecione um trecho para destacar e anotar.';
    drawMarks();
    if(anchor)$('epub-'+anchor)?.scrollIntoView();
    const href='#read/'+code+'/'+file;
    const recent=parse(await get('recent'),[]);
    if(gen===generation)await save('recent',JSON.stringify([{href,title:data.title+' · '+(chapters[index]?.title||file),language},...recent.filter(x=>x.href!==href||x.language!==language)].slice(0,12)));
  } catch(err){
    if(gen===generation){$('readerStatus').textContent=err.message;$('error').hidden=false;}
  }
}

async function route(){
  const gen=++generation;
  pdfSession?.abort();
  pdfSession=null;
  reader=null;
  $('highlight').hidden=true;
  $('editor').close();
  const [name,...args]=location.hash.slice(1).split('?')[0].split('/');
  const id=['library','meetings','settings','read','pesquisa'].includes(name)?name:'home';
  for(const section of document.querySelectorAll('main > section'))section.hidden=section.id!==id;
  for(const a of document.querySelectorAll('.bar a:not(.brand)')){
    markCurrent(a,a.hash==='#'+id||(id==='read'&&a.hash===(args[0]==='nwt'?'#read/nwt/biblebooknav.xhtml':'#library')));
  }
  document.title='JW Study · '+(id==='read'?'Leitor':$(id).querySelector('h1').textContent);
  window.scrollTo(0,0);
  if(id==='read')return read(args[0],args[1],args[2],gen);
  $('readerBack').href='#library';
  $('readerBack').textContent='← Publicações';
  if(id==='library')return library();
  if(id==='pesquisa')return searchTab.restore();
  if(id==='meetings')return agenda();
  if(id==='settings')return settings();
  showDay();
  const recent=parse(await get('recent'),[]).filter(x=>x.language===language&&validRoute.test(x.href));
  $('recentArea').hidden=!recent.length;
  $('recent').replaceChildren();
  for(const item of recent.slice(0,4))row($('recent'),item.title,item.href);
}
async function start(){
  [language,color]=await Promise.all([get('lang'),get('highlight-colors')]);
  if(!['yellow','pink','blue','green'].includes(color))color='yellow';
  window.addEventListener('hashchange',route);
  await route();
}
start().catch(err=>{$('verse').textContent=err.message;});
