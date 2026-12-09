// Draws the English and Chinese social cards from the site's own pieces.
// Run `bun run og` after changing the look or the screenshots; the files in
// public/ are committed, so a build does not need Chrome.
import { spawn } from 'node:child_process';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { chrome, devtools } from './chrome.mjs';

const scripts = path.dirname(fileURLToPath(import.meta.url));
const website = path.resolve(scripts, '..');
const scratch = path.join(website, '.screenshots');
const mark = readFileSync(path.join(website, 'public', 'favicon.svg'), 'utf8');
// The app in a language's words, from `bun run screenshots`.
const shot = (lang) =>
  readFileSync(path.join(website, 'src', 'assets', 'screens', lang, 'app-dark.png')).toString('base64');

const font =
  "-apple-system, BlinkMacSystemFont, 'SF Pro Text', 'Segoe UI', 'PingFang SC', 'Noto Sans SC', sans-serif";
const mono = "ui-monospace, 'SF Mono', 'JetBrains Mono', Menlo, monospace";

mkdirSync(scratch, { recursive: true });

function page(name, width, height, body, style = '') {
  const file = path.join(scratch, `${name}.html`);
  writeFileSync(
    file,
    `<!doctype html><html><head><meta charset="utf-8"><style>
      * { box-sizing: border-box; }
      html, body { margin: 0; width: ${width}px; height: ${height}px; overflow: hidden; }
      body { background: #08090c; color: #f1f3f7; font-family: ${font}; }
      ${style}
    </style></head><body>${body}</body></html>`,
  );
  return file;
}

// render screenshots the page through the DevTools Protocol and then stops Chrome: its own --screenshot writes the file, then fails to close on macOS, exiting with status 2 and leaving its helpers running.
async function render(name, width, height, file) {
  const profile = mkdtempSync(path.join(os.tmpdir(), 'scenra-og-'));
  const port = 9300 + Math.floor(Math.random() * 600);
  const browser = spawn(
    chrome,
    [
      '--headless=new',
      `--remote-debugging-port=${port}`,
      `--user-data-dir=${profile}`,
      '--hide-scrollbars',
      '--force-device-scale-factor=1',
      `--window-size=${width},${height}`,
      `file://${file}`,
    ],
    { stdio: 'ignore' },
  );
  const exited = new Promise((resolve) => browser.once('exit', resolve));
  try {
    const cdp = await devtools(port);
    await cdp.send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: false });
    const ready = `(async () => {
      while (document.readyState !== 'complete') await new Promise((r) => setTimeout(r, 50));
      await Promise.all([...document.images].map((img) => img.decode()));
      await document.fonts.ready;
      return true;
    })()`;
    const loaded = await cdp.send('Runtime.evaluate', { expression: ready, awaitPromise: true });
    if (loaded.exceptionDetails) throw new Error(loaded.exceptionDetails.exception?.description ?? 'The page failed to load.');
    const { data } = await cdp.send('Page.captureScreenshot', { format: 'png' });
    writeFileSync(path.join(website, 'public', name), Buffer.from(data, 'base64'));
    cdp.close();
  } finally {
    browser.kill('SIGTERM');
    await exited;
    rmSync(profile, { recursive: true, force: true });
  }
}

async function socialCard({ name, lang, title, lede, titleStyle }) {
  const file = page(
    name,
    1200,
    630,
    `<div class="glow"></div>
    <div class="left">
      <div class="brand">${mark}<span>Scenra</span></div>
      <h1>${title}</h1>
      <p>${lede}</p>
      <div class="platforms">macOS · Windows · Linux</div>
    </div>
    <div class="shot"><img src="data:image/png;base64,${shot(lang)}" alt=""></div>
    <div class="foot">nsgo-dev/nsgo-scenra · MIT</div>`,
    `
    .glow { position: absolute; left: 340px; top: -260px; width: 1000px; height: 900px;
      background: radial-gradient(closest-side, rgb(91 94 224 / 26%), transparent 70%); }
    .left { position: absolute; left: 64px; top: 58px; width: 520px; }
    .brand { display: flex; align-items: center; gap: 14px; }
    .brand svg { width: 52px; height: 52px; filter: drop-shadow(0 10px 24px rgb(91 94 224 / 40%)); }
    .brand span { font-size: 34px; font-weight: 700; letter-spacing: -.04em; }
    h1 { margin: 52px 0 0; font-size: 52px; line-height: 1.05; letter-spacing: -.045em; ${titleStyle} }
    p { margin: 26px 0 0; width: 460px; color: #9aa1ad; font-size: 17px; line-height: 1.55; }
    .platforms { margin-top: 30px; color: #c9caff; font-size: 16px; font-weight: 600; letter-spacing: -.01em; }
    .shot { position: absolute; left: 618px; top: 82px; width: 690px; height: 510px;
      overflow: hidden; border: 1px solid #303643; border-radius: 16px; background: #101319;
      box-shadow: 0 40px 100px -30px #000; transform: rotate(-1.2deg); }
    .shot img { width: 100%; height: 100%; object-fit: cover; object-position: left top; }
    .foot { position: absolute; left: 64px; bottom: 46px; color: #7f8794; font-family: ${mono}; font-size: 12px; }
    `,
  );
  return render(`${name}.png`, 1200, 630, file);
}

await socialCard({
  name: 'og',
  lang: 'en',
  title: 'Design apps.<br>By talking.',
  lede: 'The coding agent you already use draws your app’s screens and flow charts, in plain-text files you keep.',
  titleStyle: '',
});

await socialCard({
  name: 'og-zh',
  lang: 'zh',
  title: '把应用设计，<br>说出来。',
  lede: '你已经在用的编程智能体，把应用的界面和流程图画进你自己保存的纯文本文件。',
  titleStyle: 'font-size: 48px; letter-spacing: -.02em; line-height: 1.16;',
});

console.log('wrote public/og.png and public/og-zh.png');
