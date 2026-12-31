import { size, fileLink, toolLabel, toolOrder, fileTool, fileRest } from '../utils.js';

export default function FileGroups({ files, openAll, scope, openMap, setOpenMap, onOpenFile }) {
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
