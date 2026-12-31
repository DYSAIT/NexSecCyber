import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import Quill from 'quill';
import TargetsModal from './TargetsModal.jsx';
import {
  SEV, SEV_RANK, SEV_LABEL, SEV_COLOR, ST_COLOR,
  esc, fmtTime, size, fileLink, toolLabel, toolOrder, fileTool, fileRest,
  renderMarkdown, highlight, formatText, langForExt,
  sanitizeNoteHtml, renderNote, noteToEditorHtml,
  accessTags,
} from './utils.js';

const IMG_EXT = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg'];

function AccessTags({ description, compact }) {
  const tags = accessTags(description);
  if (!tags.length) return null;
  return (
    <div className={`access-tags${compact ? ' compact' : ''}`}>
      {tags.map((t) => (
        <span key={t.key} className={`badge ${t.cls}`}>
          {t.label}
        </span>
      ))}
    </div>
  );
}

function FindingDescription({ description }) {
  if (!description) return <pre>(sem descrição)</pre>;
  const i = description.indexOf('\n\nDETALHE: ');
  const accRaw = i >= 0 ? description.slice(0, i) : description;
  const detail = i >= 0 ? description.slice(i + '\n\nDETALHE: '.length) : '';
  const acc = accRaw.replace(/^ACESSIBILIDADE\s+(?:\[[a-z-]+\]\s*)+:\s*/, '').replace(/^ACESSIBILIDADE:\s*/, '');
  const tags = accessTags(description);
  const hasAcc = accRaw.startsWith('ACESSIBILIDADE');
  return (
    <>
      {hasAcc ? (
        <div className="acc-box" data-tone={tags[0]?.key || 'source'}>
          <div className="acc-head">ACESSIBILIDADE</div>
          <AccessTags description={description} />
          <div className="acc-text">{acc}</div>
        </div>
      ) : null}
      {detail ? (
        <>
          <div className="detail-head">DETALHE</div>
          <pre>{detail}</pre>
        </>
      ) : hasAcc ? null : (
        <pre>{description}</pre>
      )}
    </>
  );
}

function readStored(key, fallback) {
  try {
    return localStorage.getItem(key) ?? fallback;
  } catch {
    return fallback;
  }
}

function FileGroups({ files, openAll, scope, openMap, setOpenMap, onOpenFile }) {
  if (!files.length) return <div className="empty">Nenhum arquivo.</div>;
  const groups = {};
  for (const f of files) (groups[fileTool(f)] ||= []).push(f);
  const ordered = Object.entries(groups).sort(
    (a, b) => toolOrder(a[0]) - toolOrder(b[0]) || a[0].localeCompare(b[0]),
  );
  return ordered.map(([tool, list]) => {
    const key = `${scope}:${tool}`;
    const isOpen = openMap.has(key) ? openMap.get(key) : openAll;
    return (
      <details
        key={key}
        className="filegroup"
        data-key={key}
        open={isOpen}
        onToggle={(e) => {
          const open = e.currentTarget.open;
          setOpenMap((prev) => {
            if (prev.get(key) === open) return prev;
            const next = new Map(prev);
            next.set(key, open);
            return next;
          });
        }}
      >
        <summary>
          <span>{toolLabel(tool)}</span>
          <span>{list.length}</span>
        </summary>
        {list.map((f) => {
          const rest = fileRest(f);
          const cut = rest.lastIndexOf('/');
          const path = cut >= 0 ? rest.slice(0, cut + 1) : '';
          const name = rest.slice(cut + 1);
          const href = fileLink(f);
          return (
            <a
              key={f.id}
              href={href}
              target="_blank"
              rel="noopener noreferrer"
              onClick={(e) => {
                if (e.ctrlKey || e.metaKey || e.shiftKey || e.button !== 0) return;
                e.preventDefault();
                onOpenFile(href, name || f.relpath);
              }}
            >
              <span>
                {f.finding_id ? '↳ ' : ''}
                {f.project}/{path ? <span className="fpath">{path}</span> : null}
                <span className="fname">{name}</span>
              </span>
              <span className="sz">
                {f.kind} · {size(f.size)}
              </span>
            </a>
          );
        })}
      </details>
    );
  });
}

