// In WOL order. PublicationTypeId comes from the multilingual v4 catalog.
const categories = [
  ['biblia','Bíblia','bible',1],
  ['glossario','Glossário','publications'],
  ['estudo-perspicaz','Estudo Perspicaz','publications'],
  ['indice','Índice','publications',6],
  ['a-sentinela','A Sentinela','watchtower',14],
  ['despertai','Despertai!','awake',13],
  ['livros','Livros','books',2],
  ['apostilas','Apostilas','workbook',30],
  ['ministerio-do-reino','Ministério do Reino','ministry',7],
  ['brochuras-e-livretos','Brochuras e Livretos','brochures',4],
  ['folhetos','Folhetos','tracts',10],
  ['programas','Programas','programs',31,12],
  ['series-de-artigos','Séries de artigos','articles',22],
  ['manuais-e-orientacoes','Manuais e Orientações','manuals',17],
  ['outras','Outras publicações','publications']
];
const byType=new Map();
for(const [id,,, ...types] of categories)for(const type of types)byType.set(type,id);

const series = [
  ['livros','anuarios','Anuários',/^(yb|syr)\w*\d{2}$/i],
  ['brochuras-e-livretos','examine-as-escrituras','Examine as Escrituras',/^es\d{2}$/i],
  ['folhetos','noticias-do-reino','Notícias do Reino',/^kn\d+$/i],
  ['programas','superintendente','Assembleia de Circuito com o Superintendente de Circuito',/^ca-copgm/i],
  ['programas','representante','Assembleia de Circuito com o Representante da Filial',/^ca-brpgm/i],
  ['programas','congresso','Congresso',/^co-pgm/i]
];
const annual = new Set(['a-sentinela','despertai','apostilas','ministerio-do-reino']);
const editions = new Map([['wp','Edição para o Público'],['w','Edição de Estudo'],['ws','Edição Fácil de Ler']]);
const alphabetical = new Intl.Collator('pt-BR',{sensitivity:'base',ignorePunctuation:true,numeric:true});

function folder(title,href,icon) {
  return {title,href,icon,children:new Map(),books:[],all:[]};
}

function child(parent,id,title,icon=parent.icon) {
  if(!parent.children.has(id))parent.children.set(id,folder(title,parent.href+'/'+id,icon));
  return parent.children.get(id);
}

export function buildLibrary(books,language) {
  const root=folder('Publicações','#library');
  root.all=books;
  for(const [id,title,icon] of categories)child(root,id,title,icon);
  for(const [category,id,title] of series)child(root.children.get(category),id,title);

  for(const book of books){
    // Both reference works are classified as books in the catalog.
    const id=book.code==='it'?'estudo-perspicaz':book.code==='nwtstg'?'glossario':byType.get(book.type)||'outras';
    const section=root.children.get(id);
    section.all.push(book);
    let target=section;
    if(annual.has(id)&&book.year){
      const year=String(book.year);
      target=child(section,year,section.title+' — '+year);
    }else{
      const group=series.find(([category,,,pattern])=>category===id&&pattern.test(book.code));
      if(group)target=section.children.get(group[1]);
    }
    if(target!==section)target.all.push(book);
    target.books.push(book);
  }

  for(const [id,section] of root.children){
    if(!section.all.length){
      root.children.delete(id);
      continue;
    }
    for(const [key,group] of section.children){
      if(!group.all.length)section.children.delete(key);
      // The catalog is newest first. Inside a year, start with January.
      if(annual.has(id))group.books.reverse();
      if(id==='a-sentinela')splitEditions(group);
    }
    if(['livros','brochuras-e-livretos','folhetos','series-de-artigos'].includes(id)){
      section.books.sort((a,b)=>alphabetical.compare(a.shortTitle||a.title,b.shortTitle||b.title));
    }
    if(id==='biblia')section.books.sort((a,b)=>Number(b.code==='nwt')-Number(a.code==='nwt'));
    if(language==='T'&&(id==='estudo-perspicaz'||id==='glossario')){
      section.reference=section.books[0].code;
    }
  }
  return root;
}

function splitEditions(year) {
  const groups=new Map();
  for(const book of year.books){
    const symbol=book.code.split('_')[0];
    if(!groups.has(symbol))groups.set(symbol,[]);
    groups.get(symbol).push(book);
  }
  if(groups.size<2)return;
  for(const [symbol,title] of editions){
    if(!groups.has(symbol))continue;
    const edition=child(year,symbol,title);
    edition.books=edition.all=groups.get(symbol);
    groups.delete(symbol);
  }
  year.books=[...groups.values()].flat();
}

const clean=s=>s.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g,'');
export function searchBooks(section,query) {
  const q=clean(query.trim());
  return section.all.filter(b=>clean([b.title,b.shortTitle,b.code].join(' ')).includes(q));
}

// Reference entries are loaded only after choosing a letter.
export async function openLibrary(root,path,api) {
  const trail=[root];
  let section=root;
  for(const id of [...path,null]){
    if(section.reference&&!section.children.size){
      const letters=await api('reference/'+section.reference);
      for(const {title,code} of letters){
        child(section,code.split('-').pop(),title).indexCode=code;
      }
      section.books=[];
    }
    if(section.indexCode&&!section.books.length){
      const code=section.indexCode;
      const {chapters}=await api('publications_index/'+code);
      section.books=section.all=chapters.map(ch=>({title:ch.title,code,file:ch.url}));
    }
    if(!id||!section.children.has(id))break;
    section=section.children.get(id);
    trail.push(section);
  }
  return trail;
}
