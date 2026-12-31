export const SEV = ['critical', 'high', 'medium', 'low', 'info'];
export const SEV_RANK = Object.fromEntries(SEV.map((s, i) => [s, i]));
export const SEV_LABEL = { critical: 'Crítico', high: 'Alto', medium: 'Médio', low: 'Baixo', info: 'Info' };
export const SEV_COLOR = { critical: 'var(--critical)', high: 'var(--high)', medium: 'var(--medium)', low: 'var(--low)', info: 'var(--info)' };
export const ST_COLOR = { open: 'var(--open)', 're-opened': 'var(--high)', closed: 'var(--ok)', 'risk-accepted': 'var(--purple)' };

const ACCESS_TAG = {
  'web-sem-auth': ['Web: sem auth', 't-web-open'],
  'web-auth': ['Web: com conta', 't-web-auth'],
  'web-parcial': ['Web: parcial', 't-web-partial'],
  'web-dificil': ['Web: difícil', 't-web-hard'],
  'fonte-dep': ['Code Base: necessário', 't-source'],
  'fonte-conf': ['Code Base: confirmou', 't-source'],
  'git-history': ['Git: histórico', 't-git'],
  'so-fonte': ['Não é web', 't-source'],
  'scanner-ok': ['Scanner: acha', 't-scan-ok'],
  'scanner-parcial': ['Scanner: parcial', 't-scan-partial'],
  'scanner-nao': ['Scanner: não acha', 't-scan-no'],
  infra: ['Infra', 't-infra'],
};

export function accessTags(description) {
  const m = String(description ?? '').match(/^ACESSIBILIDADE\s+((?:\[[a-z-]+\]\s*)+):/);
  if (!m) return [];
  return [...m[1].matchAll(/\[([a-z-]+)\]/g)]
    .filter(([, k]) => ACCESS_TAG[k])
    .map(([, k]) => ({ key: k, label: ACCESS_TAG[k][0], cls: ACCESS_TAG[k][1] }));
}


export const esc = (s) =>
  String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

export const fmtTime = (iso) => {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return String(iso ?? '');
  return d.toLocaleString('pt-BR', {
    timeZone: 'America/Sao_Paulo',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
};

export const size = (n) =>
  n > 1048576 ? (n / 1048576).toFixed(1) + ' MB' : n > 1024 ? (n / 1024).toFixed(1) + ' KB' : n + ' B';

export const fileLink = (f) => `/file?project=${encodeURIComponent(f.project)}&path=${encodeURIComponent(f.relpath)}`;

const TOOL_LABEL = { project: 'Documentos do projeto', manual: 'Evidências manuais', reports: 'Relatórios' };
export const toolLabel = (t) => TOOL_LABEL[t] || (t ? `Ferramenta: ${t}` : 'Arquivos');
export const toolOrder = (t) => (['project', 'manual', 'reports'].includes(t) ? ['project', 'manual', 'reports'].indexOf(t) : 9);

export function fileTool(f) {
  if (f.tool) return f.tool;
  const parts = (f.relpath || '').split('/');
  if (parts[0] === 'evidence' && parts.length > 1) return parts[1];
  if (parts[0] === 'reports') return 'reports';
  return 'project';
}

export function fileRest(f) {
  const tool = fileTool(f);
  const prefix = tool === 'project' ? '' : tool === 'reports' ? 'reports/' : `evidence/${tool}/`;
  return f.relpath.startsWith(prefix) ? f.relpath.slice(prefix.length) : f.relpath;
}

export function mdInline(s) {
  return esc(s)
    .replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, '<a href="$2" target="_blank" rel="noopener noreferrer">$1</a>')
    .replace(/`([^`]+)`/g, '<code>$1</code>')
    .replace(/\*\*([^*]+)\*\*/g, '<b>$1</b>')
    .replace(/\*([^*]+)\*/g, '<i>$1</i>');
}

export function renderMarkdown(text) {
  const lines = text.replace(/\r\n?/g, '\n').split('\n');
  const out = [];
  let i = 0;
  const cells = (l) => l.trim().replace(/^\||\|$/g, '').split('|').map((c) => c.trim());
  while (i < lines.length) {
    const l = lines[i];
    if (l.trim().startsWith('```')) {
      const code = [];
      i++;
      while (i < lines.length && !lines[i].trim().startsWith('```')) code.push(lines[i++]);
      i++;
      out.push(`<pre><code>${esc(code.join('\n'))}</code></pre>`);
      continue;
    }
    const h = l.match(/^(#{1,6})\s+(.*)$/);
    if (h) {
      const n = Math.min(h[1].length, 3);
      out.push(`<h${n}>${mdInline(h[2])}</h${n}>`);
      i++;
      continue;
    }
    if (/^\s*(-{3,}|\*{3,})\s*$/.test(l)) {
      out.push('<hr>');
      i++;
      continue;
    }
    if (/^\s*[-*]\s+/.test(l)) {
      const items = [];
      while (i < lines.length && /^\s*[-*]\s+/.test(lines[i]))
        items.push(`<li>${mdInline(lines[i++].replace(/^\s*[-*]\s+/, ''))}</li>`);
      out.push(`<ul>${items.join('')}</ul>`);
      continue;
    }
    if (/^\s*\d+[.)]\s+/.test(l)) {
      const items = [];
      while (i < lines.length && /^\s*\d+[.)]\s+/.test(lines[i]))
        items.push(`<li>${mdInline(lines[i++].replace(/^\s*\d+[.)]\s+/, ''))}</li>`);
      out.push(`<ol>${items.join('')}</ol>`);
      continue;
    }
    if (l.includes('|') && i + 1 < lines.length && /^\s*\|?\s*:?-{3,}/.test(lines[i + 1])) {
      const head = cells(l);
      i += 2;
      const rows = [];
      while (i < lines.length && lines[i].includes('|') && lines[i].trim()) rows.push(cells(lines[i++]));
      out.push(
        `<table><thead><tr>${head.map((c) => `<th>${mdInline(c)}</th>`).join('')}</tr></thead><tbody>${rows
          .map((r) => `<tr>${r.map((c) => `<td>${mdInline(c)}</td>`).join('')}</tr>`)
          .join('')}</tbody></table>`,
      );
      continue;
    }
    if (!l.trim()) {
      i++;
      continue;
    }
    const para = [];
    while (i < lines.length && lines[i].trim() && !/^(#{1,6}\s|```|\s*[-*]\s+|\s*\d+[.)]\s+)/.test(lines[i]))
      para.push(lines[i++]);
    out.push(`<p>${mdInline(para.join(' '))}</p>`);
  }
  return `<div class="md">${out.join('')}</div>`;
}

