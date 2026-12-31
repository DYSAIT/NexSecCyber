import { size, fileLink, toolLabel, toolOrder, fileTool, fileRest } from '../utils.js';

const collator = new Intl.Collator('pt-BR', { numeric: true, sensitivity: 'base' });

function FileIcon({ kind }) {
  const common = {
    className: 'ficon',
    viewBox: '0 0 24 24',
    width: 13,
    height: 13,
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth: 2,
    strokeLinecap: 'round',
    strokeLinejoin: 'round',
    'aria-hidden': true,
  };
  if (kind === 'image') {
    return (
      <svg {...common}>
        <rect x="3" y="4" width="18" height="16" rx="2" />
        <circle cx="8.5" cy="9.5" r="1.5" />
        <path d="m21 15-5-5L5 20" />
      </svg>
    );
  }
  if (kind === 'pdf' || kind === 'report') {
    return (
      <svg {...common}>
        <path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8Z" />
        <path d="M14 3v5h5M9 13h6M9 17h4" />
      </svg>
    );
  }
  if (['json', 'jsonl', 'xml', 'html'].includes(kind)) {
    return (
      <svg {...common}>
        <path d="m8 8-4 4 4 4M16 8l4 4-4 4M13 6l-2 12" />
      </svg>
    );
  }
  if (kind === 'database') {
    return (
      <svg {...common}>
        <ellipse cx="12" cy="5" rx="8" ry="3" />
        <path d="M4 5v14c0 1.7 3.6 3 8 3s8-1.3 8-3V5M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3" />
      </svg>
    );
  }
  if (['log', 'output', 'error', 'exit-code', 'text', 'http-header', 'http-body'].includes(kind)) {
    return (
      <svg {...common}>
        <rect x="3" y="4" width="18" height="16" rx="2" />
        <path d="m7 9 3 3-3 3M13 15h4" />
      </svg>
    );
  }
  return (
    <svg {...common}>
      <path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8Z" />
      <path d="M14 3v5h5" />
    </svg>
  );
}

function groupByTool(files) {
  const groups = {};
  for (const f of files) (groups[fileTool(f)] ||= []).push(f);
  return Object.entries(groups).sort(
    (a, b) => toolOrder(a[0]) - toolOrder(b[0]) || collator.compare(a[0], b[0]),
  );
}

export function fileGroupKeys(files, scope) {
  if (scope !== 'files') return [...new Set(files.map((f) => `${scope}:${fileTool(f)}`))];
  const keys = new Set();
  for (const f of files) keys.add(`${scope}:${f.project}:${fileTool(f)}`);
  return [...keys];
}

function ToolGroups({ files, scopeKey, openAll, openMap, setOpenMap, onOpenFile, findingNumbers, showProject }) {
  return groupByTool(files).map(([tool, list]) => {
    const key = `${scopeKey}:${tool}`;
    const isOpen = openMap.has(key) ? openMap.get(key) : openAll;
    const sorted = [...list].sort(
      (a, b) => collator.compare(a.kind || '', b.kind || '') || collator.compare(fileRest(a), fileRest(b)),
    );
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
        {sorted.map((f) => {
          const rest = fileRest(f);
          const cut = rest.lastIndexOf('/');
          const path = cut >= 0 ? rest.slice(0, cut + 1) : '';
          const name = rest.slice(cut + 1);
          const href = fileLink(f);
          const findingNumber = f.finding_id != null ? findingNumbers?.[f.finding_id] : null;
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
              <span className="fmain">
                {f.finding_id ? (
                  <span className="flink">{findingNumber ? `↳ #${findingNumber}` : '↳'}</span>
                ) : null}
                {showProject ? `${f.project}/` : null}
                {path ? <span className="fpath">{path}</span> : null}
                <FileIcon kind={f.kind} />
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

export default function FileGroups({ files, openAll, scope, openMap, setOpenMap, onOpenFile, findingNumbers }) {
  if (!files.length) return <div className="empty">Nenhum arquivo.</div>;
  if (scope !== 'files') {
    return (
      <ToolGroups
        files={files}
        scopeKey={scope}
        openAll={openAll}
        openMap={openMap}
        setOpenMap={setOpenMap}
        onOpenFile={onOpenFile}
        findingNumbers={findingNumbers}
        showProject
      />
    );
  }
  const byProject = {};
  for (const f of files) (byProject[f.project] ||= []).push(f);
  const projects = Object.entries(byProject).sort((a, b) => collator.compare(a[0], b[0]));
  return projects.map(([project, list]) => {
    const total = list.reduce((sum, f) => sum + (f.size || 0), 0);
    return (
      <section key={project} className="fproject-group">
        <div className="fproject-head">
          <b>{project}</b>
          <span>
            {list.length} arquivo(s) · {size(total)}
          </span>
        </div>
        <ToolGroups
          files={list}
          scopeKey={`files:${project}`}
          openAll={openAll}
          openMap={openMap}
          setOpenMap={setOpenMap}
          onOpenFile={onOpenFile}
          findingNumbers={findingNumbers}
          showProject={false}
        />
      </section>
    );
  });
}
