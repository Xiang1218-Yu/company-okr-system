// 页面渲染模块。通过 window.__app 暴露的工具与全局状态协作。
(() => {
  const A = window.__app;

  // ---- 通用：进度条 ----
  function progressBar(p) {
    const c = A.colorFor(p);
    return `<div class="bar"><span class="c-${c}" style="width:${Math.max(0, Math.min(100, p))}%"></span></div>`;
  }
  function colorTag(p) {
    const c = A.colorFor(p);
    return `<span class="tag t-${c}">${A.pct(p)}</span>`;
  }

  // ---- 公司看板 ----
  A.renderDashboard = async function () {
    const pid = A.state.currentPeriod ? A.state.currentPeriod.id : '';
    A.setContent(`
      <div class="row-actions" style="margin-bottom:16px;align-items:center">
        <h2 style="margin:0">公司进度看板</h2>
        <span id="periodSlot" class="period-sel-wrap"></span>
        <button class="btn btn-sm" id="exportExcelBtn">导出Excel</button>
      </div>
      <div class="card" style="margin-bottom:12px" id="filterBar"></div>
      <div class="grid grid-3" id="statCards"></div>
      <div class="card" style="margin-top:16px">
        <h3>目标进度</h3>
        <div id="dashTable"></div>
      </div>
    `);
    A.mountPeriodSelector($('#periodSlot'));
    // 筛选条
    const users = await (async () => { try { return await API.listUsers(); } catch { return []; } })();
    $('#filterBar').innerHTML = `
      <div class="row-actions" style="flex-wrap:wrap;gap:8px">
        <label>负责人<select id="fltOwner" class="period-sel"><option value="">全部</option>${users.map(u => `<option value="${u.id}">${A.esc(u.name)}</option>`).join('')}</select></label>
        <label>状态<select id="fltStatus" class="period-sel">
          <option value="">全部</option><option value="active">进行中</option><option value="completed">已完成</option><option value="dropped">已放弃</option>
        </select></label>
      </div>`;
    const loadTable = async () => {
      try {
        const owner = $('#fltOwner') ? $('#fltOwner').value : '';
        const status = $('#fltStatus') ? $('#fltStatus').value : '';
        const items = await API.listObjectives(pid, { owner_id: owner, status });
        renderStatCards(items);
        renderDashTable(items, pid);
      } catch (e) { $('#dashTable').innerHTML = `<div class="empty">${A.esc(e.message)}</div>`; }
    };
    $('#fltOwner').onchange = loadTable;
    $('#fltStatus').onchange = loadTable;
    $('#exportExcelBtn').onclick = () => API.exportObjectives(pid).catch(e => alert(e.message));
    await loadTable();
  };

  function renderStatCards(items) {
    const n = items.length;
    const avg = n ? items.reduce((s, i) => s + (i.progress || 0), 0) / n : 0;
    const green = items.filter(i => i.progress >= 70).length;
    const red = items.filter(i => i.progress < 30).length;
    const cards = [
      ['目标总数', n, ''],
      ['平均进度', A.pct(avg), ''],
      ['达标(≥70%)', green, 't-green'],
      ['预警(<30%)', red, 't-red'],
    ];
    $('#statCards').innerHTML = cards.map(([k, v, c]) => `
      <div class="card"><div class="muted">${k}</div><div class="stat ${c}">${v}</div></div>
    `).join('');
  }
  function renderDashTable(items, pid) {
    if (!items || !items.length) { $('#dashTable').innerHTML = '<div class="empty">暂无目标</div>'; return; }
    const rows = items.map(i => `
      <tr>
        <td><a class="obj-link" data-id="${i.id}"><strong>${A.esc(i.title)}</strong></a></td>
        <td>${A.esc(i.owner_name || '-')}</td>
        <td>${i.weight}</td>
        <td>${colorTag(i.progress)}</td>
        <td style="min-width:120px">${progressBar(i.progress)}</td>
        <td><span class="pill">${i.status}</span></td>
      </tr>
    `).join('');
    $('#dashTable').innerHTML = `<table><thead><tr><th>目标</th><th>负责人</th><th>权重</th><th>进度</th><th></th><th>状态</th></tr></thead><tbody>${rows}</tbody></table>`;
    $('#exportExcelBtn').onclick = () => API.exportObjectives(pid).catch(e => alert(e.message));
    document.querySelectorAll('.obj-link').forEach(a => a.onclick = () => A.navigate('tree', a.dataset.id));
  }

  // ---- 部门看板（含子团队）----
  A.renderDept = async function () {
    const pid = A.state.currentPeriod ? A.state.currentPeriod.id : '';
    A.setContent(`
      <div class="row-actions" style="margin-bottom:16px;align-items:center">
        <h2 style="margin:0">部门进度看板</h2>
        <span id="periodSlot" class="period-sel-wrap"></span>
        <label>团队<select id="teamSel" class="period-sel"></select></label>
      </div>
      <div class="grid grid-3" id="statCards"></div>
      <div class="card" style="margin-top:16px"><h3>目标进度</h3><div id="dashTable"></div></div>
    `);
    A.mountPeriodSelector($('#periodSlot'));
    // 团队下拉（扁平展示，带层级缩进）
    let teams = [];
    try { teams = await API.listTeams(); } catch {}
    const teamRows = teams.map(t => `<option value="${t.id}">${'　'.repeat(0)}${A.esc(t.name)}（${t.type}）</option>`).join('');
    $('#teamSel').innerHTML = teamRows || '<option>暂无团队</option>';
    const loadDept = async () => {
      const tid = $('#teamSel').value;
      if (!tid) { renderStatCards([]); $('#dashTable').innerHTML = '<div class="empty">请选择团队</div>'; return; }
      try {
        const items = await API.deptDashboard(tid, pid);
        renderStatCards(items);
        renderDashTable(items, pid);
      } catch (e) { $('#dashTable').innerHTML = `<div class="empty">${A.esc(e.message)}</div>`; }
    };
    $('#teamSel').onchange = loadDept;
    await loadDept();
  };

  // ---- 审计日志（管理员）----
  A.renderAudit = async function () {
    A.setContent(`<h2>操作日志</h2><div id="auditList"></div>`);
    try {
      const logs = await API.auditLogs(100);
      if (!logs.length) { $('#auditList').innerHTML = '<div class="empty">暂无日志</div>'; return; }
      const rows = logs.map(l => `
        <tr>
          <td>${A.fmtDate(l.created_at)}</td>
          <td><span class="pill">${A.esc(l.action)}</span></td>
          <td>${A.esc(l.resource)}</td>
          <td>${A.esc(l.resource_id || '')}</td>
          <td>${A.esc(l.detail || '')}</td>
          <td>${A.esc(l.user_id ? l.user_id.slice(0, 8) : '-')}</td>
        </tr>`).join('');
      $('#auditList').innerHTML = `<div class="card"><table><thead><tr><th>时间</th><th>动作</th><th>资源</th><th>对象ID</th><th>详情</th><th>操作人</th></tr></thead><tbody>${rows}</tbody></table></div>`;
    } catch (e) { $('#auditList').innerHTML = `<div class="empty">${A.esc(e.message)}</div>`; }
  };

  // ---- 我的 OKR ----
  A.renderMine = async function () {
    const pid = A.state.currentPeriod ? A.state.currentPeriod.id : '';
    A.setContent(`<div class="row-actions" style="margin-bottom:16px;align-items:center"><h2 style="margin:0">我的 OKR</h2><span id="periodSlot"></span></div><div id="mineList"></div>`);
    A.mountPeriodSelector($('#periodSlot'));
    try {
      const items = await API.myDashboard(pid);
      if (!items.length) { $('#mineList').innerHTML = '<div class="empty">你还没有负责的目标，去目标树创建一个吧</div>'; return; }
      $('#mineList').innerHTML = items.map(i => `
        <div class="card" style="margin-bottom:12px">
          <div class="row-actions">
            <strong>${A.esc(i.title)}</strong>
            ${colorTag(i.progress)}
            <span class="pill">${i.status}</span>
          </div>
          <div class="muted" style="margin:6px 0">权重 ${i.weight} · ${i.kr_count} 个 KR</div>
          ${progressBar(i.progress)}
          <div style="margin-top:10px"><button class="btn btn-sm update-btn" data-id="${i.id}">更新进度</button>
          <button class="btn btn-sm review-btn" data-id="${i.id}">复盘评分</button></div>
        </div>
      `).join('');
      document.querySelectorAll('.update-btn').forEach(b => b.onclick = () => openProgressModal(b.dataset.id));
      document.querySelectorAll('.review-btn').forEach(b => b.onclick = () => openReviewModal(b.dataset.id));
    } catch (e) { $('#mineList').innerHTML = `<div class="empty">${A.esc(e.message)}</div>`; }
  };

  // 占位，render-tree.js 覆盖
  A.renderTree = async function () { A.setContent('<div class="empty">加载中…</div>'); };

  // ---- 周期管理 ----
  A.renderPeriods = async function () {
    A.setContent(`
      <div class="row-actions" style="margin-bottom:16px">
        <h2 style="margin:0">周期管理</h2>
        <button class="btn btn-primary btn-sm" id="newPeriodBtn">新建周期</button>
      </div>
      <div class="card"><table id="periodTable"><thead><tr><th>周期</th><th>起止</th><th>状态</th><th>当前</th><th>操作</th></tr></thead><tbody></tbody></table></div>
    `);
    const list = await API.listPeriods();
    const rows = list.map(p => `
      <tr>
        <td><strong>${A.esc(p.name)}</strong></td>
        <td>${A.fmtDay(p.start_date)} ~ ${A.fmtDay(p.end_date)}</td>
        <td><span class="pill">${p.status}</span></td>
        <td>${p.is_current ? '✓' : ''}</td>
        <td>
          <button class="btn btn-sm p-edit" data-id="${p.id}">编辑</button>
          ${p.is_current ? '' : `<button class="btn btn-sm set-cur" data-id="${p.id}">设为当前</button>`}
          ${p.status === 'active' ? `<button class="btn btn-sm arch" data-id="${p.id}">归档</button>` : ''}
          <button class="btn btn-sm p-del" data-id="${p.id}">删除</button>
        </td>
      </tr>
    `).join('');
    $('#periodTable tbody').innerHTML = rows || '<tr><td colspan="5" class="empty">暂无周期</td></tr>';
    $('#newPeriodBtn').onclick = openNewPeriod;
    document.querySelectorAll('.set-cur').forEach(b => b.onclick = async () => { try { await API.setCurrentPeriod(b.dataset.id); await A.loadPeriods(); A.renderPeriods(); } catch (e) { alert(e.message); } });
    document.querySelectorAll('.arch').forEach(b => b.onclick = async () => { try { await API.archivePeriod(b.dataset.id); await A.loadPeriods(); A.renderPeriods(); } catch (e) { alert(e.message); } });
    document.querySelectorAll('.p-edit').forEach(b => b.onclick = () => openEditPeriod(b.dataset.id));
    document.querySelectorAll('.p-del').forEach(b => b.onclick = async () => {
      if (!confirm('确认删除该周期？（周期下若有目标将无法删除）')) return;
      try { await API.deletePeriod(b.dataset.id); await A.loadPeriods(); A.renderPeriods(); }
      catch (e) { alert(e.message); }
    });
  };
  async function openEditPeriod(id) {
    const p = (await API.listPeriods()).find(x => x.id === id) || {};
    const modal = modalBox('编辑周期', `
      <form id="pEditForm" class="form">
        <label>名称<input name="name" value="${A.esc(p.name || '')}" required /></label>
        <label>开始日期<input type="date" name="start_date" value="${(p.start_date || '').slice(0, 10)}" required /></label>
        <label>结束日期<input type="date" name="end_date" value="${(p.end_date || '').slice(0, 10)}" required /></label>
        <label>状态<select name="status">
          <option value="active" ${p.status === 'active' ? 'selected' : ''}>进行中</option>
          <option value="archived" ${p.status === 'archived' ? 'selected' : ''}>已归档</option>
        </select></label>
        <button class="btn btn-primary" type="submit">保存</button>
      </form>`);
    modal.querySelector('#pEditForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = Object.fromEntries(new FormData(e.target));
      try { await API.updatePeriod(id, fd); modal.remove(); await A.loadPeriods(); A.renderPeriods(); }
      catch (err) { alert(err.message); }
    });
  }
  function openNewPeriod() {
    const today = new Date(); const q = Math.ceil((today.getMonth() + 1) / 3);
    const modal = modalBox(`新建周期`, `
      <form id="pForm" class="form">
        <label>名称<input name="name" value="Q${q} ${today.getFullYear()}" required /></label>
        <label>开始日期<input type="date" name="start_date" required /></label>
        <label>结束日期<input type="date" name="end_date" required /></label>
        <label><input type="checkbox" name="current" /> 设为当前周期</label>
        <button class="btn btn-primary" type="submit">创建</button>
      </form>`);
    modal.querySelector('#pForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = Object.fromEntries(new FormData(e.target));
      fd.current = !!fd.current;
      await API.createPeriod(fd);
      modal.remove(); await A.loadPeriods(); A.renderPeriods();
    });
  }

  // ---- 动态时间线 ----
  A.renderActivity = async function () {
    A.setContent(`<h2>团队动态</h2><div id="actList"></div>`);
    try {
      const acts = await API.recentActivity(50);
      if (!acts.length) { $('#actList').innerHTML = '<div class="empty">暂无动态</div>'; return; }
      $('#actList').innerHTML = `<ul class="timeline">${acts.map(a => `
        <li><span class="actor">${A.esc(a.actor_name || '某人')}</span> ${A.esc(a.summary)}
        <span class="when">${A.fmtDate(a.created_at)}</span></li>
      `).join('')}</ul>`;
    } catch (e) { $('#actList').innerHTML = `<div class="empty">${A.esc(e.message)}</div>`; }
  };

  // ---- 通用模态框 ----
  function modalBox(title, body) {
    const m = document.createElement('div');
    m.className = 'modal-bg';
    m.innerHTML = `<div class="modal"><h3>${A.esc(title)}</h3><div class="modal-body">${body}</div>
      <div style="text-align:right;margin-top:12px"><button class="btn btn-ghost modal-close">关闭</button></div></div>`;
    document.body.appendChild(m);
    m.querySelector('.modal-close').onclick = () => m.remove();
    m.addEventListener('click', (e) => { if (e.target === m) m.remove(); });
    return m;
  }
  A.modalBox = modalBox;

  // ---- 进度更新模态（mine 页复用）----
  async function openProgressModal(objId) {
    const modal = modalBox('更新 KR 进度', '<div class="empty">加载中…</div>');
    try {
      const krs = await API.listKR(objId);
      if (!krs.length) { modal.querySelector('.modal-body').innerHTML = '<div class="empty">该目标暂无 KR，请先在目标树添加</div>'; return; }
      const rows = krs.map(kr => `
        <div class="kr-item">
          <div style="flex:1"><div><strong>${A.esc(kr.title)}</strong></div>
          <div class="muted">${kr.initial_value} → <span id="cur-${kr.id}">${kr.current_value}</span> / ${kr.target_value} ${A.esc(kr.unit||'')} · ${A.pct(kr.progress)}</div></div>
          <input type="number" class="kr-input" data-id="${kr.id}" data-note="" step="any" value="${kr.current_value}" style="width:90px" />
        </div>
        <input class="kr-note" data-id="${kr.id}" placeholder="备注" value="" style="margin:4px 0 8px 20px;width:calc(100% - 20px)" />`).join('');
      modal.querySelector('.modal-body').innerHTML = `<div>${rows}</div>
        <button class="btn btn-primary" id="saveProgress">保存</button>`;
      modal.querySelector('#saveProgress').onclick = async () => {
        const inputs = modal.querySelectorAll('.kr-input');
        const updates = {};
        inputs.forEach(inp => {
          const id = inp.dataset.id;
          updates[id] = { value: parseFloat(inp.value), note: modal.querySelector(`.kr-note[data-id="${id}"]`).value };
        });
        await API.batchUpdateKR({ updates });
        modal.remove(); A.renderMine();
      };
    } catch (e) { modal.querySelector('.modal-body').innerHTML = `<div class="empty">${A.esc(e.message)}</div>`; }
  }

  // ---- 复盘评分模态 ----
  async function openReviewModal(objId) {
    const modal = modalBox('复盘评分', '<div class="empty">加载中…</div>');
    let review = null;
    try { review = await (await fetch('/api/v1/reviews?objective_id=' + objId, { headers: { Authorization: 'Bearer ' + API.getToken() } }).then(r => r.json())).data; } catch {}
    const isManager = A.state.user && (A.state.user.role === 'admin' || A.state.user.role === 'dept_manager' || A.state.user.role === 'team_manager');
    modal.querySelector('.modal-body').innerHTML = `
      <div class="form">
        <h3>自评（1-10）</h3>
        <input type="number" id="selfScore" min="1" max="10" value="${review && review.self_score ? review.self_score : ''}" />
        <textarea id="selfComment" placeholder="自评说明" rows="3">${review ? A.esc(review.self_comment||'') : ''}</textarea>
        <button class="btn btn-secondary" id="saveSelf">提交自评</button>
        ${isManager ? `
        <h3 style="margin-top:8px">上级评分（1-10）</h3>
        <input type="number" id="mgrScore" min="1" max="10" value="${review && review.manager_score ? review.manager_score : ''}" />
        <textarea id="mgrComment" placeholder="上级评语" rows="3">${review ? A.esc(review.manager_comment||'') : ''}</textarea>
        <button class="btn btn-primary" id="saveMgr">提交上级评分</button>` : '<div class="muted" style="margin-top:8px">上级评分需团队/部门负责人提交</div>'}
        ${review && review.final_score ? `<div class="muted" style="margin-top:8px">最终得分：<strong style="color:var(--primary)">${A.fmtNum(review.final_score)}</strong></div>` : ''}
        <button class="btn btn-ghost" id="exportReview">导出复盘报告(PDF)</button>
      </div>`;
    modal.querySelector('#saveSelf').onclick = async () => {
      await API.submitSelf({ objective_id: objId, score: parseInt(modal.querySelector('#selfScore').value), comment: modal.querySelector('#selfComment').value });
      modal.remove(); openReviewModal(objId);
    };
    const saveMgrBtn = modal.querySelector('#saveMgr');
    if (saveMgrBtn) {
      saveMgrBtn.onclick = async () => {
        await API.submitManager({ objective_id: objId, score: parseInt(modal.querySelector('#mgrScore').value), comment: modal.querySelector('#mgrComment').value });
        modal.remove(); openReviewModal(objId);
      };
    }
    modal.querySelector('#exportReview').onclick = async () => {
      try { await API.fetchExport(objId); }
      catch (e) { alert('导出失败：' + e.message); }
    };
  }
})();
