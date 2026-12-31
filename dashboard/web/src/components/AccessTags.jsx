import { accessTags } from '../utils.js';

export default function AccessTags({ description, compact }) {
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
