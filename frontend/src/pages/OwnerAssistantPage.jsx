import { useEffect, useState } from 'react';
import ReactMarkdown from 'react-markdown';
import { api } from '../api/client';

// AI-001, AI-CRM-001, AI-RESEARCH-001: Owner AI Assistant
export default function OwnerAssistantPage() {
  const [subTab, setSubTab] = useState('assistant'); // assistant | crm | research
  const [query, setQuery] = useState('');
  const [assistantRes, setAssistantRes] = useState(null);
  const [listening, setListening] = useState(false);

  // CRM state
  const [leads, setLeads] = useState([]);
  const [followUps, setFollowUps] = useState(null);
  const [satisfaction, setSatisfaction] = useState(null);
  const [draftText, setDraftText] = useState('');

  // Research state
  const [topic, setTopic] = useState('Trend');
  const [researchQuery, setResearchQuery] = useState('');
  const [researchReport, setResearchReport] = useState(null);
  const [savedReports, setSavedReports] = useState([]);

  useEffect(() => {
    if (subTab === 'crm') {
      api.getCRMLeads().then(setLeads).catch(() => setLeads([]));
      api.getFollowUps().then(setFollowUps).catch(() => {});
      api.getSatisfaction().then(setSatisfaction).catch(() => {});
    } else if (subTab === 'research') {
      api.getResearchReports().then(setSavedReports).catch(() => setSavedReports([]));
    }
  }, [subTab]);

  const handleAsk = async (e) => {
    e.preventDefault();
    if (!query.trim()) return;
    try {
      const res = await api.askAssistant(query);
      setAssistantRes(res);
    } catch (err) {
      setAssistantRes({ agent: 'System', answer: err.message });
    }
  };

  const startVoiceInput = () => {
    const SpeechRecognition = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (!SpeechRecognition) {
      alert('Voice input is not supported in this browser. Please use text input.');
      return;
    }
    const recognition = new SpeechRecognition();
    recognition.lang = 'en-IN';
    recognition.onstart = () => setListening(true);
    recognition.onend = () => setListening(false);
    recognition.onresult = (event) => {
      const transcript = event.results[0][0].transcript;
      setQuery(transcript);
    };
    recognition.start();
  };

  const handleDraft = async (leadId, commType) => {
    try {
      const res = await api.draftCRMMessage(leadId, commType);
      setDraftText(res.draft);
    } catch (err) {
      setDraftText(err.message);
    }
  };

  const handleRunResearch = async (e) => {
    e.preventDefault();
    if (!researchQuery.trim()) return;
    try {
      const report = await api.runResearch(topic, researchQuery);
      setResearchReport(report);
      setSavedReports((prev) => [report, ...prev]);
    } catch (err) {
      alert(err.message);
    }
  };

  return (
    <div className="container section">
      <span className="badge">AI-001 • Business Owner AI Workspace</span>
      <h1 className="section-title">Owner AI Assistant</h1>
      <p className="section-sub">
        Manage customer relationships (CRM AI Agent) and run 6-step interior design industry research via text or voice.
      </p>

      <div className="btn-row" style={{ marginBottom: '1.5rem' }}>
        <button
          className={`btn ${subTab === 'assistant' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setSubTab('assistant')}
        >
          Ask AI (Text / Voice)
        </button>
        <button
          className={`btn ${subTab === 'crm' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setSubTab('crm')}
        >
          CRM AI Agent (AI-CRM-001)
        </button>
        <button
          className={`btn ${subTab === 'research' ? 'btn-primary' : 'btn-outline'}`}
          onClick={() => setSubTab('research')}
        >
          Research Assistant (AI-RESEARCH-001)
        </button>
      </div>

      {subTab === 'assistant' && (
        <div className="card">
          <form onSubmit={handleAsk} className="form-grid">
            <div className="form-group">
              <label>Ask your CRM or Research Assistant</label>
              <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap' }}>
                <input
                  style={{ flex: 1, minWidth: '240px' }}
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="e.g., How many pending lead follow-ups do I have? or Compare HDHMR vs Plywood"
                />
                <button type="button" className="btn btn-outline" onClick={startVoiceInput}>
                  {listening ? 'Listening...' : 'Voice'}
                </button>
                <button type="submit" className="btn btn-primary">Ask AI</button>
              </div>
            </div>
          </form>

          {assistantRes && (
            <div className="ai-response-card">
              <span className="badge">{assistantRes.agent}</span>
              <div className="markdown-body" style={{ marginTop: '0.5rem', lineHeight: 1.7 }}>
                <ReactMarkdown>{assistantRes.answer}</ReactMarkdown>
              </div>
              {assistantRes.report?.recommendations?.length > 0 && (
                <div style={{ marginTop: '0.75rem' }}>
                  <strong>Recommendations:</strong>
                  <ul style={{ paddingLeft: '1.2rem' }}>
                    {assistantRes.report.recommendations.map((r, i) => <li key={i}>{r}</li>)}
                  </ul>
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {subTab === 'crm' && (
        <div style={{ display: 'grid', gap: '1.5rem' }}>
          <div className="grid-2">
            <div className="card">
              <h3>Follow-Up Insights (CRM-003)</h3>
              <p style={{ color: 'var(--muted)', marginTop: '0.4rem' }}>
                Pending Follow-ups: <strong>{followUps?.pendingCount ?? 0}</strong> &nbsp;|&nbsp;
                Inactive (&gt;7 days): <strong>{followUps?.inactiveCount ?? 0}</strong>
              </p>
            </div>
            <div className="card">
              <h3>Satisfaction Monitor (CRM-005)</h3>
              <p style={{ color: 'var(--muted)', marginTop: '0.4rem' }}>
                Positive: <strong>{satisfaction?.positive ?? 0}</strong> &nbsp;|&nbsp;
                Neutral: <strong>{satisfaction?.neutral ?? 0}</strong> &nbsp;|&nbsp;
                Complaints: <strong>{satisfaction?.complaints ?? 0}</strong>
              </p>
            </div>
          </div>

          {draftText && (
            <div className="card">
              <h3>AI-Drafted Communication (CRM-006)</h3>
              <pre style={{ whiteSpace: 'pre-wrap', marginTop: '0.5rem', fontFamily: 'inherit' }}>
                {draftText}
              </pre>
            </div>
          )}

          <div className="card">
            <h3>Scored Customer Leads (CRM-001 &amp; CRM-002)</h3>
            {leads.length === 0 ? (
              <p style={{ color: 'var(--muted)', marginTop: '0.5rem' }}>
                No leads captured yet. Submit an enquiry on the Enquire page to see AI lead scoring in action.
              </p>
            ) : (
              <div style={{ display: 'grid', gap: '1rem', marginTop: '1rem' }}>
                {leads.map((lead) => (
                  <div key={lead.id} style={{ border: '1px solid var(--border)', borderRadius: '8px', padding: '1rem' }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', flexWrap: 'wrap', gap: '0.5rem' }}>
                      <div>
                        <strong>{lead.name}</strong> ({lead.source}) — <span className="badge">{lead.category} • Score {lead.AIScore || lead.aiScore}/100</span>
                      </div>
                      <div className="btn-row">
                        <button className="btn btn-outline" onClick={() => handleDraft(lead.id, 'whatsapp')}>Draft WhatsApp</button>
                        <button className="btn btn-outline" onClick={() => handleDraft(lead.id, 'email')}>Draft Email</button>
                      </div>
                    </div>
                    <p style={{ color: 'var(--muted)', fontSize: '0.9rem', marginTop: '0.4rem' }}>
                      {lead.aiSummary}
                    </p>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      )}

      {subTab === 'research' && (
        <div style={{ display: 'grid', gap: '1.5rem' }}>
          <form className="card form-grid" onSubmit={handleRunResearch}>
            <h3>Run 6-Step AI Research Workflow (AI-RESEARCH-WF-001)</h3>
            <div className="grid-2">
              <div className="form-group">
                <label>Research Topic</label>
                <select value={topic} onChange={(e) => setTopic(e.target.value)}>
                  <option value="Trend">Interior Design Trends (RESEARCH-001)</option>
                  <option value="Material">Material Comparison (RESEARCH-002)</option>
                  <option value="Competitor">Competitor Research (RESEARCH-003)</option>
                  <option value="Market">Market &amp; Opportunities (RESEARCH-004)</option>
                </select>
              </div>
              <div className="form-group">
                <label>Research Question</label>
                <input
                  required
                  value={researchQuery}
                  onChange={(e) => setResearchQuery(e.target.value)}
                  placeholder="e.g., Compare HDHMR vs BWP Plywood for Indian kitchens"
                />
              </div>
            </div>
            <button className="btn btn-primary" type="submit">Run Research Workflow</button>
          </form>

          {researchReport && (
            <div className="ai-response-card">
              <span className="badge">{researchReport.topic} Research</span>
              <div className="markdown-body" style={{ marginTop: '0.5rem', lineHeight: 1.7 }}>
                <ReactMarkdown>{researchReport.summary}</ReactMarkdown>
              </div>
              {researchReport.findings?.length > 0 && (
                <>
                  <p style={{ marginTop: '0.75rem' }}><strong>Key Findings:</strong></p>
                  <ul style={{ paddingLeft: '1.2rem' }}>
                    {researchReport.findings.map((f, i) => <li key={i}>{f}</li>)}
                  </ul>
                </>
              )}
              {researchReport.recommendations?.length > 0 && (
                <>
                  <p style={{ marginTop: '0.75rem' }}><strong>Recommendations:</strong></p>
                  <ul style={{ paddingLeft: '1.2rem' }}>
                    {researchReport.recommendations.map((r, i) => <li key={i}>{r}</li>)}
                  </ul>
                </>
              )}
              {researchReport.costInsights && (
                <p style={{ marginTop: '0.75rem', color: 'var(--muted)' }}>
                  <strong>Cost Insights:</strong> {researchReport.costInsights}
                </p>
              )}
            </div>
          )}

          {savedReports.length > 0 && (
            <div className="card">
              <h3>Saved Research Reports</h3>
              <div style={{ display: 'grid', gap: '1rem', marginTop: '0.75rem' }}>
                {savedReports.map((r, i) => (
                  <div className="ai-response-card" style={{ marginTop: 0 }} key={r.id || i}>
                    <span className="badge">{r.topic}</span>
                    <h4 style={{ marginBottom: '0.4rem' }}>{r.query}</h4>
                    <div className="markdown-body" style={{ lineHeight: 1.7 }}>
                      <ReactMarkdown>{r.summary}</ReactMarkdown>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
