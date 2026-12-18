const API_BASE = import.meta.env.VITE_API_URL || (import.meta.env.DEV ? 'http://localhost:8080/api' : '/api');

async function request(path, options = {}) {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json', ...(options.headers || {}) },
    ...options,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Request failed (${res.status})`);
  }
  return data;
}

export const api = {
  getPortfolio: (category = 'All') =>
    request(`/portfolio?category=${encodeURIComponent(category)}`),
  submitEnquiry: (payload) =>
    request('/enquiries', { method: 'POST', body: JSON.stringify(payload) }),
  bookConsultation: (payload) =>
    request('/consultations', { method: 'POST', body: JSON.stringify(payload) }),
  getConsultations: () => request('/consultations'),
  getCRMLeads: () => request('/crm/leads'),
  updateCRMLead: (id, payload) =>
    request(`/crm/leads/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
  getFollowUps: () => request('/crm/followups'),
  getSatisfaction: () => request('/crm/satisfaction'),
  draftCRMMessage: (leadId, commType) =>
    request('/crm/draft', { method: 'POST', body: JSON.stringify({ leadId, commType }) }),
  runResearch: (topic, query) =>
    request('/research/run', { method: 'POST', body: JSON.stringify({ topic, query }) }),
  getResearchReports: () => request('/research/reports'),
  askAssistant: (query) =>
    request('/assistant/query', { method: 'POST', body: JSON.stringify({ query }) }),
  recommendDesign: (payload) =>
    request('/tools/recommend', { method: 'POST', body: JSON.stringify(payload) }),
  estimateBudget: (payload) =>
    request('/tools/estimate', { method: 'POST', body: JSON.stringify(payload) }),
  getTestimonials: () => request('/testimonials'),
  getPortalProject: (code) =>
    request(`/portal/project?code=${encodeURIComponent(code)}`),
};
