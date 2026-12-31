import { accessTags } from '../utils.js';
import AccessTags from './AccessTags.jsx';

export default function FindingDescription({ description }) {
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