const EXT_LANG = {
  py: 'py', pyw: 'py', js: 'js', mjs: 'js', cjs: 'js', jsx: 'js', ts: 'js', tsx: 'js',
  sh: 'sh', bash: 'sh', zsh: 'sh', json: 'json', jsonl: 'json',
  html: 'html', htm: 'html', xml: 'xml', svg: 'xml', css: 'css', scss: 'css',
  sql: 'sql', php: 'php', c: 'c', h: 'c', cpp: 'c', cc: 'c', hpp: 'c',
  java: 'java', go: 'go', rs: 'rs', rb: 'rb', yml: 'yaml', yaml: 'yaml', toml: 'yaml', ini: 'yaml',
};

const CODE_LANGS = {
  py: { line: '#', kw: 'def class return if elif else for while in import from as with try except finally raise pass break continue and or not is None True False lambda yield async await global nonlocal assert del' },
  js: { line: '//', block: true, kw: 'const let var function return if else for while do switch case break continue new class extends import from export default async await try catch finally throw typeof instanceof null undefined true false this' },
  sh: { line: '#', kw: 'if then else elif fi for while do done case esac function in return export local readonly set unset exit echo cd' },
  json: { kw: 'true false null' },
  sql: { line: '--', kw: 'SELECT FROM WHERE INSERT INTO VALUES UPDATE SET DELETE CREATE TABLE ALTER DROP JOIN LEFT RIGHT INNER OUTER ON GROUP BY ORDER HAVING LIMIT UNION AND OR NOT NULL AS DISTINCT' },
  php: { line: '//', block: true, kw: 'function return if else elseif foreach for while do switch case break continue class extends new public private protected static echo require include try catch finally throw null true false array' },
  c: { line: '//', block: true, kw: 'int char void long short float double unsigned signed const static struct union enum typedef return if else for while do switch case break continue sizeof NULL' },
  java: { line: '//', block: true, kw: 'public private protected class interface extends implements static final void int long double boolean char String return if else for while do switch case break continue new try catch finally throw throws null true false this' },
  go: { line: '//', block: true, kw: 'package import func var const type struct interface return if else for range switch case break continue go defer map chan nil true false' },
  rs: { line: '//', block: true, kw: 'fn let mut const struct enum impl trait pub use mod match if else for while loop return break continue Some None Ok Err true false self' },
  rb: { line: '#', kw: 'def class module end if elsif else unless while until for do return yield begin rescue ensure raise require nil true false self' },
  css: { block: true },
  yaml: { line: '#', kw: 'true false null yes no on off' },
};