function Spark({ files }) {
  const days = 10;
  const now = new Date();
  now.setHours(23, 59, 59, 999);
  const buckets = [];
  const labels = [];
  for (let i = days - 1; i >= 0; i--) {
    const d = new Date(now);
    d.setDate(now.getDate() - i);
    d.setHours(0, 0, 0, 0);
    buckets.push(0);
    labels.push(d.toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' }));
  }
  files.forEach((f) => {
    const t = (f.mtime || 0) * 1000;
    if (!t) return;
    const idx = days - 1 - Math.floor((now - t) / 86400000);
    if (idx >= 0 && idx < days) buckets[idx]++;
  });
  const max = Math.max(1, ...buckets);
  const W = 260, H = 90, padX = 8, padY = 8;
  const stepX = (W - padX * 2) / Math.max(1, days - 1);
  const chartBottom = H - padY - 10;
  const pts = buckets.map((v, i) => [padX + i * stepX, chartBottom - (v / max) * (chartBottom - padY)]);
  const line = pts.map((p, i) => (i ? 'L' : 'M') + p[0].toFixed(1) + ' ' + p[1].toFixed(1)).join(' ');
  const area = line + ` L${pts[pts.length - 1][0].toFixed(1)} ${chartBottom} L${pts[0][0].toFixed(1)} ${chartBottom} Z`;
  const grid = [0, 0.5, 1].map((r) => {
    const y = (padY + r * (chartBottom - padY)).toFixed(1);
    return <line key={r} className="gridline" x1={padX} x2={W - padX} y1={y} y2={y} />;
  });
  return (
    <svg className="spark" viewBox="0 0 260 90" preserveAspectRatio="none">
      <defs>
        <linearGradient id="grad" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" style={{ stopColor: 'var(--accent)' }} />
          <stop offset="100%" style={{ stopColor: 'var(--window)' }} />
        </linearGradient>
      </defs>
      {grid}
      <path className="area" d={area} />
      <path className="line" d={line} />
      {pts.map((p, i) =>
        buckets[i] ? <circle key={i} cx={p[0]} cy={p[1]} r="2.5" style={{ fill: 'var(--accent2)' }} /> : null,
      )}
      {pts.map((p, i) =>
        i % 2 === 0 ? (
          <text key={i} x={p[0]} y={H - 1} textAnchor="middle">
            {labels[i]}
          </text>
        ) : null,
      )}
    </svg>
  );
}

function NoteModal({ finding, history, onClose, onSaved }) {
  const editorRef = useRef(null);
  const quillRef = useRef(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!editorRef.current) return undefined;
    const quill = new Quill(editorRef.current, {
      theme: 'snow',
      placeholder: 'Digite a anotação ou mensagem…',
      modules: {
        toolbar: [
          [{ header: [2, 3, false] }],
          ['bold', 'italic', 'underline'],
          [{ list: 'ordered' }, { list: 'bullet' }],
          ['blockquote', 'code-block'],
          ['link', 'clean'],
        ],
      },
      formats: ['header', 'bold', 'italic', 'underline', 'list', 'bullet', 'blockquote', 'code-block', 'link'],
    });
    quillRef.current = quill;
    if (history && history.note) quill.clipboard.dangerouslyPasteHTML(noteToEditorHtml(history.note));
    quill.focus();
    const onKey = (e) => {
      const mod = e.ctrlKey || e.metaKey;
      const k = e.key.toLowerCase();
      if (e.key === 'Escape') {
        e.preventDefault();
        onClose();
      }
      if ((e.key === 'Enter' && mod) || (mod && k === 's')) {
        e.preventDefault();
        if (!saving) document.getElementById('noteSave')?.click();
      }
    };
    quill.root.addEventListener('keydown', onKey);
    return () => {
      quill.root.removeEventListener('keydown', onKey);
      quillRef.current = null;
      if (editorRef.current) editorRef.current.innerHTML = '';
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const save = async () => {
    const q = quillRef.current;
    if (!q || !q.getText().trim() || saving) return;
    const note = sanitizeNoteHtml(q.getSemanticHTML().trim());
    setSaving(true);
    try {
      const res = history
        ? await fetch(`/api/history/${history.id}`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ note }),
          })
        : await fetch(`/api/findings/${finding.id}/status`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ status: finding.status, note, note_only: true }),
          });
      if (!res.ok) {
        setSaving(false);
        return;
      }
      onSaved();
    } catch {
      setSaving(false);
    }
  };

  return (
    <div className="modal">
      <div className="modal-box note-box" role="dialog" aria-modal="true" aria-label="Editor de anotação">
        <div className="modal-head">
          <b>{history ? 'Editar anotação' : 'Nova anotação'}</b>
          <button className="close-x" type="button" title="Fechar" aria-label="Fechar" onClick={onClose}>
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M6 6l12 12M18 6 6 18" />
            </svg>
          </button>
        </div>
        <div className="note-body">
          <div id="noteEditor" ref={editorRef} />
        </div>
        <div className="note-foot">
          <button type="button" onClick={onClose}>
            Cancelar
          </button>
          <button id="noteSave" type="button" className="primary" disabled={saving} onClick={save}>
            {history ? 'Salvar' : 'Registrar'}
          </button>
        </div>
      </div>
    </div>
  );
}

