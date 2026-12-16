// WOL search tab. Results come from /api/search; articles are opened
// inline with the same server-sanitized body the reader receives.
const $ = id => document.getElementById(id);
const fields = ['q', 'fc', 'p', 'r'];

export function initSearch(api) {
  const form = $('searchForm'), hits = $('searchHits'),
        status = $('searchStatus'), more = $('moreHits');
  let generation = 0, page = 0, total = 0, shownItems = 0;

  function params() {
    const data = new FormData(form);
    const out = {};
    for (const name of fields) out[name] = data.get(name) || '';
    return out;
  }

  async function openArticle(hit, box) {
    box.replaceChildren();
    const loading = document.createElement('p');
    loading.textContent = 'Abrindo o artigo…';
    box.append(loading);
    try {
      const article = await api('search/' + hit.id);
      box.replaceChildren();
      const body = document.createElement('div');
      // Only the server's allowlisted, reconstructed article enters this sink.
      body.innerHTML = article.body;
      if (article.title && !body.querySelector('h1')) {
        const heading = document.createElement('h2');
        heading.textContent = article.title;
        box.append(heading);
      }
      box.append(body);
      if (hit.anchor) box.querySelector('#epub-' + CSS.escape(hit.anchor))?.scrollIntoView();
    } catch (err) {
      box.dataset.failed = '1';
      loading.textContent = err.message;
    }
  }

  function renderHit(hit) {
    const wrap = document.createElement('div');
    wrap.className = 'searchHit';
    const link = document.createElement('button');
    link.type = 'button';
    link.setAttribute('aria-expanded', 'false');
    link.textContent = hit.title;
    const box = document.createElement('div');
    box.className = 'searchArticle';
    box.hidden = true;
    link.onclick = () => {
      box.hidden = !box.hidden;
      link.setAttribute('aria-expanded', String(!box.hidden));
      if (box.hidden) return;
      if (!box.childElementCount || box.dataset.failed) {
        delete box.dataset.failed;
        box.replaceChildren();
        openArticle(hit, box);
      }
    };
    wrap.append(link);
    if (hit.source) {
      const source = document.createElement('span');
      source.className = 'book-detail';
      source.textContent = hit.source;
      wrap.append(source);
    }
    if (hit.snippet) {
      const snippet = document.createElement('p');
      const terms = (params().q || '').toLowerCase().match(/[\p{L}\p{N}]+/gu)?.filter(word => word.length >= 3) || [];
      if (terms.length) {
        const wanted = new Set(terms);
        const pattern = new RegExp('(' + terms.join('|') + ')', 'ig');
        for (const part of hit.snippet.split(pattern)) {
          if (!part) continue;
          if (wanted.has(part.toLowerCase())) {
            const mark = document.createElement('mark');
            mark.textContent = part;
            snippet.append(mark);
          } else snippet.append(part);
        }
      } else snippet.textContent = hit.snippet;
      wrap.append(snippet);
    }
    wrap.append(box);
    return wrap;
  }

  async function run(nextPage) {
    const gen = ++generation;
    const query = params();
    page = nextPage;
    const search = new URLSearchParams({ ...query, pg: String(page) });
    history.replaceState(null, '', '#pesquisa?' + search);
    status.textContent = page === 1 ? 'Pesquisando…' : 'Carregando mais resultados…';
    more.disabled = true;
    try {
      const result = await api('search?' + search);
      if (gen !== generation) return;
      total = result.total || 0;
      if (page === 1) {
        hits.replaceChildren();
        shownItems = 0;
        if (result.citation) hits.append(renderHit(result.citation));
      }
      for (const hit of result.items || []) hits.append(renderHit(hit));
      shownItems += result.items?.length || 0;
      status.textContent = total
        ? (total === 1 ? '1 resultado' : total.toLocaleString('pt-BR') + ' resultados') +
          (result.citation ? ' · referência exata acima' : '')
        : result.citation ? 'Referência exata acima.' : 'Nenhum resultado encontrado.';
      more.hidden = !(result.items?.length && shownItems < total);
      more.disabled = false;
    } catch (err) {
      if (gen !== generation) return;
      status.textContent = err.message;
      more.hidden = true;
    }
  }

  form.onsubmit = event => {
    event.preventDefault();
    run(1);
  };
  more.onclick = () => run(page + 1);

  function restore(hash) {
    const query = new URLSearchParams(location.hash.split('?')[1] || '');
    for (const name of fields) {
      const value = query.get(name);
      const field = form.elements[name];
      if (!value || !field) continue;
      if (field.tagName === 'SELECT') {
        if ([...field.options].some(option => option.value === value)) field.value = value;
      } else field.value = value;
    }
    if (query.get('q')) run(Number(query.get('pg')) || 1);
  }

  return { restore };
}
