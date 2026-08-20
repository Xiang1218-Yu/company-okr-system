// API 客户端：单一职责为 HTTP 通信与 Token 注入。
const API = (() => {
  const BASE = '/api/v1';
  const TOKEN_KEY = 'okr_token';
  const USER_KEY = 'okr_user';

  function getToken() { return localStorage.getItem(TOKEN_KEY); }
  function setToken(t) { localStorage.setItem(TOKEN_KEY, t); }
  function getUser() { try { return JSON.parse(localStorage.getItem(USER_KEY)); } catch { return null; } }
  function setUser(u) { localStorage.setItem(USER_KEY, JSON.stringify(u)); }
  function clear() { localStorage.removeItem(TOKEN_KEY); localStorage.removeItem(USER_KEY); }

  async function request(method, path, body) {
    const headers = { 'Content-Type': 'application/json' };
    const token = getToken();
    if (token) headers['Authorization'] = 'Bearer ' + token;
    const opts = { method, headers };
    if (body !== undefined) opts.body = JSON.stringify(body);
    const res = await fetch(BASE + path, opts);
    let data = null;
    const text = await res.text();
    if (text) { try { data = JSON.parse(text); } catch { data = text; } }
    if (!res.ok) {
      const msg = (data && data.message) ? data.message : ('HTTP ' + res.status);
      const err = new Error(msg);
      err.status = res.status; err.data = data;
      if (res.status === 401) { clear(); }
      throw err;
    }
    return data && data.data !== undefined ? data.data : data;
  }

  return {
    // auth
    register: (b) => request('POST', '/auth/register', b),
    login: (b) => request('POST', '/auth/login', b),
    me: () => request('GET', '/auth/me'),
    // periods
    listPeriods: () => request('GET', '/periods'),
    currentPeriod: () => request('GET', '/periods/current'),
    createPeriod: (b) => request('POST', '/periods', b),
    updatePeriod: (id, b) => request('PUT', '/periods/' + id, b),
    deletePeriod: (id) => request('DELETE', '/periods/' + id),
    setCurrentPeriod: (id) => request('PUT', '/periods/' + id + '/current'),
    archivePeriod: (id) => request('PUT', '/periods/' + id + '/archive'),
    // objectives
    createObjective: (b) => request('POST', '/objectives', b),
    getObjective: (id) => request('GET', '/objectives/' + id),
    updateObjective: (id, b) => request('PUT', '/objectives/' + id, b),
    deleteObjective: (id) => request('DELETE', '/objectives/' + id),
    objectiveTree: (periodId) => request('GET', '/objectives/tree?period_id=' + periodId),
    listObjectives: (periodId, filter) => {
      let q = '?period_id=' + periodId;
      if (filter) {
        if (filter.owner_id) q += '&owner_id=' + encodeURIComponent(filter.owner_id);
        if (filter.team_id) q += '&team_id=' + encodeURIComponent(filter.team_id);
        if (filter.status) q += '&status=' + encodeURIComponent(filter.status);
      }
      return request('GET', '/objectives' + q);
    },
    // key results
    createKR: (b) => request('POST', '/key-results', b),
    updateKR: (id, b) => request('PUT', '/key-results/' + id, b),
    deleteKR: (id) => request('DELETE', '/key-results/' + id),
    updateProgress: (id, b) => request('PUT', '/key-results/' + id + '/progress', b),
    krHistory: (id, days, granularity) => {
      let q = '?days=' + (days || 30);
      if (granularity === 'week') q = '?granularity=week&weeks=' + (days || 12);
      return request('GET', '/key-results/' + id + '/history' + q);
    },
    listKR: (objectiveId) => request('GET', '/key-results?objective_id=' + objectiveId),
    batchUpdateKR: (b) => request('POST', '/key-results/batch-update', b),
    // dashboard
    companyDashboard: (periodId) => request('GET', '/dashboard/company?period_id=' + periodId),
    deptDashboard: (id, periodId) => request('GET', '/dashboard/department/' + id + '?period_id=' + periodId),
    myDashboard: (periodId) => request('GET', '/dashboard/me?period_id=' + periodId),
    // org / users / teams
    listUsers: () => request('GET', '/users'),
    listTeams: () => request('GET', '/teams'),
    teamTree: () => request('GET', '/teams/tree'),
    createOrg: (b) => request('POST', '/orgs', b),
    createTeam: (b) => request('POST', '/teams', b),
    // comments
    createComment: (b) => request('POST', '/comments', b),
    listComments: (tt, tid) => request('GET', '/comments/' + tt + '/' + tid),
    // likes
    like: (b) => request('POST', '/feedbacks/like', b),
    likeCount: (tt, tid) => request('GET', '/feedbacks/like/count?target_type=' + tt + '&target_id=' + tid),
    // reviews
    submitSelf: (b) => request('POST', '/reviews/self', b),
    submitManager: (b) => request('POST', '/reviews/manager', b),
    listReviewsByPeriod: (periodId) => request('GET', '/reviews/period/' + periodId),
    // activity / audit
    recentActivity: (limit) => request('GET', '/activities/recent?limit=' + (limit || 50)),
    auditLogs: (limit) => request('GET', '/audit-logs?limit=' + (limit || 100)),
    // session
    getToken, getUser, setToken, setUser, clear, isAuthed: () => !!getToken(),
    // xlsx 导出：直接用 token 拉取二进制并触发下载
    exportObjectives: async (periodId) => {
      const res = await fetch(BASE + '/export/objectives?period_id=' + periodId, {
        headers: { 'Authorization': 'Bearer ' + getToken() },
      });
      if (!res.ok) { const t = await res.text(); let msg = 'HTTP ' + res.status; try { msg = JSON.parse(t).message || msg; } catch {} throw new Error(msg); }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url; a.download = 'okr_objectives.xlsx';
      document.body.appendChild(a); a.click(); a.remove();
      URL.revokeObjectURL(url);
    },
    // 复盘 PDF：拉取二进制并触发下载
    fetchExport: async (id) => {
      const res = await fetch(BASE + '/reviews/' + id + '/export', {
        headers: { 'Authorization': 'Bearer ' + getToken() },
      });
      if (!res.ok) { const t = await res.text(); let msg = 'HTTP ' + res.status; try { msg = JSON.parse(t).message || msg; } catch {} throw new Error(msg); }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url; a.download = 'review_' + id + '.pdf';
      document.body.appendChild(a); a.click(); a.remove();
      URL.revokeObjectURL(url);
    },
  };
})();
