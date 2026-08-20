// 目标树页面：对齐树渲染、KR 管理、进度更新、评论、点赞、进度历史曲线。
(() => {
  const A = window.__app;
  let focusObjId = null;

  A.renderTree = async function (focusId) {
    if (focusId) focusObjId = focusId;
    const pid = A.state.currentPeriod ? A.state.currentPeriod.id : '';
    A.setContent(`
      <div class="row-actions" style="margin-bottom:16px;align-items:center">
        <h2 style="margin:0">目标对齐树</h2>
        <span id="periodSlot"></span>
        <button class="btn btn-primary btn-sm" id="newObjBtn">新建目标</button>
      </div>
      <div id="treeRoot"></div>
    `);
    A.mountPeriodSelector($('#periodSlot'));
    $('#newObjBtn').onclick = () => openNewObjective(null);
    try {
      const tree = await API.objectiveTree(pid);
      if (!tree || !tree.length) { $('#treeRoot').innerHTML = '<div class="empty">暂无目标，点击「新建目标」开始</div>'; return; }
      $('#treeRoot').innerHTML = tree.map(node => renderNode(node, 0)).join('');
      bindNodeEvents();
    } catch (e) { $('#treeRoot').innerHTML = `<div class="empty">${A.esc(e.message)}</div>`; }
    if (focusObjId) {
      const t = setTimeout(() => {
        const elNode = document.querySelector(`[data-obj="${focusObjId}"]`);
        if (elNode) { elNode.scrollIntoView({ behavior: 'smooth', block: 'center' }); elNode.style.outline = '2px solid var(--primary)'; setTimeout(() => elNode.style.outline = '', 1500); }
      }, 100);
    }
  };

  function renderNode(node, depth) {
    const o = node.objective || node;
    const c = A.colorFor(o.progress);
    const cf = o.custom_fields || (node.custom_fields || {});
    const cfTags = Object.keys(cf).length
      ? ' · ' + Object.entries(cf).map(([k, v]) => `${A.esc(k)}: ${A.esc(v)}`).join('，')
      : '';
    const krs = (node.key_results || []).map(kr => `
      <div class="kr-item" data-kr="${kr.id}">
        <span class="tag t-${A.colorFor(kr.progress)}" style="min-width:42px;text-align:center">${A.pct(kr.progress)}</span>
        <div style="flex:1">
          <div>${A.esc(kr.title)} <span class="muted">(${kr.current_value}/${kr.target_value} ${A.esc(kr.unit||'')}, 权重${kr.weight})</span></div>
        </div>
        <div class="actions">
          <button class="btn btn-sm kr-update" data-kr="${kr.id}">更新</button>
          <button class="btn btn-sm kr-chart" data-kr="${kr.id}">曲线</button>
          <button class="btn btn-sm kr-comment" data-kr="${kr.id}">评论</button>
          <button class="btn btn-sm kr-like" data-kr="${kr.id}">👍<span class="like-count" data-kr="${kr.id}"></span></button>
          <button class="btn btn-sm kr-del" data-kr="${kr.id}">删除</button>
        </div>
      </div>`).join('');
    return `
      <div class="tree-node" data-obj="${o.id}">
        <div class="obj-row">
          <div>
            <div class="title"><a class="obj-focus" data-id="${o.id}">${A.esc(o.title)}</a>
              <span class="tag t-${c}">${A.pct(o.progress)}</span>
              <span class="pill">${A.esc(o.status)}</span></div>
            <div class="muted">负责人 ${A.esc(o.owner_name || '-')} · 权重 ${o.weight}${o.description ? ' · ' + A.esc(o.description) : ''}${cfTags}</div>
          </div>
          <div class="progress-wrap">${progressBar(o.progress)}
            <button class="btn btn-sm obj-edit" data-id="${o.id}">编辑</button>
            <button class="btn btn-sm obj-add-kr" data-id="${o.id}">+KR</button>
            <button class="btn btn-sm obj-comment" data-id="${o.id}">评论</button>
            <button class="btn btn-sm obj-add-child" data-id="${o.id}">+子目标</button>
          </div>
        </div>
        ${krs ? `<div class="kr-list">${krs}</div>` : ''}
        ${node.children && node.children.length ? `<div class="tree-children">${node.children.map(ch => renderNode(ch, depth + 1)).join('')}</div>` : ''}
      </div>`;
  }

  function progressBar(p) {
    const c = A.colorFor(p);
    return `<div class="bar" style="width:100px"><span class="c-${c}" style="width:${Math.max(0, Math.min(100, p))}%"></span></div>`;
  }

  function bindNodeEvents() {
    document.querySelectorAll('.obj-focus').forEach(a => a.onclick = () => { focusObjId = a.dataset.id; });
    document.querySelectorAll('.obj-edit').forEach(b => b.onclick = () => openEditObjective(b.dataset.id));
    document.querySelectorAll('.obj-add-kr').forEach(b => b.onclick = () => openNewKR(b.dataset.id));
    document.querySelectorAll('.obj-comment').forEach(b => b.onclick = () => openComments('objective', b.dataset.id));
    document.querySelectorAll('.obj-add-child').forEach(b => b.onclick = () => openNewObjective(b.dataset.id));
    document.querySelectorAll('.kr-update').forEach(b => b.onclick = () => openKRProgress(b.dataset.kr));
    document.querySelectorAll('.kr-chart').forEach(b => b.onclick = () => openKRChart(b.dataset.kr));
    document.querySelectorAll('.kr-comment').forEach(b => b.onclick = () => openComments('kr', b.dataset.kr));
    document.querySelectorAll('.kr-like').forEach(b => b.onclick = () => toggleLike(b.dataset.kr, b));
    document.querySelectorAll('.kr-del').forEach(b => b.onclick = async () => {
      if (!confirm('确认删除该 KR？')) return;
      try { await API.deleteKR(b.dataset.kr); A.renderTree(); }
      catch (e) { alert(e.message); }
    });
    // 加载点赞数
    document.querySelectorAll('.like-count').forEach(async (s) => {
      try { const r = await API.likeCount('kr', s.dataset.kr); s.textContent = '(' + r.count + ')'; } catch {}
    });
  }

  // 收集自定义字段键值对（容器内 .cf-key/.cf-val 输入），空键丢弃，组装为对象。
  function collectCustomFields(container) {
    const out = {};
    container.querySelectorAll('.cf-row').forEach(row => {
      const k = (row.querySelector('.cf-key')?.value || '').trim();
      const v = row.querySelector('.cf-val')?.value || '';
      if (k) out[k] = v;
    });
    return out;
  }
  // 渲染自定义字段编辑行（可增删）。fields 为既有键值对。
  function customFieldsRows(fields) {
    const entries = fields ? Object.entries(fields) : [];
    const rows = (entries.length ? entries : [['', '']]).map(([k, v], i) => cfRowHTML(k, v)).join('');
    return `
      <div id="cfList">${rows}</div>
      <button class="btn btn-sm btn-ghost" type="button" id="cfAdd" style="margin-top:4px">+ 添加字段</button>`;
  }
  function cfRowHTML(k, v) {
    return `
      <div class="cf-row" style="display:flex;gap:6px;margin-bottom:6px">
        <input class="cf-key" placeholder="字段名" value="${A.esc(k||'')}" style="flex:1" />
        <input class="cf-val" placeholder="字段值" value="${A.esc(v||'')}" style="flex:2" />
        <button class="btn btn-sm btn-ghost cf-del" type="button">✕</button>
      </div>`;
  }
  // 绑定自定义字段编辑器的增删交互。
  function bindCustomFields(modal) {
    modal.querySelector('#cfAdd').onclick = () => {
      const lst = modal.querySelector('#cfList');
      lst.insertAdjacentHTML('beforeend', cfRowHTML('', ''));
      bindRowDel(lst.lastElementChild);
    };
    modal.querySelectorAll('.cf-row').forEach(bindRowDel);
  }
  function bindRowDel(row) {
    const del = row.querySelector('.cf-del');
    if (del) del.onclick = () => row.remove();
  }

  // ---- 新建/编辑目标 ----
  function openNewObjective(parentId) {
    const pid = A.state.currentPeriod ? A.state.currentPeriod.id : '';
    const modal = A.modalBox(parentId ? '新建子目标' : '新建目标', `
      <form id="objForm" class="form">
        <input type="hidden" name="period_id" value="${pid}" />
        <input type="hidden" name="parent_id" value="${parentId || ''}" />
        <label>标题(≤50字)<input name="title" required maxlength="50" /></label>
        <label>描述<textarea name="description" rows="3"></textarea></label>
        <label>权重(1-100)<input type="number" name="weight" value="1" min="1" max="100" /></label>
        <label>状态<select name="status"><option value="active">进行中</option><option value="completed">已完成</option><option value="dropped">已放弃</option></select></label>
        <label>自定义字段</label>
        ${customFieldsRows(null)}
        <button class="btn btn-primary" type="submit">创建</button>
      </form>`);
    bindCustomFields(modal);
    modal.querySelector('#objForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = Object.fromEntries(new FormData(e.target));
      if (fd.parent_id === '') delete fd.parent_id;
      fd.weight = parseInt(fd.weight);
      fd.custom_fields = collectCustomFields(modal);
      await API.createObjective(fd);
      modal.remove(); A.renderTree();
    });
  }
  async function openEditObjective(id) {
    const o = await API.getObjective(id);
    const modal = A.modalBox('编辑目标', `
      <form id="objEditForm" class="form">
        <label>标题<input name="title" required maxlength="50" value="${A.esc(o.title)}" /></label>
        <label>描述<textarea name="description" rows="3">${A.esc(o.description || '')}</textarea></label>
        <label>权重<input type="number" name="weight" value="${o.weight}" min="1" max="100" /></label>
        <label>状态<select name="status">
          <option value="active" ${o.status === 'active' ? 'selected' : ''}>进行中</option>
          <option value="completed" ${o.status === 'completed' ? 'selected' : ''}>已完成</option>
          <option value="dropped" ${o.status === 'dropped' ? 'selected' : ''}>已放弃</option>
        </select></label>
        <label>负责人ID<input name="owner_id" value="${A.esc(o.owner_id)}" /></label>
        <label>自定义字段</label>
        ${customFieldsRows(o.custom_fields)}
        <button class="btn btn-primary" type="submit">保存</button>
        <button class="btn btn-ghost" type="button" id="delObj">删除目标</button>
      </form>`);
    bindCustomFields(modal);
    modal.querySelector('#objEditForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = Object.fromEntries(new FormData(e.target));
      fd.weight = parseInt(fd.weight);
      fd.custom_fields = collectCustomFields(modal);
      await API.updateObjective(id, fd);
      modal.remove(); A.renderTree();
    });
    modal.querySelector('#delObj').onclick = async () => {
      if (!confirm('确认删除该目标及其 KR？')) return;
      await API.deleteObjective(id); modal.remove(); A.renderTree();
    };
  }

  // ---- 新建 KR ----
  function openNewKR(objId) {
    const modal = A.modalBox('新建关键结果 KR', `
      <form id="krForm" class="form">
        <input type="hidden" name="objective_id" value="${objId}" />
        <label>标题(≤30字)<input name="title" required maxlength="30" /></label>
        <div class="grid grid-3">
          <label>初始值<input type="number" step="any" name="initial_value" value="0" /></label>
          <label>当前值<input type="number" step="any" name="current_value" value="0" /></label>
          <label>目标值<input type="number" step="any" name="target_value" value="100" /></label>
        </div>
        <label>权重<input type="number" name="weight" value="1" min="1" max="100" /></label>
        <label>单位<input name="unit" placeholder="% / 次 / 元" /></label>
        <button class="btn btn-primary" type="submit">创建</button>
      </form>`);
    modal.querySelector('#krForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = Object.fromEntries(new FormData(e.target));
      ['initial_value', 'current_value', 'target_value', 'weight'].forEach(k => fd[k] = parseFloat(fd[k]));
      await API.createKR(fd);
      modal.remove(); A.renderTree();
    });
  }

  // ---- KR 进度更新 ----
  function openKRProgress(krId) {
    const modal = A.modalBox('更新 KR 进度', `
      <form id="progForm" class="form">
        <label>当前值<input type="number" step="any" name="value" id="progValue" required /></label>
        <label>备注说明<textarea name="note" rows="3" placeholder="本次更新说明"></textarea></label>
        <button class="btn btn-primary" type="submit">更新</button>
      </form>`);
    modal.querySelector('#progForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = Object.fromEntries(new FormData(e.target));
      await API.updateProgress(krId, { value: parseFloat(fd.value), note: fd.note });
      modal.remove(); A.renderTree();
    });
  }

  // ---- KR 进度历史曲线（按天/按周切换）----
  async function openKRChart(krId) {
    const modal = A.modalBox('进度历史曲线', `
      <div class="row-actions" style="margin-bottom:8px">
        <button class="btn btn-sm" id="granDay">按天</button>
        <button class="btn btn-sm" id="granWeek">按周</button>
      </div>
      <div class="chart-box"><canvas id="krChart"></canvas></div>
      <div class="muted" id="granHint" style="margin-top:8px">最近30天更新记录</div>`);
    let chart = null;
    const renderDay = async () => {
      try {
        const hist = await API.krHistory(krId, 30, 'day');
        const labels = (hist || []).map(h => A.fmtDay(h.created_at));
        const data = (hist || []).map(h => h.value);
        drawChart(modal, labels, data);
        $('#granHint').textContent = '最近30天更新记录';
      } catch (e) { modal.querySelector('.chart-box').innerHTML = `<div class="empty">${A.esc(e.message)}</div>`; }
    };
    const renderWeek = async () => {
      try {
        const pts = await API.krHistory(krId, 12, 'week');
        const labels = (pts || []).map(p => A.fmtDay(p.week_start));
        const data = (pts || []).map(p => p.value);
        drawChart(modal, labels, data);
        $('#granHint').textContent = '最近12周（取该周最后一条记录值）';
      } catch (e) { modal.querySelector('.chart-box').innerHTML = `<div class="empty">${A.esc(e.message)}</div>`; }
    };
    function drawChart(m, labels, data) {
      if (chart) chart.destroy();
      const ctx = m.querySelector('#krChart');
      if (!ctx) return;
      chart = new Chart(ctx, {
        type: 'line',
        data: { labels, datasets: [{ label: '当前值', data, borderColor: '#4f46e5', backgroundColor: 'rgba(79,70,229,.1)', fill: true, tension: .3 }] },
        options: { responsive: true, maintainAspectRatio: false, scales: { y: { beginAtZero: true } } },
      });
    }
    modal.querySelector('#granDay').onclick = renderDay;
    modal.querySelector('#granWeek').onclick = renderWeek;
    await renderDay();
  }

  // ---- 评论 ----
  async function openComments(targetType, targetId) {
    const modal = A.modalBox('评论', `
      <div id="commentList" style="max-height:300px;overflow:auto;margin-bottom:10px"></div>
      <form id="cmtForm" class="form">
        <input type="hidden" name="target_type" value="${targetType}" />
        <input type="hidden" name="target_id" value="${targetId}" />
        <textarea name="content" rows="2" placeholder="评论内容，@用户名 可提及" required></textarea>
        <button class="btn btn-primary" type="submit">发表</button>
      </form>`);
    async function load() {
      try {
        const list = await API.listComments(targetType, targetId);
        modal.querySelector('#commentList').innerHTML = list.length ? list.map(c => {
          // 高亮 @提及（对已转义文本做正则替换，包裹 span）
          const safe = A.esc(c.content).replace(/@([\w.\-]+)/g, '<span class="mention">@$1</span>');
          return `
          <div style="padding:8px 0;border-bottom:1px solid var(--border)">
            <strong>${A.esc(c.user_id.slice(0, 8))}</strong>
            <span class="muted" style="float:right">${A.fmtDate(c.created_at)}</span>
            <div style="margin-top:4px">${safe}</div>
          </div>`;
        }).join('') : '<div class="empty">暂无评论</div>';
      } catch (e) { modal.querySelector('#commentList').innerHTML = `<div class="empty">${A.esc(e.message)}</div>`; }
    }
    load();
    modal.querySelector('#cmtForm').addEventListener('submit', async (e) => {
      e.preventDefault();
      const fd = Object.fromEntries(new FormData(e.target));
      await API.createComment(fd);
      e.target.reset(); load();
    });
  }

  // ---- 点赞 ----
  async function toggleLike(krId, btn) {
    try {
      const r = await API.like({ target_type: 'kr', target_id: krId });
      const span = btn.querySelector('.like-count');
      if (span) span.textContent = '(' + r.count + ')';
      btn.style.opacity = r.liked ? '1' : '.6';
    } catch (e) { alert(e.message); }
  }
})();
