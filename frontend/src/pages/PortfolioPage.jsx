import { useEffect, useState } from 'react';
import { api } from '../api/client';

const CATEGORIES = ['All', 'Residential', 'Kitchen', 'Bedroom', 'Living Room', 'Before & After'];

// WEB-002: Portfolio / Project Gallery (excludes project budget and completion details per BRD)
export default function PortfolioPage() {
  const [category, setCategory] = useState('All');
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    setLoading(true);
    api.getPortfolio(category)
      .then(setItems)
      .catch(() => setItems([]))
      .finally(() => setLoading(false));
  }, [category]);

  return (
    <div className="container section">
      <span className="badge">WEB-002 • Project Gallery</span>
      <h1 className="section-title">Interior Design Portfolio</h1>
      <p className="section-sub">
        Explore our AI-curated interior design concepts across residential, kitchen, bedroom, living room, and before-and-after transformations.
      </p>

      <div className="btn-row" style={{ marginBottom: '1.75rem' }}>
        {CATEGORIES.map((cat) => (
          <button
            key={cat}
            className={`btn ${category === cat ? 'btn-primary' : 'btn-outline'}`}
            onClick={() => setCategory(cat)}
          >
            {cat}
          </button>
        ))}
      </div>

      {loading ? (
        <p>Loading portfolio...</p>
      ) : (
        <div className="grid-3">
          {items.map((item, idx) => (
            <div className="card card-media" key={item.id || idx}>
              {item.beforeUrl && item.afterUrl ? (
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '2px' }}>
                  <img src={item.beforeUrl} alt={`${item.title} Before`} style={{ height: '180px' }} />
                  <img src={item.afterUrl} alt={`${item.title} After`} style={{ height: '180px' }} />
                </div>
              ) : (
                <img src={item.imageUrl} alt={item.title} />
              )}
              <div className="card-body">
                <span className="badge">{item.category} • {item.style}</span>
                <h3>{item.title}</h3>
                <p style={{ color: 'var(--muted)', fontSize: '0.92rem', marginTop: '0.35rem' }}>
                  {item.description}
                </p>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
