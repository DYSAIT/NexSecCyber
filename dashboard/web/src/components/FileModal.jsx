import { useEffect, useState } from 'react';
import { renderMarkdown, highlight, formatText, langForExt } from '../utils.js';

const IMG_EXT = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg'];

export default function FileModal({ url, title, onClose }) {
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