function FileModal({ url, title, onClose }) {
  const path = (new URL(url, location.href).searchParams.get('path') || title || '').toLowerCase();
  const ext = path.includes('.') ? path.slice(path.lastIndexOf('.') + 1) : '';
  const isImage = IMG_EXT.includes(ext);
  const isPdf = ext === 'pdf';
  const [state, setState] = useState({ status: 'loading', text: '' });

  useEffect(() => {
    if (isImage || isPdf) return undefined;
    let alive = true;
    fetch(url)
      .then(async (res) => {
        if (!alive) return;
        if (!res.ok) {
          setState({ status: 'error', text: `Erro ${res.status} ao abrir arquivo.` });
          return;
        }
        const text = await res.text();
        if (!alive) return;
        if (!text) {
          setState({ status: 'empty', text: '' });
          return;
        }
        setState({ status: 'ready', text });
      })
      .catch(() => {
        if (alive) setState({ status: 'error', text: 'Falha ao carregar arquivo.' });
      });
    return () => {
      alive = false;
    };
  }, [url, isImage, isPdf]);

  let body;
  if (isImage) body = <img src={url} alt={title || ''} />;
  else if (isPdf) body = <iframe src={url} title={title || 'PDF'} />;
  else if (state.status === 'loading') body = <div className="empty">Carregando…</div>;
  else if (state.status === 'error') body = <div className="empty">{state.text}</div>;
  else if (state.status === 'empty') body = <div className="empty">Arquivo vazio.</div>;
  else if (ext === 'md' || ext === 'markdown')
    body = <div dangerouslySetInnerHTML={{ __html: renderMarkdown(state.text) }} />;
  else if (langForExt(ext))
    body = (
      <pre className="code">
        <code dangerouslySetInnerHTML={{ __html: highlight(formatText(state.text, ext), langForExt(ext)) }} />
      </pre>
    );
  else body = <pre>{state.text}</pre>;

  return (
    <div className="modal">
      <div className="modal-box" role="dialog" aria-modal="true" aria-label="Visualizar arquivo">
        <div className="modal-head">
          <b>{title || url}</b>
          <a href={url} target="_blank" rel="noopener noreferrer">
            Abrir em nova aba
          </a>
          <button type="button" onClick={onClose}>
            Fechar
          </button>
        </div>
        <div className="modal-body">{body}</div>
      </div>
    </div>
  );
}

function Login({ onLogin }) {
  const [username, setUsername] = useState('admin');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const submit = async (e) => {
    e.preventDefault();
    if (busy) return;
    setBusy(true);
    setError('');
    try {
      const res = await fetch('/api/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, password }),
      });
      if (!res.ok) {
        const body = await res.json().catch(() => ({}));
        setError(body.error || 'Falha no login');
        return;
      }
      setPassword('');
      onLogin();
    } catch {
      setError('Falha de conexão');
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="login-wrap">
      <form className="login-card" onSubmit={submit}>
        <img src="/logo-light.png" alt="" className="login-logo" />
        <h1>NexSecCyber</h1>
        <label htmlFor="login-username">Usuário</label>
        <input
          id="login-username"
          type="text"
          autoComplete="username"
          value={username}
          onChange={(e) => setUsername(e.target.value)}
          required
        />
        <label htmlFor="login-password">Senha</label>
        <input
          id="login-password"
          type="password"
          autoComplete="current-password"
          autoFocus
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
        />
        {error ? <div className="login-error" role="alert">{error}</div> : null}
        <button className="primary" type="submit" disabled={busy || !username || !password}>
          {busy ? 'Entrando…' : 'Entrar'}
        </button>
      </form>
    </div>
  );
}

