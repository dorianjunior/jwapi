import { getDocument, GlobalWorkerOptions } from './pdfjs/pdf.min.mjs';

GlobalWorkerOptions.workerSrc = new URL('./pdfjs/pdf.worker.min.mjs', import.meta.url).href;
const $ = id => document.getElementById(id);

export async function openPDF(url, signal) {
  const reader = $('pdfReader');
  const viewport = $('pdfViewport');
  const status = $('readerStatus');
  const selector = $('pdfPage');
  const toolbar = reader.querySelector('.pdf-controls');
  const task = getDocument({
    url, httpHeaders: {'X-JW-Study': '1'},
    wasmUrl: new URL('./pdfjs/', import.meta.url).href,
    useWasm: false,
    maxImageSize: 32_000_000,
  });
  let pageNumber = 1, zoom = 1, width = 0, revision = 0;
  let renderTask, observer, resizeTimer;
  signal.addEventListener('abort', () => {
    revision++;
    clearTimeout(resizeTimer);
    observer?.disconnect();
    renderTask?.cancel();
    task.destroy().catch(console.error);
    viewport.replaceChildren();
    selector.replaceChildren();
    reader.hidden = true;
  }, {once:true});

  let pdf;
  try {
    pdf = await task.promise;
  } catch (err) {
    if (signal.aborted) return;
    throw new Error('Não foi possível abrir este PDF.', {cause: err});
  }
  if (signal.aborted) return;
  for (let i=1; i<=pdf.numPages; i++) {
    selector.add(new Option(i+' de '+pdf.numPages, i));
  }
  reader.hidden = false;

  async function paint(resetScroll = false) {
    const current = ++revision;
    renderTask?.cancel();
    width = viewport.clientWidth;
    selector.value = pageNumber;
    $('prevPDF').disabled = pageNumber === 1;
    $('nextPDF').disabled = pageNumber === pdf.numPages;
    $('lessPDF').disabled = zoom <= 1;
    $('morePDF').disabled = zoom >= 3;
    $('fitPDF').textContent = Math.round(zoom * 100) + '%';
    viewport.setAttribute('aria-busy', 'true');
    try {
      const page = await pdf.getPage(pageNumber);
      if (current !== revision) return;
      const base = page.getViewport({scale:1});
      const cssWidth = width * zoom;
      // Bound the backing canvas on high-DPI phones even at maximum zoom.
      const scale = Math.min(cssWidth * Math.min(window.devicePixelRatio || 1, 2) / base.width,
        Math.sqrt(8_000_000 / (base.width * base.height)), 8192 / Math.max(base.width, base.height));
      const view = page.getViewport({scale});
      const canvas = document.createElement('canvas');
      canvas.width = Math.ceil(view.width);
      canvas.height = Math.ceil(view.height);
      canvas.style.width = cssWidth + 'px';
      canvas.setAttribute('role','img');
      canvas.setAttribute('aria-label','Página '+pageNumber+' de '+pdf.numPages);
      renderTask = page.render({canvas, viewport:view});
      await renderTask.promise;
      if (current !== revision) return;
      viewport.replaceChildren(canvas);
      status.hidden = true;
      if (resetScroll) {
        viewport.scrollLeft = 0;
        toolbar.scrollIntoView({block:'start'});
      }
    } catch (err) {
      if (current !== revision) return;
      console.error(err);
      viewport.replaceChildren();
      status.hidden = false;
      status.textContent = 'Não foi possível exibir a página '+pageNumber+'. Tente outra página ou recarregue a publicação.';
    } finally {
      if (current === revision) viewport.removeAttribute('aria-busy');
    }
  }

  function changePage(number) {
    if (number < 1 || number > pdf.numPages || number === pageNumber) return;
    pageNumber = number;
    paint(true);
  }
  function changeZoom(value) {
    zoom = Math.min(3, Math.max(1, value));
    paint();
  }
  const on = (id, fn) => $(id).addEventListener('click', fn, {signal});
  on('prevPDF', () => changePage(pageNumber-1));
  on('nextPDF', () => changePage(pageNumber+1));
  on('lessPDF', () => changeZoom(zoom-0.25));
  on('morePDF', () => changeZoom(zoom+0.25));
  on('fitPDF', () => changeZoom(1));
  selector.addEventListener('change', () => changePage(Number(selector.value)), {signal});
  document.addEventListener('keydown', e => {
    if (e.altKey || e.metaKey || e.ctrlKey || e.target.matches('select,input,textarea') || zoom > 1) return;
    if (e.key === 'ArrowRight') changePage(pageNumber+1);
    if (e.key === 'ArrowLeft') changePage(pageNumber-1);
  }, {signal});
  observer = new ResizeObserver(() => {
    clearTimeout(resizeTimer);
    if (width !== viewport.clientWidth) resizeTimer = setTimeout(() => paint(), 120);
  });
  observer.observe(viewport);
  await paint();
}
