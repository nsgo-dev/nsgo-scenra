// What og.mjs and video.mjs drive headless Chrome with. CHROME names another build, such as Chrome for Testing.
export const chrome = process.env.CHROME ?? '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';

// A small client for the Chrome DevTools Protocol.
export async function devtools(port) {
  let url = '';
  for (let attempt = 0; attempt < 100 && !url; attempt++) {
    await new Promise((resolve) => setTimeout(resolve, 100));
    try {
      const list = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
      url = list.find((target) => target.type === 'page')?.webSocketDebuggerUrl ?? '';
    } catch {}
  }
  if (!url) throw new Error('Chrome did not open a page.');
  const ws = new WebSocket(url);
  await new Promise((resolve, reject) => {
    ws.onopen = resolve;
    ws.onerror = reject;
  });
  let next = 0;
  const pending = new Map();
  ws.onmessage = (event) => {
    const message = JSON.parse(event.data);
    const call = pending.get(message.id);
    if (!call) return;
    pending.delete(message.id);
    if (message.error) call.reject(new Error(message.error.message));
    else call.resolve(message.result);
  };
  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      const id = ++next;
      pending.set(id, { resolve, reject });
      ws.send(JSON.stringify({ id, method, params }));
    });
  return { send, close: () => ws.close() };
}
