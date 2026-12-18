import { useState } from 'react';
import { api } from '../api/client';

// WEB-006: Book a Consultation
export default function ConsultationPage() {
  const [form, setForm] = useState({
    customerName: '',
    email: '',
    phone: '',
    date: '',
    timeSlot: '11:00 AM',
    consultationType: 'Online',
    notes: '',
  });
  const [confirmation, setConfirmation] = useState(null);
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setConfirmation(null);
    setSubmitting(true);
    try {
      const res = await api.bookConsultation(form);
      setConfirmation(res);
    } catch (err) {
      setError(err.message);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="container section" style={{ maxWidth: '760px' }}>
      <span className="badge">WEB-006 • Online Appointment Booking</span>
      <h1 className="section-title">Book a Design Consultation</h1>
      <p className="section-sub">
        Schedule an Online or Physical consultation with our interior design team. Automatic confirmation and appointment reminders are included.
      </p>

      <form className="card form-grid" onSubmit={handleSubmit}>
        <div className="grid-2">
          <div className="form-group">
            <label>Full Name *</label>
            <input
              required
              value={form.customerName}
              onChange={(e) => setForm({ ...form, customerName: e.target.value })}
              placeholder="e.g., Ananya Sharma"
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

        <div className="form-group">
          <label>Email Address</label>
          <input
            type="email"
            value={form.email}
            onChange={(e) => setForm({ ...form, email: e.target.value })}
            placeholder="you@example.com"
          />
        </div>

        <div className="grid-3">
          <div className="form-group">
            <label>Preferred Date *</label>
            <input
              type="date"
              required
              value={form.date}
              onChange={(e) => setForm({ ...form, date: e.target.value })}
            />
          </div>
          <div className="form-group">
            <label>Preferred Time *</label>
            <select
              value={form.timeSlot}
              onChange={(e) => setForm({ ...form, timeSlot: e.target.value })}
            >
              <option>10:00 AM</option>
              <option>11:00 AM</option>
              <option>02:00 PM</option>
              <option>04:30 PM</option>
              <option>06:00 PM</option>
            </select>
          </div>
          <div className="form-group">
            <label>Consultation Type *</label>
            <select
              value={form.consultationType}
              onChange={(e) => setForm({ ...form, consultationType: e.target.value })}
            >
              <option value="Online">Online Consultation</option>
              <option value="Physical">Physical Consultation</option>
            </select>
          </div>
        </div>

        <div className="form-group">
          <label>Project Notes</label>
          <textarea
            rows={3}
            value={form.notes}
            onChange={(e) => setForm({ ...form, notes: e.target.value })}
            placeholder="Tell us about your home, rooms, or style preferences..."
          />
        </div>

        <button className="btn btn-primary" type="submit" disabled={submitting}>
          {submitting ? 'Booking...' : 'Confirm Consultation'}
        </button>

        {confirmation && (
          <div className="alert-success">
            <strong>{confirmation.message}</strong>
            <p style={{ marginTop: '0.35rem' }}>
              Confirmation Code: <strong>{confirmation.consultation?.confirmationCode}</strong> &nbsp;|&nbsp;
              {confirmation.consultation?.date} at {confirmation.consultation?.timeSlot} ({confirmation.consultation?.consultationType})
            </p>
          </div>
        )}
        {error && <div className="alert-error">{error}</div>}
      </form>
    </div>
  );
}
