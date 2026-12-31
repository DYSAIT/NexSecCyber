import { useState } from 'react';

export default function TargetsModal({ state, onClose, onChanged }) {
  const [url, setUrl] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const call = async (path, body) => {
    setBusy(true);
    setError('');
    try {
      const res = await fetch(path, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        setError(data.error || `Erro HTTP ${res.status}`);
        return;
      }
      onChanged(data, true);
    } catch {
      setError('Falha de conexão com o dashboard');
    } finally {
      setBusy(false);
    }
  };

  const add = async (e) => {
    e.preventDefault();
    const value = url.trim();
    if (!value) return;
    await call('/api/targets', { url: value, activate: true });
    setUrl('');
  };

  return (
    <div className="modal">
      <div className="modal-box note-box target-box" role="dialog" aria-modal="true" aria-label="Gerenciar Target Workers">
        <div className="modal-head">
          <b>Target Workers</b>
          <button type="button" onClick={onClose}>
            Fechar
          </button>
        </div>
        <div className="target-body">
          <form className="target-add" onSubmit={add}>
            <input
              type="url"
              required
              placeholder="https://alvo-autorizado.example"
              aria-label="URL do novo alvo"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
            />
            <button type="submit" className="primary" disabled={busy}>
              Adicionar
            </button>
          </form>
          {error ? <div className="login-error" role="alert">{error}</div> : null}
          {!state.active ? (
            <div className="login-error" role="alert">
              Nenhum Target Worker ativo. Cadastre um novo alvo ou selecione um já cadastrado e clique em Ativar para permitir execuções.
            </div>
          ) : null}
          <div className="target-list">
            {state.targets.length ? (
              <>
                <div className={`target-item${state.active ? '' : ' active'}`}>
                  <span>Nenhum</span>
                  {state.active ? (
                    <button type="button" disabled={busy} onClick={() => call('/api/targets/active', { url: '' })}>
                      Ativar
                    </button>
                  ) : (
                    <span className="badge b-closed">ativo</span>
                  )}
                </div>
                {state.targets.map((t) => (
                  <div key={t} className={`target-item${state.active === t ? ' active' : ''}`}>
                    <span title={t}>{t}</span>
                    {state.active === t ? (
                      <span className="badge b-closed">ativo</span>
                    ) : (
                      <button type="button" disabled={busy} onClick={() => call('/api/targets/active', { url: t })}>
                        Ativar
                      </button>
                    )}
                    <button type="button" disabled={busy} title="Remover alvo" onClick={() => call('/api/targets/remove', { url: t })}>
                      Remover
                    </button>
                  </div>
                ))}
              </>
            ) : (
              <div className={`target-item${state.active ? '' : ' active'}`}>
                <span>Nenhum</span>
                <span className="badge b-closed">ativo</span>
              </div>
            )}
          </div>
          <div className="meta">O alvo ativo é global: vale para o dashboard e para os próximos shells/containers `tools`.</div>
        </div>
      </div>
    </div>
  );
}
