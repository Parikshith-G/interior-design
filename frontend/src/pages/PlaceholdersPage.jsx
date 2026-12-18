// Placeholder Only modules per BRD Section 8 & 8.1:
// WEB-003 (Services), WEB-004 (AI Recommendation), WEB-005 (AI Budget Estimator),
// WEB-008 (Customer Testimonials), WEB-009 (Customer Project Portal)
export default function PlaceholdersPage() {
  return (
    <div className="container section" style={{ display: 'grid', gap: '1.75rem' }}>
      <div>
        <span className="badge">Placeholder Only Modules</span>
        <h1 className="section-title">Services &amp; Upcoming Digital Tools</h1>
        <p className="section-sub">
          These sections are UI placeholders for upcoming LuxehomeDesigner capabilities (no business logic implemented in v1.0).
        </p>
      </div>

      {/* WEB-003: Services */}
      <div className="placeholder-box">
        <span className="badge">WEB-003 • Services (Placeholder Only)</span>
        <h2>Our Interior Design Services</h2>
        <div className="grid-3" style={{ marginTop: '1rem' }}>
          {[
            'Complete home interior design',
            'Modular kitchen',
            'Living room and bedroom design',
            'Renovation and remodeling',
            'Space planning and consultation',
          ].map((service) => (
            <div className="card" key={service}>
              <h4>{service}</h4>
              <p style={{ color: 'var(--muted)', fontSize: '0.88rem', marginTop: '0.35rem' }}>
                Service workflow coming soon.
              </p>
            </div>
          ))}
        </div>
      </div>

      {/* WEB-004 & WEB-005 */}
      <div className="grid-2">
        <div className="placeholder-box">
          <span className="badge">WEB-004 • AI Interior Design Recommendation (Placeholder)</span>
          <h3>AI Room Concept &amp; Moodboard</h3>
          <p style={{ color: 'var(--muted)', marginTop: '0.5rem' }}>
            Upload room photographs, select your preferred style, and specify a budget to preview AI-generated moodboards. (Coming in a future release.)
          </p>
        </div>

        <div className="placeholder-box">
          <span className="badge">WEB-005 • AI Budget Estimator (Placeholder)</span>
          <h3>AI Interior Cost Estimator</h3>
          <p style={{ color: 'var(--muted)', marginTop: '0.5rem' }}>
            Enter property size, room types, and material quality to estimate approximate interior design costs. (Coming in a future release.)
          </p>
        </div>
      </div>

      {/* WEB-008 & WEB-009 */}
      <div className="grid-2">
        <div className="placeholder-box">
          <span className="badge">WEB-008 • Customer Testimonials (Placeholder)</span>
          <h3>Google Reviews &amp; Client Stories</h3>
          <p style={{ color: 'var(--muted)', marginTop: '0.5rem' }}>
            Verified Google Reviews integration, project photographs, and homeowner stories will appear here.
          </p>
        </div>

        <div className="placeholder-box">
          <span className="badge">WEB-009 • Customer Project Portal (Placeholder)</span>
          <h3>Client Login &amp; Milestone Tracker</h3>
          <p style={{ color: 'var(--muted)', marginTop: '0.5rem' }}>
            Track project progress, approved designs, payment milestones, and download quotations &amp; invoices.
          </p>
        </div>
      </div>
    </div>
  );
}
