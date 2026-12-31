import { useEffect, useRef, useState } from 'react';
import Quill from 'quill';
import 'quill/dist/quill.snow.css';
import { sanitizeNoteHtml, noteToEditorHtml } from '../utils.js';

export default function NoteModal({ finding, history, onClose, onSaved }) {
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
