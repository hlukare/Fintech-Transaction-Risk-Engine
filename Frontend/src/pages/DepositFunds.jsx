import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { authService } from '../services/api';
import '../pages/Auth.css';

const DepositFunds = () => {
  const navigate = useNavigate();
  const [formData, setFormData] = useState({
    account_number: '',
    amount: ''
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState(null);

  // Verify admin access
  React.useEffect(() => {
    if (!authService.isAdmin()) {
      navigate('/dashboard');
    }
  }, [navigate]);

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value
    }));
    setError('');
    setSuccess(null);
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoading(true);
    setError('');
    setSuccess(null);

    try {
      // Validate inputs
      if (!formData.account_number.trim()) {
        setError('Account number is required');
        setLoading(false);
        return;
      }

      const amount = parseFloat(formData.amount);
      if (isNaN(amount) || amount <= 0) {
        setError('Please enter a valid amount greater than zero');
        setLoading(false);
        return;
      }

      // Backend stores amounts in paise, so multiply by 100
      const depositData = {
        account_number: formData.account_number.trim(),
        amount: Math.round(amount * 100) // Convert rupees to paise
      };

      const response = await fetch('http://localhost:8080/api/v1/accounts/deposit', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('authToken')}`
        },
        body: JSON.stringify(depositData)
      });

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.header?.message || 'Failed to deposit funds');
      }

      setSuccess({
        account_number: data.body.account_number,
        previous_balance: data.body.previous_balance,
        deposit_amount: data.body.deposit_amount,
        new_balance: data.body.new_balance
      });

      // Reset form
      setFormData({
        account_number: '',
        amount: ''
      });

    } catch (err) {
      console.error('Deposit error:', err);
      setError(err.message || 'Failed to deposit funds');
    } finally {
      setLoading(false);
    }
  };

  const formatAmount = (amountInPaise) => {
    return new Intl.NumberFormat('en-IN', {
      style: 'currency',
      currency: 'INR'
    }).format(amountInPaise / 100);
  };

  return (
    <div className="container" style={{ marginTop: '40px' }}>
      <div style={{ maxWidth: '600px', margin: '0 auto' }}>
        <div className="card">
          <div className="card-header">
            <h2 style={{ margin: 0, fontSize: '20px', fontWeight: '600' }}>
              Deposit Funds (Admin Only)
            </h2>
          </div>
          <div className="card-body">
            {error && (
              <div className="alert alert-danger" style={{ marginBottom: '20px' }}>
                {error}
              </div>
            )}

            {success && (
              <div className="alert alert-success" style={{ marginBottom: '20px' }}>
                <h4 style={{ margin: '0 0 12px 0', fontSize: '16px', fontWeight: '600' }}>
                  Funds Deposited Successfully!
                </h4>
                <div style={{ fontSize: '14px', lineHeight: '1.6' }}>
                  <div><strong>Account Number:</strong> {success.account_number}</div>
                  <div><strong>Previous Balance:</strong> {formatAmount(success.previous_balance)}</div>
                  <div><strong>Deposit Amount:</strong> {formatAmount(success.deposit_amount)}</div>
                  <div style={{ 
                    marginTop: '8px', 
                    paddingTop: '8px', 
                    borderTop: '1px solid rgba(255,255,255,0.2)',
                    fontSize: '16px',
                    fontWeight: '600'
                  }}>
                    <strong>New Balance:</strong> {formatAmount(success.new_balance)}
                  </div>
                </div>
              </div>
            )}

            <form onSubmit={handleSubmit}>
              <div className="form-group">
                <label htmlFor="account_number">Account Number *</label>
                <input
                  type="text"
                  id="account_number"
                  name="account_number"
                  value={formData.account_number}
                  onChange={handleChange}
                  placeholder="ACC-1234567890"
                  required
                  disabled={loading}
                  style={{
                    width: '100%',
                    padding: '10px',
                    fontSize: '14px',
                    border: '1px solid var(--border-color)',
                    borderRadius: '6px',
                    backgroundColor: 'var(--bg-primary)',
                    color: 'var(--text-primary)'
                  }}
                />
                <small style={{ color: 'var(--text-secondary)', fontSize: '12px', marginTop: '4px', display: 'block' }}>
                  Enter the account number to deposit funds into
                </small>
              </div>

              <div className="form-group">
                <label htmlFor="amount">Amount (₹) *</label>
                <input
                  type="number"
                  id="amount"
                  name="amount"
                  value={formData.amount}
                  onChange={handleChange}
                  placeholder="50000"
                  step="0.01"
                  min="0.01"
                  required
                  disabled={loading}
                  style={{
                    width: '100%',
                    padding: '10px',
                    fontSize: '14px',
                    border: '1px solid var(--border-color)',
                    borderRadius: '6px',
                    backgroundColor: 'var(--bg-primary)',
                    color: 'var(--text-primary)'
                  }}
                />
                <small style={{ color: 'var(--text-secondary)', fontSize: '12px', marginTop: '4px', display: 'block' }}>
                  Enter amount in rupees (e.g., 50000 for ₹50,000)
                </small>
              </div>

              <div style={{ display: 'flex', gap: '12px', marginTop: '24px' }}>
                <button
                  type="submit"
                  disabled={loading}
                  className="btn btn-primary"
                  style={{ flex: 1 }}
                >
                  {loading ? 'Processing...' : 'Deposit Funds'}
                </button>
                <button
                  type="button"
                  onClick={() => navigate('/dashboard')}
                  disabled={loading}
                  className="btn btn-secondary"
                  style={{ flex: 1 }}
                >
                  Cancel
                </button>
              </div>
            </form>
          </div>
        </div>

        <div className="card" style={{ marginTop: '20px' }}>
          <div className="card-body">
            <h4 style={{ fontSize: '14px', fontWeight: '600', marginBottom: '12px' }}>
              Important Notes:
            </h4>
            <ul style={{ 
              fontSize: '13px', 
              color: 'var(--text-secondary)', 
              paddingLeft: '20px',
              margin: 0,
              lineHeight: '1.8'
            }}>
              <li>This feature is only available to admin users</li>
              <li>Funds will be credited immediately to the account</li>
              <li>Enter the exact account number (e.g., ACC-1234567890)</li>
              <li>Amount should be in INR (Indian Rupees)</li>
              <li>All deposits are logged for audit purposes</li>
            </ul>
          </div>
        </div>
      </div>
    </div>
  );
};

export default DepositFunds;
