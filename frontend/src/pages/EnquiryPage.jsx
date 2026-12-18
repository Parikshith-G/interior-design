import { useState } from 'react';
import { api } from '../api/client';

// WEB-007: Customer Enquiry Management
export default function EnquiryPage() {
  const [form, setForm] = useState({
    name: '',
    email: '',
    phone: '',
    propertyType: '3BHK Apartment',
    preferredStyle: 'Warm Minimalist',
    estimatedBudget: '',
    message: '',
    source: 'Website',
  });
  const [result, setResult] = useState('');
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setResult('');
    setSubmitting(true);
    try {
      const payload = {
        ...form,
        estimatedBudget: Number(form.estimatedBudget) || 0,
      };
      const res = await api.submitEnquiry(payload);
      setResult(res.message);
    } catch (err) {
      setError(err.message);
    } finally {
      setSubmitting(false);
    }
  };

  const whatsappText = encodeURIComponent(
    'Hi LuxehomeDesigner! I would like to enquire about interior design services.'
  );

  return (
    <div className="container section" style={{ maxWidth: '760px' }}>
      <span className="badge">WEB-007 • Customer Enquiry &amp; Lead Capture</span>
      <h1 className="section-title">Enquire About Your Project</h1>
      <p className="section-sub">
        Submit your requirements below for an immediate acknowledgement, or connect with us directly on WhatsApp.
      </p>

      <div className="btn-row" style={{ marginBottom: '1.5rem' }}>
        <a
          className="btn btn-whatsapp"
          href={`https://wa.me/919876543210?text=${whatsappText}`}
          target="_blank"
          rel="noreferrer"
        >
          Chat on WhatsApp
        </a>
      </div>

      <form className="card form-grid" onSubmit={handleSubmit}>
        <div className="grid-2">
          <div className="form-group">
            <label>Your Name *</label>
            <input
              required
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              placeholder="e.g., Rohan Verma"
            />
          </div>
          <div className="form-group">
            <label>Phone Number *</label>
            <input
              required
              value={form.phone}
              onChange={(e) => setForm({ ...form, phone: e.target.value })}
              placeholder="+91 98765 43210"
            />
          </div>
        </div>

        <div className="grid-2">
          <div className="form-group">
            <label>Email Address</label>
            <input
              type="email"
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              placeholder="you@example.com"
            />
          </div>
          <div className="form-group">
            <label>Property Type</label>
            <select
              value={form.propertyType}
              onChange={(e) => setForm({ ...form, propertyType: e.target.value })}
            >
              <option>2BHK Apartment</option>
              <option>3BHK Apartment</option>
              <option>Villa / Independent Home</option>
              <option>Modular Kitchen Only</option>
              <option>Commercial / Office</option>
            </select>
          </div>
        </div>

        <div className="grid-2">
          <div className="form-group">
            <label>Preferred Style</label>
            <select
              value={form.preferredStyle}
              onChange={(e) => setForm({ ...form, preferredStyle: e.target.value })}
            >
              <option>Warm Minimalist</option>
              <option>Contemporary Luxury</option>
              <option>Modern Classic</option>
              <option>Transitional</option>
            </select>
          </div>
          <div className="form-group">
            <label>Approximate Budget (INR)</label>
            <input
              type="number"
              value={form.estimatedBudget}
              onChange={(e) => setForm({ ...form, estimatedBudget: e.target.value })}
              placeholder="e.g., 1500000"
            />
          </div>
        </div>

        <div className="form-group">
          <label>Project Details</label>
          <textarea
            rows={3}
            value={form.message}
            onChange={(e) => setForm({ ...form, message: e.target.value })}
            placeholder="Share your timeline, rooms, or specific requirements..."
          />
        </div>

        <button className="btn btn-primary" type="submit" disabled={submitting}>
          {submitting ? 'Submitting...' : 'Submit Enquiry'}
        </button>

        {result && <div className="alert-success">{result}</div>}
        {error && <div className="alert-error">{error}</div>}
      </form>
    </div>
  );
}