export function highlight(code, lang) {
  if (lang === 'html' || lang === 'xml') {
    const re = /<!--[\s\S]*?-->|<\/?[A-Za-z][^>]*>/g;
    let out = '';
    let last = 0;
    let m;
    while ((m = re.exec(code))) {
      out += esc(code.slice(last, m.index));
      const cls = m[0].startsWith('<!--') ? 'tok-com' : 'tok-tag';
      out += `<span class="${cls}">${esc(m[0])}</span>`;
      last = m.index + m[0].length;
    }
    return out + esc(code.slice(last));
  }
  const cfg = CODE_LANGS[lang] || {};
  const parts = [];
  if (cfg.block) parts.push(/\/\*[\s\S]*?\*\//.source);
  if (cfg.line === '#') parts.push(/#[^\n]*/.source);
  if (cfg.line === '//') parts.push(/\/\/[^\n]*/.source);
  if (cfg.line === '--') parts.push(/--[^\n]*/.source);
  parts.push(/"(?:[^"\\\n]|\\.)*"/.source, /'(?:[^'\\\n]|\\.)*'/.source, /`(?:[^`\\]|\\.)*`/.source);
  if (cfg.kw) parts.push('\\b(?:' + cfg.kw.trim().split(/\s+/).join('|') + ')\\b');
  parts.push(/\b\d+(?:\.\d+)?\b/.source);
  const re = new RegExp(parts.join('|'), 'g');
  let out = '';
  let last = 0;
  let m;
  while ((m = re.exec(code))) {
    out += esc(code.slice(last, m.index));
    const t = m[0];
    const cls = /^(\/\*|\/\/|#|--)/.test(t) ? 'tok-com' : /^["'`]/.test(t) ? 'tok-str' : /^\d/.test(t) ? 'tok-num' : 'tok-kw';
    out += `<span class="${cls}">${esc(t)}</span>`;
    last = m.index + t.length;
  }
  return out + esc(code.slice(last));
}

export function formatText(text, ext) {
  if (ext === 'json') {
    try {
      return JSON.stringify(JSON.parse(text), null, 2);
    } catch {}
  }
  if (ext === 'jsonl') {
    return text
      .split(/\r?\n/)
      .filter((l) => l.trim())
      .map((l) => {
        try {
          return JSON.stringify(JSON.parse(l), null, 2);
        } catch {
          return l;
        }
      })
      .join('\n');
  }
  return text;
}

export function langForExt(ext) {
  return EXT_LANG[ext];
}

const NOTE_TAGS = new Set(['P', 'BR', 'STRONG', 'B', 'EM', 'I', 'U', 'S', 'H1', 'H2', 'H3', 'H4', 'UL', 'OL', 'LI', 'BLOCKQUOTE', 'PRE', 'CODE', 'SPAN', 'DIV', 'A', 'HR', 'TABLE', 'THEAD', 'TBODY', 'TR', 'TH', 'TD', 'SUB', 'SUP']);

export function sanitizeNoteHtml(html) {
  const tpl = document.createElement('template');
  tpl.innerHTML = html;
  const walk = (parent) => {
    [...parent.childNodes].forEach((node) => {
      if (node.nodeType !== 1) return;
      if (/^(SCRIPT|STYLE|IFRAME|OBJECT|EMBED|SVG|MATH|FORM|INPUT|BUTTON|IMG|VIDEO|AUDIO)$/i.test(node.tagName)) {
        node.remove();
        return;
      }
      walk(node);
      if (!NOTE_TAGS.has(node.tagName)) {
        node.replaceWith(...node.childNodes);
        return;
      }
      [...node.attributes].forEach((attr) => {
        if (node.tagName === 'A' && attr.name === 'href' && /^(https?:|mailto:|\/)/i.test(attr.value)) return;
        if ((node.tagName === 'TD' || node.tagName === 'TH') && ['colspan', 'rowspan'].includes(attr.name) && /^\d+$/.test(attr.value)) return;
        node.removeAttribute(attr.name);
      });
      if (node.tagName === 'A' && node.hasAttribute('href')) {
        node.setAttribute('target', '_blank');
        node.setAttribute('rel', 'noopener');
      }
    });
  };
  walk(tpl.content);
  return tpl.innerHTML;
}

export function renderNote(note) {
  const raw = String(note ?? '');
  if (/^\s*</.test(raw)) return sanitizeNoteHtml(raw);
  const wrap = document.createElement('div');
  wrap.innerHTML = renderMarkdown(raw);
  return wrap.firstElementChild ? wrap.firstElementChild.innerHTML : esc(raw);
}

export function noteToEditorHtml(note) {
  return /^\s*</.test(note) ? sanitizeNoteHtml(note) : renderNote(note);
}

export function readStored(key, fallback) {
  try {
    return localStorage.getItem(key) ?? fallback;
  } catch {
    return fallback;
  }
}
