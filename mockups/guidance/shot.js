// Screenshots of the mock pages at desktop (1280) and phone (390) width.
// Usage: node shot.js <out-dir> [scale] [page-prefix], with the pages served on PORT (serve.sh shots does both).
let chromium;
try { ({ chromium } = require('playwright')); } catch { ({ chromium } = require('playwright-core')); }
(async () => {
  const b = await chromium.launch();
  const out = process.argv[2], scale = Number(process.argv[3] || 1);
  const only = process.argv[4];
  const port = process.env.PORT || '18741';
  const pages = ['00-pattern', '01-overview-loading', '02-inbox', '03-account-loading', '04-plugins', '05-ask',
    '06-add-account', '07-account-empty', '08-lots', '08b-lots-check', '09-fiefs-off', '10-overview-day-one']
    .filter(p => !only || p.startsWith(only));
  for (const [w, tag] of [[1280, 'desktop'], [390, 'phone']]) {
    for (const n of pages) {
      const p = await b.newPage({ viewport: { width: w, height: 900 }, deviceScaleFactor: scale, locale: 'pl-PL' });
      const errs = [];
      p.on('requestfailed', r => errs.push(r.url()));
      await p.goto(`http://127.0.0.1:${port}/${n}.html`);
      await p.waitForTimeout(300);
      const h = await p.evaluate(() => document.documentElement.scrollHeight);
      const sw = await p.evaluate(() => document.documentElement.scrollWidth);
      await p.screenshot({ path: `${out}/${n}-${tag}.png`, fullPage: true });
      console.log(n, tag, h, sw > w ? 'SIDEWAYS ' + sw : '', errs.join(' '));
      await p.close();
    }
  }
  await b.close();
})();