export default function App() {
  const [authed, setAuthed] = useState(null);
  const [data, setData] = useState(null);
  const [loadError, setLoadError] = useState('');
  const dataRef = useRef(null);
  const lastRawRef = useRef('');
  const [live, setLive] = useState('');
  const [search, setSearch] = useState(() => readStored('search', ''));
  const [project, setProject] = useState(() => readStored('worker', ''));
  const [status, setStatus] = useState(() => readStored('status', ''));
  const [category, setCategory] = useState(() => readStored('category', ''));
  const [tab, setTab] = useState(() => readStored('tab', 'findings'));
  const [selected, setSelected] = useState(() => {
    const v = readStored('selected', '');
    const n = Number(v);
    return v !== '' && Number.isFinite(n) ? n : null;
  });
  const [sevFilter, setSevFilter] = useState(() => readStored('sevFilter', ''));
  const [openMap, setOpenMap] = useState(() => {
    try {
      return new Map(JSON.parse(readStored('openMap', '[]')));
    } catch {
      return new Map();
    }
  });
  const [railOpen, setRailOpen] = useState(() => readStored('railOpen', '1') !== '0');
  const [theme, setTheme] = useState(() => (readStored('theme', 'light') === 'dark' ? 'dark' : 'light'));
  const [activityOpen, setActivityOpen] = useState(() => readStored('activityOpen', '1') !== '0');
  const [fileModal, setFileModal] = useState(null);
  const [noteModal, setNoteModal] = useState(null);
  const [targetsData, setTargetsData] = useState({ active: '', targets: [] });
  const [targetModal, setTargetModal] = useState(false);

  const load = useCallback(async (force = false) => {
    try {
      const res = await fetch('/api/data');
      if (res.status === 401) {
        dataRef.current = null;
        lastRawRef.current = '';
        setAuthed(false);
        setData(null);
        setLoadError('');
        return;
      }
      if (!res.ok) {
        setLoadError(`Erro ao carregar dados (HTTP ${res.status})`);
        return;
      }
      const raw = await res.text();
      setLive(' auto-sync ' + new Date().toLocaleTimeString('pt-BR'));
      setLoadError('');
      if (!force && dataRef.current && raw === lastRawRef.current) return;
      lastRawRef.current = raw;
      const parsed = JSON.parse(raw);
      dataRef.current = parsed;
      setData(parsed);
    } catch {
      setLoadError('Falha de conexão com o dashboard');
    }
  }, []);

  const loadTargets = useCallback(async () => {
    try {
      const res = await fetch('/api/targets');
      if (res.ok) setTargetsData(await res.json());
    } catch {}
  }, []);

  useEffect(() => {
    if (!authed) return undefined;
    loadTargets();
    const id = setInterval(() => {
      if (!document.hidden) loadTargets();
    }, 5000);
    return () => clearInterval(id);
  }, [authed, loadTargets]);

  useEffect(() => {
    fetch('/api/session')
      .then((res) => res.json())
      .then((body) => setAuthed(Boolean(body.authenticated)))
      .catch(() => setAuthed(false));
  }, []);

  useEffect(() => {
    if (!authed) return undefined;
    load();
    const id = setInterval(() => {
      if (!document.hidden) load();
    }, 3000);
    return () => clearInterval(id);
  }, [authed, load]);

  const logout = async () => {
    await fetch('/api/logout', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{}',
    }).catch(() => {});
    dataRef.current = null;
    lastRawRef.current = '';
    setAuthed(false);
    setData(null);
    setLoadError('');
  };

  useEffect(() => {
    const onKey = (e) => {
      if (e.key !== 'Escape') return;
      if (targetModal) setTargetModal(false);
      else if (noteModal) setNoteModal(null);
      else if (fileModal) setFileModal(null);
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [noteModal, fileModal, targetModal]);

  useEffect(() => {
    document.querySelector('.app')?.classList.toggle('rail-open', railOpen);
    try {
      localStorage.setItem('railOpen', railOpen ? '1' : '0');
    } catch {}
  }, [railOpen]);

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    try {
      localStorage.setItem('theme', theme);
    } catch {}
  }, [theme]);

  const tools = useMemo(() => {
    if (!data) return [];
    return [...new Set(data.files.map(fileTool))].sort(
      (a, b) => toolOrder(a) - toolOrder(b) || a.localeCompare(b),
    );
  }, [data]);

  useEffect(() => {
    if (data && !tools.includes(category) && category) setCategory('');
  }, [data, tools, category]);

  useEffect(() => {
    try {
      localStorage.setItem('worker', project);
      localStorage.setItem('search', search);
      localStorage.setItem('status', status);
      localStorage.setItem('category', category);
      localStorage.setItem('tab', tab);
      localStorage.setItem('selected', selected == null ? '' : String(selected));
      localStorage.setItem('sevFilter', sevFilter);
      localStorage.setItem('openMap', JSON.stringify([...openMap]));
      localStorage.setItem('activityOpen', activityOpen ? '1' : '0');
    } catch {}
  }, [project, search, status, category, tab, selected, sevFilter, openMap, activityOpen]);

  useEffect(() => {
    if (data && project && !data.projects.some((p) => p.name === project)) setProject('');
  }, [data, project]);

  const inScope = useMemo(() => {
    if (!data) return { findings: [], files: [] };
    const q = search.trim().toLowerCase();
    const exactNumber = /^#(\d+)$/.exec(q);
    const findings = data.findings.filter(
      (f) =>
        (!project || f.project === project) &&
        (!q ||
          (exactNumber
            ? f.number === Number(exactNumber[1])
            : (f.title + ' ' + (f.description || '') + ' ' + (f.cwe || '') + ' ' + f.project + ' #' + f.number)
                .toLowerCase()
                .includes(q))),
    );
    const files = data.files.filter(
      (f) =>
        (!project || f.project === project) &&
        (!q || (f.relpath + ' ' + f.project).toLowerCase().includes(q)),
    );
    return { findings, files };
  }, [data, project, search]);

  if (authed === null) {
    return <div className="empty">Carregando…</div>;
  }
  if (!authed) {
    return <Login onLogin={() => setAuthed(true)} />;
  }
  if (!data) {
    if (loadError) {
      return (
        <div className="empty">
          <div>{loadError}</div>
          <button type="button" onClick={() => load(true)}>
            Tentar novamente
          </button>
        </div>
      );
    }
    return <div className="empty">Carregando…</div>;
  }

  const sevCounts = Object.fromEntries(SEV.map((k) => [k, inScope.findings.filter((f) => f.severity === k).length]));
  const totalForDonut = inScope.findings.length || 1;
  let acc = 0;
  const sevStops = [];
  for (const k of SEV) {
    const c = sevCounts[k];
    if (!c) continue;
    const from = (acc / totalForDonut) * 360;
    const to = ((acc + c) / totalForDonut) * 360;
    sevStops.push(`${SEV_COLOR[k]} ${from}deg ${to}deg`);
    acc += c;
  }
  const sevDonutStyle = {
    background: sevStops.length ? `conic-gradient(${sevStops.join(',')})` : 'conic-gradient(var(--line) 0 360deg)',
  };

  const stCounts = Object.fromEntries(
    data.statuses.map((k) => [k, inScope.findings.filter((f) => f.status === k).length]),
  );
  const resolved = (stCounts.closed || 0) + (stCounts['risk-accepted'] || 0);
  const pct = inScope.findings.length ? Math.round((resolved / inScope.findings.length) * 100) : 0;
  let acc2 = 0;
  const stStops = [];
  for (const k of data.statuses) {
    const c = stCounts[k] || 0;
    if (!c) continue;
    const from = (acc2 / totalForDonut) * 360;
    const to = ((acc2 + c) / totalForDonut) * 360;
    stStops.push(`${ST_COLOR[k]} ${from}deg ${to}deg`);
    acc2 += c;
  }
  const stDonutStyle = {
    background: stStops.length ? `conic-gradient(${stStops.join(',')})` : 'conic-gradient(var(--line) 0 360deg)',
  };

  const openCount = (stCounts.open || 0) + (stCounts['re-opened'] || 0);
  const kinds = {};
  inScope.files.forEach((f) => {
    kinds[f.kind] = (kinds[f.kind] || 0) + 1;
  });
  const kindEntries = Object.entries(kinds).sort((a, b) => b[1] - a[1]);
  const shownKinds = kindEntries.slice(0, 6);

  const filteredFindings = inScope.findings
    .filter((f) => (!status || f.status === status) && (!sevFilter || f.severity === sevFilter))
    .sort((a, b) => (SEV_RANK[a.severity] ?? 9) - (SEV_RANK[b.severity] ?? 9) || a.id - b.id);

  const currentFindings = tab === 'files' ? [] : filteredFindings;
  const selectedFinding =
    currentFindings.find((f) => f.id === selected) ||
    currentFindings.find((f) => f.severity === 'critical') ||
    currentFindings[0] ||
    null;
  const currentFiles =
    tab === 'files' ? inScope.files.filter((f) => !category || fileTool(f) === category) : [];
  const openAllFiles = Boolean(search.trim() || category || project);
  const countLabel =
    tab === 'files' ? `${currentFiles.length} arquivos` : `${currentFindings.length} vulnerabilidade(s)`;

  const changeStatus = async (id, newStatus) => {
    await fetch(`/api/findings/${id}/status`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ status: newStatus }),
    });
    await load(true);
  };

  const deleteHistory = async (id) => {
    if (!confirm('Excluir esta entrada do histórico?')) return;
    const res = await fetch(`/api/history/${id}`, { method: 'DELETE' });
    if (res.ok) await load(true);
  };

  const openFile = (url, title) => setFileModal({ url, title });
  const historyFor = (fid) => (data.history || []).filter((h) => h.finding_id === fid);

  const renderHistory = (fid) => {
    const items = historyFor(fid);
    if (!items.length) return <span className="meta">Sem alterações registradas.</span>;
    return items.map((h) => {
      const change =
        h.from_status === h.to_status ? (
          <span className={`badge b-${h.to_status}`}>{h.to_status}</span>
        ) : (
          <>
            <span className={`badge b-${h.from_status || 'open'}`}>{h.from_status || '—'}</span> →{' '}
            <span className={`badge b-${h.to_status}`}>{h.to_status}</span>
          </>
        );
      return (
        <div key={h.id} className="hist-item">
          <div className="hist-top">
            {change}
            <time className="hist-time" dateTime={h.changed_at} title={h.changed_at}>
              {fmtTime(h.changed_at)}
            </time>
          </div>
          {h.note ? (
            <div className="hist-note" dangerouslySetInnerHTML={{ __html: renderNote(h.note) }} />
          ) : null}
          <div className="hist-actions">
            {h.note ? (
              <button type="button" onClick={() => setNoteModal({ finding: selectedFinding || data.findings.find((f) => f.id === fid), history: h })}>
                Editar
              </button>
            ) : null}
            <button type="button" onClick={() => deleteHistory(h.id)}>
              Excluir
            </button>
          </div>
        </div>
      );
    });
  };

  return (
    <>
      <div className={`app ${railOpen ? 'rail-open' : ''}`}>
        <nav className="rail" aria-label="Navegação principal">
          <div className="rail-head">
            <div className="logo" aria-hidden="true">
              <img src={theme === 'dark' ? '/logo-dark.png' : '/logo-light.png'} alt="" />
            </div>
            <span className="rail-name" title="NexSecCyber">
              NexSecCyber
            </span>
            <button
              className="rail-toggle"
              type="button"
              title={railOpen ? 'Recolher menu' : 'Abrir menu'}
              aria-label={railOpen ? 'Recolher menu' : 'Abrir menu'}
              aria-expanded={railOpen}
              onClick={() => setRailOpen((v) => !v)}
            >
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <rect x="3" y="4" width="18" height="16" rx="2" />
                <path d="M9 4v16" />
                <path className="arrow-open" d="m14 9 3 3-3 3" />
                <path className="arrow-close" d="m16 15-3-3 3-3" />
              </svg>
            </button>
          </div>
          <button
            className={tab === 'findings' ? 'active' : ''}
            type="button"
            title="Vulnerabilidades"
            aria-label="Vulnerabilidades"
            onClick={() => setTab('findings')}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M12 3 5 6v5c0 4.4 2.9 8.4 7 9.6 4.1-1.2 7-5.2 7-9.6V6l-7-3Z" />
              <path d="M12 8v5M9.5 10.5h5" />
            </svg>
            <span className="nav-label">Vulnerabilidades</span>
          </button>
          <button
            className={tab === 'files' ? 'active' : ''}
            type="button"
            title="Evidências"
            aria-label="Evidências"
            onClick={() => setTab('files')}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z" />
            </svg>
            <span className="nav-label">Evidências</span>
          </button>
          <button
            className={targetModal ? 'active' : ''}
            type="button"
            title="Target Workers"
            aria-label="Gerenciar Target Workers"
            aria-expanded={targetModal}
            onClick={() => setTargetModal(true)}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <circle cx="12" cy="12" r="7" />
              <circle cx="12" cy="12" r="2.5" />
              <path d="M12 2v3M12 19v3M2 12h3M19 12h3" />
            </svg>
            <span className="nav-label">Target Workers</span>
          </button>
        </nav>

        <section className="main">
          <div className="topbar">
            <div className="search">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="#6b7a8c" strokeWidth="2">
                <circle cx="11" cy="11" r="7" />
                <path d="m20 20-3.5-3.5" />
              </svg>
              <input
                aria-label="Buscar vulnerabilidades e evidências"
                placeholder="Buscar #ID, título, CWE, descrição, arquivo…"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
            </div>
            <select
              aria-label="Selecionar worker"
              value={project}
              onChange={(e) => {
                setSelected(null);
                setProject(e.target.value);
              }}
            >
              <option value="">Todos os workers</option>
              {data.projects.map((p) => (
                <option key={p.id} value={p.name}>
                  {p.name}
                </option>
              ))}
            </select>
            <div className="topright">
              <select aria-label="Filtrar por status" value={status} onChange={(e) => setStatus(e.target.value)}>
                <option value="">Todos os status</option>
                {data.statuses.map((s) => (
                  <option key={s} value={s}>
                    {s}
                  </option>
                ))}
              </select>
              <select
                aria-label="Filtrar por categoria"
                style={{ display: tab === 'files' ? '' : 'none' }}
                value={category}
                onChange={(e) => setCategory(e.target.value)}
              >
                <option value="">Todas as categorias</option>
                {tools.map((t) => (
                  <option key={t} value={t}>
                    {toolLabel(t)}
                  </option>
                ))}
              </select>
              <span className="pill">
                <span className="dot" />
                {live}
              </span>
              <button
                type="button"
                className="theme-toggle"
                onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
                title={theme === 'dark' ? 'Usar tema claro' : 'Usar tema escuro'}
                aria-label={theme === 'dark' ? 'Usar tema claro' : 'Usar tema escuro'}
              >
                {theme === 'dark' ? (
                  <svg viewBox="0 0 24 24" aria-hidden="true">
                    <circle cx="12" cy="12" r="4" />
                    <path d="M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.4 11.4 1.4 1.4M2 12h2m16 0h2M4.9 19.1l1.4-1.4m11.4-11.4 1.4-1.4" />
                  </svg>
                ) : (
                  <svg viewBox="0 0 24 24" aria-hidden="true">
                    <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8Z" />
                  </svg>
                )}
              </button>
              <button type="button" onClick={logout} title="Sair">
                Sair
              </button>
            </div>
          </div>

          <div className="overview-layout">
            <div className="overview-main">
              <div className="card">
                <h3>
                  <span>
                    Vulnerabilidades <small>{countLabel}</small>
                  </span>
                  <span className="seg">
                    <button
                      className={tab === 'findings' ? 'active' : ''}
                      type="button"
                      title="Vulnerabilidades"
                      aria-label="Vulnerabilidades"
                      onClick={() => setTab('findings')}
                    >
                      <svg viewBox="0 0 24 24" aria-hidden="true">
                        <path d="M12 3 5 6v5c0 4.4 2.9 8.4 7 9.6 4.1-1.2 7-5.2 7-9.6V6l-7-3Z" />
                        <path d="M12 8v5M9.5 10.5h5" />
                      </svg>
                      <span>Vulnerabilidades</span>
                    </button>
                    <button
                      className={tab === 'files' ? 'active' : ''}
                      type="button"
                      title="Evidências"
                      aria-label="Evidências"
                      onClick={() => setTab('files')}
                    >
                      <svg viewBox="0 0 24 24" aria-hidden="true">
                        <path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z" />
                      </svg>
                      <span>Evidências</span>
                    </button>
                  </span>
                </h3>
                <div className="findings-layout" style={{ display: tab === 'files' ? 'none' : '' }}>
                  <div className="list">
                    {currentFindings.length ? (
                      currentFindings.map((f) => (
                        <article
                          key={f.id}
                          className={`finding sev-${f.severity} ${selectedFinding?.id === f.id ? 'selected' : ''}`}
                          onClick={() => setSelected(f.id)}
                        >
                          <div className="title">
                            <span className="fid">#{f.number}</span> {f.title}
                          </div>
                          <div className="top">
                            <span className={`badge b-${f.severity}`}>{f.severity}</span>
                            <span className={`badge b-${f.status}`}>{f.status}</span>
                          </div>
                          <div className="meta">
                            <span>{f.project}</span>
                            {f.cwe ? <span>{f.cwe}</span> : null}
                            {f.cvss != null ? <span>CVSS {f.cvss}</span> : null}
                            <span>{f.evidence_count} evidência(s)</span>
                          </div>
                        </article>
                      ))
                    ) : (
                      <div className="empty">Nenhuma vulnerabilidade com esses filtros.</div>
                    )}
                  </div>
                  <aside className="panel detail" data-sev={selectedFinding ? selectedFinding.severity : undefined}>
                    {selectedFinding ? (
                      <>
                        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                          <span className={`badge b-${selectedFinding.severity}`}>{selectedFinding.severity}</span>
                          <span className={`badge b-${selectedFinding.status}`}>{selectedFinding.status}</span>
                        </div>
                        <h2>
                          #{selectedFinding.number} {selectedFinding.title}
                        </h2>
                        <div className="dmeta">
                          <span>{selectedFinding.project}</span>
                          {selectedFinding.cwe ? <span>{selectedFinding.cwe}</span> : null}
                          {selectedFinding.cvss != null ? <span>CVSS {selectedFinding.cvss}</span> : null}
                          {selectedFinding.source_file ? <span>fonte: {selectedFinding.source_file}</span> : null}
                        </div>
                        <div className="section">
                          <h4>Status</h4>
                          <div className="status-row">
                            {data.statuses.map((s) => (
                              <button
                                key={s}
                                type="button"
                                className={selectedFinding.status === s ? 'active' : ''}
                                onClick={() => changeStatus(selectedFinding.id, s)}
                              >
                                {s}
                              </button>
                            ))}
                          </div>
                        </div>
                        <div className="section">
                          <h4>Descrição</h4>
                          <FindingDescription description={selectedFinding.description} />
                        </div>
                        {selectedFinding.resolution ? (
                          <div className="section">
                            <h4>Resolução</h4>
                            <pre className="resolution">{selectedFinding.resolution}</pre>
                          </div>
                        ) : null}
                        <div className="section">
                          <h4>Evidências ({data.files.filter((x) => x.finding_id === selectedFinding.id).length})</h4>
                          <div className="files">
                            {data.files.some((x) => x.finding_id === selectedFinding.id) ? (
                              <FileGroups
                                files={data.files.filter((x) => x.finding_id === selectedFinding.id)}
                                openAll
                                scope="detail"
                                openMap={openMap}
                                setOpenMap={setOpenMap}
                                onOpenFile={openFile}
                              />
                            ) : (
                              <span className="meta">Nenhum arquivo vinculado diretamente.</span>
                            )}
                          </div>
                        </div>
                        <div className="section">
                          <h4>
                            <span>Histórico ({historyFor(selectedFinding.id).length})</span>
                            <button
                              className="collapse-btn hist-add-btn"
                              type="button"
                              title="Registrar anotação"
                              aria-label="Registrar anotação"
                              onClick={() => setNoteModal({ finding: selectedFinding, history: null })}
                            >
                              <svg viewBox="0 0 24 24" aria-hidden="true">
                                <path d="M21 15a2 2 0 0 1-2 2H8l-4 3V5a2 2 0 0 1 2-2h6" />
                                <path d="M17 3v6M14 6h6" />
                              </svg>
                            </button>
                          </h4>
                          <div className="history">{renderHistory(selectedFinding.id)}</div>
                        </div>
                      </>
                    ) : (
                      <div className="empty">Selecione uma vulnerabilidade para ver detalhes e evidências.</div>
                    )}
                  </aside>
                </div>
                <div style={{ display: tab === 'files' ? '' : 'none' }} className="panel">
                  <div className="files" style={{ maxHeight: '100%', overflow: 'auto' }}>
                    <FileGroups
                      files={currentFiles}
                      openAll={openAllFiles}
                      scope="files"
                      openMap={openMap}
                      setOpenMap={setOpenMap}
                      onOpenFile={openFile}
                    />
                  </div>
                </div>
              </div>
            </div>

            <aside className="charts-side">
              <div className="card resumo">
                <h3>
                  Resumo <small>{new Date().toLocaleDateString('pt-BR', { day: '2-digit', month: 'short' })}</small>
                </h3>
                <div className="big">{openCount}</div>
                <div className="muted">vulnerabilidades abertas</div>
                <div className="sev-strip">
                  {SEV.map((k) => (
                    <div
                      key={k}
                      className={`sev ${k} ${sevFilter === k ? 'active' : ''}`}
                      onClick={() => setSevFilter(sevFilter === k ? '' : k)}
                    >
                      <b>{sevCounts[k]}</b>
                      <small>{SEV_LABEL[k]}</small>
                    </div>
                  ))}
                </div>
              </div>
              <div className="card">
                <h3>
                  Arquivos <small>evidências</small>
                </h3>
                <div className="big">{inScope.files.length}</div>
                <div className="filekinds">
                  {shownKinds.length ? (
                    shownKinds.map(([k, v]) => (
                      <span key={k}>
                        {k}
                        <b>{v}</b>
                      </span>
                    ))
                  ) : (
                    <span>—</span>
                  )}
                  {kindEntries.length > shownKinds.length ? (
                    <span
                      className="more"
                      title={kindEntries
                        .slice(shownKinds.length)
                        .map(([k, v]) => `${k} ${v}`)
                        .join(', ')}
                    >
                      +{kindEntries.length - shownKinds.length} tipos
                    </span>
                  ) : null}
                </div>
              </div>
              <div className="card chartcard">
                <h3>
                  Severidade{' '}
                  <small>
                    {inScope.findings.length} vulnerabilidade(s)
                    {sevFilter ? ` · filtro: ${SEV_LABEL[sevFilter]}` : ''}
                  </small>
                </h3>
                <div className="donut-wrap">
                  <div className="donut" style={sevDonutStyle}>
                    <div className="center">
                      <b>{inScope.findings.length}</b>
                    </div>
                  </div>
                  <div className="legend">
                    {SEV.map((k) => (
                      <div key={k} className="item">
                        <span className="sw" style={{ background: SEV_COLOR[k] }} />
                        {SEV_LABEL[k]}
                        <span>{sevCounts[k]}</span>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
              <div className="card chartcard">
                <h3>
                  Progresso <small>{pct}% resolvido</small>
                </h3>
                <div className="donut-wrap">
                  <div className="donut" style={stDonutStyle}>
                    <div className="center">
                      <b>{pct}%</b>
                    </div>
                  </div>
                  <div className="legend">
                    {data.statuses.map((k) => (
                      <div key={k} className="item">
                        <span className="sw" style={{ background: ST_COLOR[k] }} />
                        {k}
                        <span>{stCounts[k] || 0}</span>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
              <div className="card chartcard activity-card">
                <h3>
                  <span>
                    Atividade <small>{inScope.files.length} arquivos · últimos 10 dias</small>
                  </span>
                  <button
                    className="collapse-btn"
                    type="button"
                    aria-expanded={activityOpen}
                    title={activityOpen ? 'Ocultar atividade' : 'Mostrar atividade'}
                    onClick={() => setActivityOpen((v) => !v)}
                  >
                    <svg viewBox="0 0 24 24">
                      <path d="m6 9 6 6 6-6" />
                    </svg>
                  </button>
                </h3>
                <div hidden={!activityOpen}>
                  <Spark files={inScope.files} />
                </div>
              </div>
            </aside>
          </div>
        </section>
      </div>

      {targetModal ? (
        <TargetsModal
          state={targetsData}
          onClose={() => setTargetModal(false)}
          onChanged={(next) => setTargetsData(next)}
        />
      ) : null}
      {fileModal ? <FileModal url={fileModal.url} title={fileModal.title} onClose={() => setFileModal(null)} /> : null}
      {noteModal ? (
        <NoteModal
          key={noteModal.history ? `h${noteModal.history.id}` : `f${noteModal.finding.id}`}
          finding={noteModal.finding}
          history={noteModal.history}
          onClose={() => setNoteModal(null)}
          onSaved={() => {
            setNoteModal(null);
            load(true);
          }}
        />
      ) : null}
    </>
  );
}
