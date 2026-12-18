export default function Navbar({ activeTab, onNavigate }) {
  const links = [
    { id: 'home', label: 'Home' },
    { id: 'portfolio', label: 'Portfolio' },
    { id: 'services', label: 'Services & Tools' },
    { id: 'consultation', label: 'Book Consultation' },
    { id: 'enquiry', label: 'Enquire' },
  ];

  return (
    <header className="navbar">
      <div className="container nav-inner">
        <div className="brand" onClick={() => onNavigate('home')}>
          Luxehome<span>Designer</span>
        </div>
        <nav className="nav-links" aria-label="Main navigation">
          {links.map((l) => (
            <button
              key={l.id}
              className={`nav-btn ${activeTab === l.id ? 'active' : ''}`}
              onClick={() => onNavigate(l.id)}
            >
              {l.label}
            </button>
          ))}
          <button
            className={`nav-btn owner-pill ${activeTab === 'owner' ? 'active' : ''}`}
            onClick={() => onNavigate('owner')}
          >
            Owner AI Assistant
          </button>
        </nav>
      </div>
    </header>
  );
}
