// 主应用：路由、页面渲染、交互。模块化函数，单一职责。
(() => {
  // ---- 全局状态 ----
  const state = {
    page: 'dashboard',
    currentPeriod: null,
    periods: [],
    user: null,
  };

  // ---- DOM 工具 ----
  const $ = (sel) => document.querySelector(sel);
  const el = (tag, cls, html) => {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (html !== undefined) e.innerHTML = html;
    return e;
  };
  const fmtDate = (s) => s ? new Date(s).toLocaleString('zh-CN', { hour12: false }) : '-';
  const fmtDay = (s) => s ? new Date(s).toLocaleDateString('zh-CN') : '-';
  const fmtNum = (n, d = 2) => (n === null || n === undefined) ? '-' : Number(n).toFixed(d);
  const pct = (n) => fmtNum(n, 1) + '%';
  const colorFor = (p) => p >= 70 ? 'green' : p >= 30 ? 'yellow' : 'red';
  const esc = (s) => String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

  // ---- 渲染入口 ----
  function setContent(html) { $('#page-content').innerHTML = html; }
  function showAuth() {
    $('#page-auth').style.display = 'flex';
    $('#page-content').style.display = 'none';
    $('#nav').style.display = 'none';
    $('#userbox').style.display = 'none';
  }
  function showApp() {
    $('#page-auth').style.display = 'none';
    $('#page-content').style.display = 'block';
    $('#nav').style.display = 'flex';
    $('#userbox').style.display = 'flex';
    $('#userName').textContent = state.user ? state.user.name : '';
    // 仅管理员可见审计日志入口
    const isAdmin = state.user && state.user.role === 'admin';
    const navAudit = $('#navAudit');
    if (navAudit) navAudit.style.display = isAdmin ? '' : 'none';
    renderNav();
    navigate(state.page);
  }
  function renderNav() {
    document.querySelectorAll('.navlink').forEach(a => {
      a.classList.toggle('active', a.dataset.page === state.page);
    });
  }

  // ---- 路由 ----
  const A = window.__app || (window.__app = {});
  function navigate(page, focusId) {
    state.page = page;
    renderNav();
    const pages = {
      dashboard: () => A.renderDashboard(), dept: () => A.renderDept(),
      tree: () => A.renderTree(focusId), mine: () => A.renderMine(),
      activity: () => A.renderActivity(), periods: () => A.renderPeriods(),
      audit: () => A.renderAudit ? A.renderAudit() : A.setContent('<div class="empty">无权限</div>'),
    };
    (pages[page] || pages.dashboard)();
  }

  // ---- 启动 ----
  async function init() {
    bindAuth();
    bindNav();
    if (API.isAuthed()) {
      try {
        state.user = await API.me();
        await loadPeriods();
        showApp();
        WS.connect();
        WS.on(handleWSEvent);
      } catch (e) {
        showAuth();
      }
    } else {
      showAuth();
    }
  }

  async function loadPeriods() {
    try {
      state.periods = await API.listPeriods();
      state.currentPeriod = await API.currentPeriod();
    } catch (e) {
      state.periods = [];
    }
  }

  // ---- WebSocket 事件 ----
  let lastWS = 0;
  function handleWSEvent(ev) {
    const now = Date.now();
    if (now - lastWS < 2000) return; // 节流刷新
    lastWS = now;
    if (state.page === 'dashboard' || state.page === 'mine' || state.page === 'tree' || state.page === 'dept' || state.page === 'activity') {
      navigate(state.page);
    }
  }

  // ---- 认证 ----
  function bindAuth() {
    $('#loginForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.target);
      try {
        const r = await API.login({ email: fd.get('email'), password: fd.get('password') });
        API.setToken(r.token); API.setUser(r.user);
        state.user = r.user;
        await loadPeriods();
        showApp(); WS.connect(); WS.on(handleWSEvent);
      } catch (err) { alert('登录失败：' + err.message); }
    });
    $('#registerForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = new FormData(e.target);
      try {
        const r = await API.register(Object.fromEntries(fd));
        API.setToken(r.token); API.setUser(r.user);
        state.user = r.user;
        await loadPeriods();
        showApp(); WS.connect(); WS.on(handleWSEvent);
      } catch (err) { alert('注册失败：' + err.message); }
    });
    $('#logoutBtn').addEventListener('click', () => {
      API.clear(); WS.stop(); state.user = null; showAuth();
    });
  }

  function bindNav() {
    document.querySelectorAll('.navlink').forEach(a => {
      a.addEventListener('click', () => navigate(a.dataset.page));
    });
  }

  // ---- 周期选择器（多页面复用）----
  function periodSelectorHTML() {
    const cur = state.currentPeriod ? state.currentPeriod.id : '';
    const opts = state.periods.map(p => `<option value="${p.id}" ${p.id === cur ? 'selected' : ''}>${esc(p.name)}${p.is_current ? ' (当前)' : ''}</option>`).join('');
    return `<select id="periodSel" class="period-sel">${opts || '<option>暂无周期</option>'}</select>`;
  }

  // 周期选择器接线：插入到容器，change 时更新当前周期并重渲染当前页。
  function mountPeriodSelector(container, onChange) {
    container.innerHTML = periodSelectorHTML();
    const sel = container.querySelector('#periodSel');
    sel.addEventListener('change', async () => {
      const id = sel.value;
      state.currentPeriod = state.periods.find(p => p.id === id) || state.currentPeriod;
      if (onChange) onChange();
      navigate(state.page);
    });
  }

  // 暴露给各渲染模块（在已有对象上扩展，避免覆盖 render.js 注册的渲染函数）
  Object.assign(A, { state, $, el, fmtDate, fmtDay, fmtNum, pct, colorFor, esc, setContent, navigate, periodSelectorHTML, mountPeriodSelector, loadPeriods });

  // 页面渲染函数在 render.js / render-tree.js 中注册到 A。
  window.addEventListener('load', init);
})();
