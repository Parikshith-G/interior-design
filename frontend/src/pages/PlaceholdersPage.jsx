import { useEffect, useState } from 'react';
import ReactMarkdown from 'react-markdown';
import { api } from '../api/client';

// Implemented modules: WEB-003 (Services), WEB-004 (AI Design Recommendation),
// WEB-005 (AI Budget Estimator), WEB-008 (Testimonials), WEB-009 (Customer Project Portal)
export default function PlaceholdersPage() {
  // WEB-004 state
  const [recForm, setRecForm] = useState({ roomType: 'Living Room', style: 'Warm Minimalist', budget: '₹10 Lakhs - ₹15 Lakhs', notes: '' });
  const [recResult, setRecResult] = useState(null);
  const [recLoading, setRecLoading] = useState(false);

  // WEB-005 state
  const [estForm, setEstForm] = useState({ sqFt: 1200, rooms: ['Living Room', 'Kitchen', 'Bedroom'], quality: 'Premium' });
  const [estResult, setEstResult] = useState(null);

  // WEB-008 state
  const [testimonials, setTestimonials] = useState([]);

  // WEB-009 state
  const [projectCode, setProjectCode] = useState('LHD-2026-01');
  const [portalData, setPortalData] = useState(null);

  useEffect(() => {
    api.getTestimonials().then(setTestimonials).catch(() => setTestimonials([]));
    api.getPortalProject('LHD-2026-01').then(setPortalData).catch(() => {});
  }, []);

  const handleRecommend = async (e) => {
    e.preventDefault();
    setRecLoading(true);
    try {
      const res = await api.recommendDesign(recForm);
      setRecResult(res);
    } finally {
      setRecLoading(false);
    }
  };

  const handleEstimate = async (e) => {
    e.preventDefault();
    const res = await api.estimateBudget({ ...estForm, sqFt: Number(estForm.sqFt) });
    setEstResult(res);
  };

  const handlePortalLookup = async (e) => {
    e.preventDefault();
    const res = await api.getPortalProject(projectCode);
    setPortalData(res);
  };

  const services = [
    { title: 'Complete home interior design', desc: 'End-to-end spatial planning, 3D concepts, carpentry, lighting, and turnkey handover.' },
    { title: 'Modular kitchen', desc: 'Ergonomic layouts with BWP plywood/HDHMR carcasses, quartz counters, and soft-close hardware.' },
    { title: 'Living room and bedroom design', desc: 'Bespoke wardrobes, fluted wall panels, cove lighting, and curated furniture.' },
    { title: 'Renovation and remodeling', desc: 'Structural reconfiguration, flooring upgrades, and modernizing existing residences.' },
    { title: 'Space planning and consultation', desc: 'Expert layout optimization, material selection, and lighting plans.' },
  ];

  return (
    <div className="container section" style={{ display: 'grid', gap: '2rem' }}>
      <div>
        <span className="badge">Services &amp; Interactive Digital Tools</span>
        <h1 className="section-title">Services, AI Tools &amp; Client Portal</h1>
        <p className="section-sub">
          Explore our interior design services, generate AI room concepts, estimate budgets, and track project milestones.
        </p>
      </div>

      {/* WEB-003: Services */}
      <div className="card">
        <span className="badge">Services</span>
        <h2>Our Interior Design Services</h2>
        <div className="grid-3" style={{ marginTop: '1rem' }}>
          {services.map((s) => (
            <div className="card" key={s.title}>
              <h4>{s.title}</h4>
              <p style={{ color: 'var(--muted)', fontSize: '0.9rem', marginTop: '0.4rem' }}>{s.desc}</p>
            </div>
          ))}
        </div>
      </div>

      {/* WEB-004 & WEB-005 */}
      <div className="grid-2">
        <form className="card form-grid" onSubmit={handleRecommend}>
          <span className="badge">AI Design Recommendation</span>
          <h3>AI Room Concept &amp; Moodboard</h3>
          <div className="form-group">
            <label>Room Type</label>
            <select value={recForm.roomType} onChange={(e) => setRecForm({ ...recForm, roomType: e.target.value })}>
              <option>Living Room</option>
              <option>Master Bedroom</option>
              <option>Modular Kitchen</option>
              <option>Home Office</option>
            </select>
          </div>
          <div className="form-group">
            <label>Preferred Style</label>
            <select value={recForm.style} onChange={(e) => setRecForm({ ...recForm, style: e.target.value })}>
              <option>Warm Minimalist</option>
              <option>Contemporary Luxury</option>
              <option>Modern Classic</option>
              <option>Transitional</option>
            </select>
          </div>
          <div className="form-group">
            <label>Target Budget (INR)</label>
            <input
              value={recForm.budget}
              onChange={(e) => setRecForm({ ...recForm, budget: e.target.value })}
              placeholder="e.g., ₹10 Lakhs - ₹15 Lakhs or ₹50,000"
            />
          </div>
          <button className="btn btn-primary" type="submit" disabled={recLoading}>
            {recLoading ? 'Generating...' : 'Generate AI Concept'}
          </button>
          {recResult && (
            <div className="ai-response-card">
              {recResult.imageUrl ? (
                <img
                  src={recResult.imageUrl}
                  alt="AI Generated Room Concept"
                  style={{ width: '100%', borderRadius: '8px', marginBottom: '0.85rem', maxHeight: '320px', objectFit: 'cover' }}
                />
              ) : recResult.imageNotice ? (
                <p style={{ color: 'var(--muted)', fontStyle: 'italic', marginBottom: '0.65rem' }}>
                  {recResult.imageNotice}
                </p>
              ) : null}
              <div className="markdown-body">
                <ReactMarkdown>{recResult.concept}</ReactMarkdown>
              </div>
              <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap', marginTop: '0.5rem' }}>
                {recResult.palette?.map((p) => <span className="badge" key={p}>{p}</span>)}
              </div>
            </div>
          )}
        </form>

        <form className="card form-grid" onSubmit={handleEstimate}>
          <span className="badge">AI Budget Estimator</span>
          <h3>AI Interior Cost Estimator</h3>
          <div className="form-group">
            <label>Property Size (Sq. Ft.)</label>
            <input type="number" min={200} value={estForm.sqFt} onChange={(e) => setEstForm({ ...estForm, sqFt: e.target.value })} />
          </div>
          <div className="form-group">
            <label>Material Quality</label>
            <select value={estForm.quality} onChange={(e) => setEstForm({ ...estForm, quality: e.target.value })}>
              <option value="Standard">Standard</option>
              <option value="Premium">Premium</option>
              <option value="Luxury">Luxury</option>
            </select>
          </div>
          <button className="btn btn-primary" type="submit">Calculate Estimate</button>
          {estResult && (
            <div className="alert-success" style={{ textAlign: 'left' }}>
              <strong>Estimated Cost: ₹{Math.round(estResult.estimatedCost).toLocaleString('en-IN')}</strong>
              <p style={{ fontSize: '0.88rem', marginTop: '0.35rem' }}>
                Rate: ₹{estResult.ratePerSqFt}/sq.ft ({estResult.quality})
              </p>
              <ul style={{ paddingLeft: '1.2rem', marginTop: '0.4rem', fontSize: '0.88rem' }}>
                {Object.entries(estResult.breakdown || {}).map(([k, v]) => (
                  <li key={k}>{k}: ₹{Math.round(v).toLocaleString('en-IN')}</li>
                ))}
              </ul>
            </div>
          )}
        </form>
      </div>

      {/* WEB-008: Testimonials */}
      <div className="card">
        <span className="badge">Customer Testimonials</span>
        <h3>Client Reviews &amp; Stories</h3>
        <div className="grid-3" style={{ marginTop: '1rem' }}>
          {testimonials.map((t) => (
            <div className="card" key={t.name}>
              <p>“{t.quote}”</p>
              <p style={{ marginTop: '0.6rem', fontWeight: 600 }}>{t.name}</p>
              <p style={{ color: 'var(--muted)', fontSize: '0.85rem' }}>{t.project}</p>
            </div>
          ))}
        </div>
      </div>

      {/* WEB-009: Customer Project Portal */}
      <div className="card">
        <span className="badge">Customer Project Portal</span>
        <h3>Track Project Progress &amp; Milestones</h3>
        <form onSubmit={handlePortalLookup} style={{ display: 'flex', gap: '0.5rem', marginTop: '0.75rem', flexWrap: 'wrap' }}>
          <input
            style={{ padding: '0.6rem 0.85rem', border: '1px solid var(--border)', borderRadius: '8px', color: 'var(--ink)', background: '#fff' }}
            value={projectCode}
            onChange={(e) => setProjectCode(e.target.value)}
            placeholder="Project Code (e.g. LHD-2026-01)"
          />
          <button className="btn btn-primary" type="submit">View Project</button>
        </form>
        {portalData && (
          <div style={{ marginTop: '1rem' }}>
            <p><strong>{portalData.clientName}</strong> ({portalData.projectCode}) — {portalData.status} ({portalData.progressPct}%)</p>
            <div className="grid-2" style={{ marginTop: '0.75rem' }}>
              <div>
                <strong>Payment &amp; Design Milestones</strong>
                <ul style={{ paddingLeft: '1.2rem', marginTop: '0.35rem' }}>
                  {portalData.milestones?.map((m, i) => (
                    <li key={i}>{m.title} — <strong>{m.status}</strong> ({m.payment})</li>
                  ))}
                </ul>
              </div>
              <div>
                <strong>Upcoming Activities</strong>
                <ul style={{ paddingLeft: '1.2rem', marginTop: '0.35rem' }}>
                  {portalData.activities?.map((a, i) => <li key={i}>{a}</li>)}
                </ul>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
