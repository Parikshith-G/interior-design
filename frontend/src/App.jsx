import { useState } from 'react';
import Navbar from './components/Navbar';
import Footer from './components/Footer';
import HomePage from './pages/HomePage';
import PortfolioPage from './pages/PortfolioPage';
import PlaceholdersPage from './pages/PlaceholdersPage';
import ConsultationPage from './pages/ConsultationPage';
import EnquiryPage from './pages/EnquiryPage';
import OwnerAssistantPage from './pages/OwnerAssistantPage';
import './styles/global.css';

export default function App() {
  const [activeTab, setActiveTab] = useState('home');

  return (
    <div style={{ minHeight: '100vh', display: 'flex', flexDirection: 'column' }}>
      <Navbar activeTab={activeTab} onNavigate={setActiveTab} />
      <main style={{ flex: 1 }}>
        {activeTab === 'home' && <HomePage onNavigate={setActiveTab} />}
        {activeTab === 'portfolio' && <PortfolioPage />}
        {activeTab === 'services' && <PlaceholdersPage />}
        {activeTab === 'consultation' && <ConsultationPage />}
        {activeTab === 'enquiry' && <EnquiryPage />}
        {activeTab === 'owner' && <OwnerAssistantPage />}
      </main>
      <Footer />
    </div>
  );
}
