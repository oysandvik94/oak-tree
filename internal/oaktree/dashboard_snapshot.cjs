// Optional rasterizer: private HTML arrives over stdin, never argv or a server.
const fs = require('node:fs');
let browser, context, stopping = false;
async function close() {
  if (stopping) return;
  stopping = true;
  try { await context?.close(); } finally { await browser?.close(); }
}
for (const signal of ['SIGTERM', 'SIGINT']) process.on(signal, () => {
  const force = setTimeout(() => process.exit(1), 4000);
  close().finally(() => { clearTimeout(force); process.exit(1); });
});

(async () => {
  let failure = 'capture';
  try {
    let chromium;
    try { ({chromium} = require('playwright')); } catch { throw new Error('dependency'); }
    const input = JSON.parse(fs.readFileSync(0, 'utf8'));
    failure = 'browser';
    browser = await chromium.launch({headless:true,chromiumSandbox:true,executablePath:process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined,timeout:20000});
    context = await browser.newContext({viewport:{width:input.width,height:input.height},deviceScaleFactor:1,javaScriptEnabled:false,serviceWorkers:'block',acceptDownloads:false});
    let broken = false;
    await context.route('**/*', route => { broken = true; return route.abort(); });
    const page = await context.newPage();
    page.on('pageerror', () => { broken = true; });
    page.on('requestfailed', () => { broken = true; });
    failure = 'render';
    await page.setContent(input.html,{waitUntil:'load',timeout:15000});
    const rendered = await page.evaluate(async () => {
      await document.fonts.ready;
      const terminal=document.getElementById('terminal'), measure=document.getElementById('measure');
      if (!terminal || !measure || !terminal.innerText.includes('KANBAN') || !terminal.innerText.includes('KEYS')) return false;
      const cell=measure.getBoundingClientRect().width;
      if (!(cell>0)) return false;
      terminal.style.setProperty('--cw',cell+'px');
      const metadata=document.getElementById('metadata').getBoundingClientRect();
      const scale=Math.min(1,(innerWidth-32)/terminal.scrollWidth,(innerHeight-metadata.bottom-32)/terminal.scrollHeight);
      if (!(scale>0)) return false;
      terminal.style.transform=`scale(${scale})`;
      const rect=terminal.getBoundingClientRect();
      return rect.width>0 && rect.height>0 && rect.right<=innerWidth && rect.bottom<=innerHeight;
    });
    if (!rendered || broken) throw new Error('render');
    await page.screenshot({path:input.output,type:'png',fullPage:false,animations:'disabled',timeout:15000});
    if (broken) throw new Error('render');
  } catch (error) {
    process.stdout.write(error.message === 'dependency' ? 'dependency' : failure);
    process.exitCode = 1;
  } finally {
    await close();
  }
})();
