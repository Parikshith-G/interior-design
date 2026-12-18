import { useEffect, useState } from 'react';
import { api } from '../api/client';

// WEB-001: Homepage
export default function HomePage({ onNavigate }) {
  const [featured, setFeatured] = useState([]);

  useEffect(() => {
    api.getPortfolio('All')
      .then((items) => setFeatured(items.filter((i) => i.featured).slice(0, 3)))
      .catch(() => setFeatured([]));
  }, []);

  const servicesOverview = [
    'Complete home interior design',
    'Modular kitchen',
    'Living room and bedroom design',
    'Renovation and remodeling',
    'Space planning and consultation',
  ];

  const testimonialsPreview = [
    { name: 'Aarav M.', quote: 'Thoughtful spatial planning and warm, timeless finishes throughout our home.' },
    { name: 'Priya S.', quote: 'Seamless consultation experience from concept moodboards to material selection.' },
  ];

  return (
    <div className="container">
      <section className="hero">
        <div>
          <span className="badge">WEB-001 • Bespoke Interior Design</span>
          <h1>Spaces Crafted for Modern Luxury Living</h1>
          <p>
            LuxehomeDesigner transforms residences into serene, functional sanctuaries
            through tailored architecture, curated materials, and timeless lighting.
          </p>
          <div className="btn-row">
            <button className="btn btn-primary" onClick={() => onNavigate('consultation')}>
              Book a Consultation
            </button>
            <button className="btn btn-outline" onClick={() => onNavigate('portfolio')}>
              Explore Portfolio
            </button>
            <button className="btn btn-outline" onClick={() => onNavigate('enquiry')}>
              Send an Enquiry
            </button>
          </div>
          <p style={{ marginTop: '1.25rem', fontSize: '0.9rem' }}>
            Call us: <strong>+91 98765 43210</strong> &nbsp;•&nbsp; Email: <strong>hello@luxehomedesigner.example</strong>
          </p>
        </div>
        <img
          className="hero-img"
          src="https://images.unsplash.com/photo-1600210492486-724fe5c67fb0?auto=format&fit=crop&w=1200&q=80"
          alt="LuxehomeDesigner featured living room"
        />
      </section>

      <section className="section">
        <h2 className="section-title">Featured Interior Projects</h2>
        <p className="section-sub">A curated preview of our residential, kitchen, and living spaces.</p>
        <div className="grid-3">
          {featured.map((item, idx) => (
            <div className="card card-media" key={item.id || idx}>
              <img src={item.imageUrl} alt={item.title} />
              <div className="card-body">
                <span className="badge">{item.category}</span>
                <h3>{item.title}</h3>
                <p style={{ color: 'var(--muted)', fontSize: '0.92rem', marginTop: '0.35rem' }}>
                  {item.description}
                </p>
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className="section">
        <div className="grid-2">
          <div className="card">
            <h2 className="section-title">Our Services</h2>
            <p className="section-sub">Overview of available interior design capabilities.</p>
            <ul style={{ paddingLeft: '1.2rem', display: 'grid', gap: '0.5rem' }}>
              {servicesOverview.map((s) => (
                <li key={s}>{s}</li>
              ))}
            </ul>
          </div>
          <div className="card">
            <h2 className="section-title">Client Testimonials</h2>
            <p className="section-sub">Stories from homeowners we have designed for.</p>
            <div style={{ display: 'grid', gap: '1rem' }}>
              {testimonialsPreview.map((t) => (
                <blockquote key={t.name} style={{ borderLeft: '3px solid var(--accent)', paddingLeft: '0.9rem' }}>
                  <p>“{t.quote}”</p>
                  <footer style={{ color: 'var(--muted)', fontSize: '0.85rem', marginTop: '0.25rem' }}>
                    — {t.name}
                  </footer>
                </blockquote>
              ))}
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}
