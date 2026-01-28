import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { accountRequestService } from '../services/api';

const CreateAccountRequest = () => {
  const navigate = useNavigate();
  const [formData, setFormData] = useState({
    account_type: 'SAVINGS',
    initial_balance: '',
    currency: 'INR',
    reason: '',
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
    setError('');
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    setLoading(true);

    try {
      // Auto-generate account number as ACC-{unix_timestamp}
      const accountNo = `ACC${Date.now()}`;
      
      const payload = {
        account_no: accountNo,
        account_type: formData.account_type,
        initial_balance: Math.round(parseFloat(formData.initial_balance) * 100), // Convert rupees to paise
        currency: formData.currency,
      };

      const response = await accountRequestService.createRequest(payload);
      
      if (response.status === 201) {
        setSuccess('Account request submitted successfully! Waiting for admin approval.');
        setTimeout(() => {
          navigate('/account-requests');
        }, 2000);
      }
    } catch (err) {
      setError(
        err.response?.data?.header?.message || 
        err.response?.data?.message || 
        'Failed to submit request. Please try again.'
      );
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="container" style={{ marginTop: '40px', maxWidth: '800px' }}>
      <div className="card">
        <div className="card-header">
          Create Account Request
        </div>
        <div className="card-body">
          {error && (
            <div className="alert alert-error">
              {error}
            </div>
          )}

          {success && (
            <div className="alert alert-success">
              {success}
            </div>
          )}



          <form onSubmit={handleSubmit}>
            <div className="grid grid-2">
              <div className="form-group">
                <label className="form-label">Account Type *</label>
                <select
                  name="account_type"
                  className="form-control"
                  value={formData.account_type}
                  onChange={handleChange}
                  required
                  disabled={loading}
                >
                  <option value="SAVINGS">Savings Account</option>
                  <option value="CURRENT">Current Account</option>
                  <option value="SALARY">Salary Account</option>
                </select>
              </div>

              <div className="form-group">
                <label className="form-label">Currency *</label>
                <select
                  name="currency"
                  className="form-control"
                  value={formData.currency}
                  onChange={handleChange}
                  required
                  disabled={loading}
                >
                  <option value="INR">INR (₹)</option>
                </select>
              </div>



              <div className="form-group" style={{ gridColumn: '1 / -1' }}>
                <label className="form-label">Initial Balance (₹) *</label>
                <input
                  type="number"
                  name="initial_balance"
                  className="form-control"
                  placeholder="Enter initial deposit amount"
                  value={formData.initial_balance}
                  onChange={handleChange}
                  required
                  disabled={loading}
                  min="1000"
                  step="0.01"
                />
                <p className="text-sm text-secondary" style={{ marginTop: '4px' }}>
                  Minimum initial balance: ₹1,000. Enter amount in rupees (e.g., 5000 for ₹5,000)
                </p>
              </div>

              <div className="form-group" style={{ gridColumn: '1 / -1' }}>
                <label className="form-label">Reason for Request</label>
                <textarea
                  name="reason"
                  className="form-control"
                  placeholder="Why do you need this account? (Optional)"
                  value={formData.reason}
                  onChange={handleChange}
                  disabled={loading}
                  rows="4"
                />
              </div>
            </div>

            <div className="flex gap-2" style={{ marginTop: '24px' }}>
              <button
                type="submit"
                className="btn btn-primary"
                disabled={loading}
              >
                {loading ? 'Submitting Request...' : 'Submit Request'}
              </button>
              <button
                type="button"
                className="btn btn-outline"
                onClick={() => navigate('/account-requests')}
                disabled={loading}
              >
                Cancel
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
};

export default CreateAccountRequest;
