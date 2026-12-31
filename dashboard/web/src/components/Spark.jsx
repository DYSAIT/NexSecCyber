export default function Spark({ files }) {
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
