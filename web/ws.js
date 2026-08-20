// WebSocket 客户端：自动重连。
const WS = (() => {
  let ws = null;
  let retry = 0;
  let listeners = [];
  let timer = null;

  function connect() {
    if (!API.isAuthed()) return;
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    ws = new WebSocket(proto + '//' + location.host + '/ws');
    ws.onopen = () => { retry = 0; console.log('[ws] connected'); };
    ws.onmessage = (ev) => {
      try {
        const data = JSON.parse(ev.data);
        listeners.forEach(fn => fn(data));
      } catch (e) {}
    };
    ws.onclose = () => {
      console.log('[ws] closed, reconnect in', Math.min(1000 * retry, 10000), 'ms');
      timer = setTimeout(() => { retry++; connect(); }, Math.min(1000 * retry, 10000));
    };
    ws.onerror = () => { try { ws.close(); } catch {} };
  }
  function on(fn) { listeners.push(fn); }
  function stop() { if (timer) clearTimeout(timer); if (ws) try { ws.close(); } catch {} listeners = []; }
  return { connect, on, stop };
})();
