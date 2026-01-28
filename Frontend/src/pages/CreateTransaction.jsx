import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { transactionService, userService } from '../services/api';
import { formatCurrency } from '../utils/helpers';

const CreateTransaction = () => {
  const navigate = useNavigate();
  const [accounts, setAccounts] = useState([]);
  const [loadingAccounts, setLoadingAccounts] = useState(true);
  const [formData, setFormData] = useState({
    account_id: '',
    sender_amount: '',
    currency: 'INR',
    recipient_account: '',
    payment_method: '',
    device_info: '',
    transaction_latitude: '',
    transaction_longitude: '',
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [result, setResult] = useState(null);

  useEffect(() => {
    fetchUserAccounts();
  }, []);

  const fetchUserAccounts = async () => {
    try {
      setLoadingAccounts(true);
      const userId = localStorage.getItem('userId');
      
      if (!userId) {
        console.error('User ID not found in localStorage');
        console.log('All localStorage keys:', Object.keys(localStorage));
        setError('User session expired. Please login again.');
        setLoadingAccounts(false);
        return;
      }

      console.log('Fetching accounts for user:', userId);
      const response = await userService.getUserAccounts(userId);
      console.log('Full response:', response);
      console.log('Response data:', response.data);
      console.log('Response data body:', response.data?.body);
      
      // response.data.body IS the accounts array, not an object with accounts property
      const accountsList = response.data?.body || [];
      console.log('Parsed accounts list:', accountsList);
      console.log('Number of accounts:', accountsList.length);
      
      if (accountsList.length === 0) {
        console.warn('No accounts returned from API for userId:', userId);
      }
      
      setAccounts(accountsList);
      
      // Auto-select first account if only one exists
      if (accountsList.length === 1) {
        console.log('Auto-selecting account:', accountsList[0]);
        setFormData(prev => ({
          ...prev,
          account_id: accountsList[0].id,
        }));
      } else if (accountsList.length === 0) {
        setError('No accounts found. Please contact admin to create an account.');
      }
    } catch (err) {
      console.error('Failed to fetch accounts:', err);
      console.error('Error response:', err.response);
      console.error('Error response data:', err.response?.data);
      setError(err.response?.data?.header?.message || err.response?.data?.error || 'Failed to load your accounts. Please try again.');
    } finally {
      setLoadingAccounts(false);
    }
  };

  const generateIdempotencyKey = () => {
    return 'TXN-' + Date.now() + '-' + Math.random().toString(36).substr(2, 9);
  };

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
    setResult(null);
    setLoading(true);

    try {
      const payload = {
        account_id: formData.account_id || undefined,
        sender_amount: Math.round(parseFloat(formData.sender_amount) * 100), // Convert rupees to paise
        currency: formData.currency,
        recipient_account: formData.recipient_account,
        idempotency_key: generateIdempotencyKey(), // Auto-generate internally
        payment_method: formData.payment_method || undefined,
        device_info: formData.device_info,
        transaction_latitude: formData.transaction_latitude ? parseFloat(formData.transaction_latitude) : null,
        transaction_longitude: formData.transaction_longitude ? parseFloat(formData.transaction_longitude) : null,
      };

      const response = await transactionService.createTransaction(payload);
      
      if (response.data.header.status_code === 201) {
        const txnData = response.data.body;
        setResult(txnData);
        
        // Auto-evaluate after creation if transaction ID exists
        if (txnData && txnData.id) {
          setTimeout(async () => {
            try {
              await transactionService.evaluateTransaction(txnData.id);
            } catch (err) {
              console.error('Failed to evaluate transaction:', err);
            }
          }, 1000);
        }
      }
    } catch (err) {
      console.error('Transaction error:', err.response?.data);
      setError(
        err.response?.data?.header?.message || 
        err.response?.data?.message ||
        'Failed to create transaction. Please try again.'
      );
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="container" style={{ marginTop: '40px', maxWidth: '800px' }}>
      <div className="card">
        <div className="card-header">
          Create New Transaction
        </div>
        <div className="card-body">
          {error && (
            <div className="alert alert-error">
              {error}
            </div>
          )}

          {result && result.insufficient_balance && (
            <div className="alert alert-error">
              <div>
                <strong>Insufficient Balance</strong>
                <p style={{ marginTop: '8px', marginBottom: '8px' }}>
                  Your account balance is insufficient for this transaction.
                </p>
                <p style={{ marginBottom: '0' }}>
                  Current Balance: <strong>₹{result.current_balance}</strong><br />
                  Required Amount: <strong>₹{result.required_amount}</strong>
                </p>
                {result.email_notification_sent && (
                  <p style={{ marginTop: '8px', marginBottom: '0', fontSize: '14px' }}>
                    An email notification has been sent to your registered email.
                  </p>
                )}
              </div>
            </div>
          )}

          {result && !result.insufficient_balance && (
            <div className="alert alert-success">
              <div>
                <strong>Transaction Created Successfully!</strong>
                <p style={{ marginTop: '8px', marginBottom: '0' }}>
                  Transaction ID: <strong>{result.id}</strong><br />
                  Status: <span className="badge badge-warning">{result.status}</span>
                </p>
                <div style={{ marginTop: '12px' }}>
                  <button
                    onClick={() => navigate(`/transactions/${result.id}`)}
                    className="btn btn-primary"
                    style={{ marginRight: '8px' }}
                  >
                    View Transaction
                  </button>
                  <button
                    onClick={() => window.location.reload()}
                    className="btn btn-outline"
                  >
                    Create Another
                  </button>
                </div>
              </div>
            </div>
          )}

          <form onSubmit={handleSubmit}>
            <div className="grid grid-2">
              <div className="form-group">
                <label className="form-label">Account *</label>
                <select
                  name="account_id"
                  className="form-control"
                  value={formData.account_id}
                  onChange={handleChange}
                  required
                  disabled={loading || result || loadingAccounts || accounts.length === 0}
                >
                  {loadingAccounts ? (
                    <option value="">Loading accounts...</option>
                  ) : accounts.length === 0 ? (
                    <option value="">No accounts available</option>
                  ) : (
                    <>
                      <option value="">Select Account</option>
                      {accounts.map((account) => (
                        <option key={account.id} value={account.id}>
                          {account.account_no} - {account.account_type} (Balance: ₹{(account.balance / 100).toLocaleString('en-IN')})
                        </option>
                      ))}
                    </>
                  )}
                </select>
              </div>

              <div className="form-group">
                <label className="form-label">Amount (₹) *</label>
                <input
                  type="number"
                  name="sender_amount"
                  className="form-control"
                  placeholder="1000"
                  value={formData.sender_amount}
                  onChange={handleChange}
                  required
                  disabled={loading || result}
                  min="0.01"
                  step="0.01"
                />
                <p className="text-sm text-secondary" style={{ marginTop: '4px' }}>
                  Enter amount in rupees (e.g., 1000 for ₹1,000)
                </p>
              </div>

              <div className="form-group">
                <label className="form-label">Currency *</label>
                <select
                  name="currency"
                  className="form-control"
                  value={formData.currency}
                  onChange={handleChange}
                  required
                  disabled={loading || result}
                >
                  <option value="INR">INR (₹)</option>
                </select>
              </div>

              <div className="form-group">
                <label className="form-label">Recipient Account *</label>
                <input
                  type="text"
                  name="recipient_account"
                  className="form-control"
                  placeholder="Recipient account number"
                  value={formData.recipient_account}
                  onChange={handleChange}
                  required
                  disabled={loading || result}
                />
              </div>

              <div className="form-group">
                <label className="form-label">Payment Method *</label>
                <select
                  name="payment_method"
                  className="form-control"
                  value={formData.payment_method}
                  onChange={handleChange}
                  required
                  disabled={loading || result}
                >
                  <option value="">Select Payment Method</option>
                  <option value="PhonePe">PhonePe</option>
                  <option value="Google Pay">Google Pay</option>
                  <option value="Paytm">Paytm</option>
                  <option value="Internet Banking">Internet Banking</option>
                  <option value="Debit Card">Debit Card</option>
                  <option value="Credit Card">Credit Card</option>
                  <option value="Wallet">Wallet</option>
                  <option value="UPI">UPI</option>
                  <option value="NEFT">NEFT</option>
                  <option value="RTGS">RTGS</option>
                  <option value="IMPS">IMPS</option>
                  <option value="Net Banking">Net Banking</option>
                </select>
              </div>

              <div className="form-group">
                <label className="form-label">Device Info</label>
                <input
                  type="text"
                  name="device_info"
                  className="form-control"
                  placeholder="Device identifier"
                  value={formData.device_info}
                  onChange={handleChange}
                  disabled={loading || result}
                />
              </div>

              <div className="form-group">
                <label className="form-label">Transaction Latitude</label>
                <input
                  type="number"
                  step="any"
                  name="transaction_latitude"
                  className="form-control"
                  placeholder="28.7041"
                  value={formData.transaction_latitude}
                  onChange={handleChange}
                  disabled={loading || result}
                />
              </div>

              <div className="form-group" style={{ gridColumn: '2' }}>
                <label className="form-label">Transaction Longitude</label>
                <input
                  type="number"
                  step="any"
                  name="transaction_longitude"
                  className="form-control"
                  placeholder="77.1025"
                  value={formData.transaction_longitude}
                  onChange={handleChange}
                  disabled={loading || result}
                />
              </div>
            </div>

            {!result && (
              <div className="flex gap-2" style={{ marginTop: '24px' }}>
                <button
                  type="submit"
                  className="btn btn-primary"
                  disabled={loading}
                >
                  {loading ? 'Creating Transaction...' : 'Create Transaction'}
                </button>
                <button
                  type="button"
                  className="btn btn-outline"
                  onClick={() => navigate('/transactions')}
                  disabled={loading}
                >
                  Cancel
                </button>
              </div>
            )}
          </form>
        </div>
      </div>
    </div>
  );
};

export default CreateTransaction;
