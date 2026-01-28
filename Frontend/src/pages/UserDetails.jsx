import React, { useState, useEffect } from 'react';
import { useParams, Link } from 'react-router-dom';
import { userService, authService } from '../services/api';
import LoadingSpinner from '../components/LoadingSpinner';
import { formatDate, formatCurrency } from '../utils/helpers';

const UserDetails = () => {
  const { userId } = useParams();
  const [user, setUser] = useState(null);
  const [accounts, setAccounts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [depositForm, setDepositForm] = useState({
    account_id: '',
    amount: ''
  });
  const [depositLoading, setDepositLoading] = useState(false);
  const [depositSuccess, setDepositSuccess] = useState(null);
  const [depositError, setDepositError] = useState('');
  const [showDepositForm, setShowDepositForm] = useState(false);
  const isAdmin = authService.isAdmin();

  useEffect(() => {
    fetchUserDetails();
  }, [userId]);

  const fetchUserDetails = async () => {
    try {
      const [userResponse, accountsResponse] = await Promise.all([
        userService.getUser(userId),
        userService.getUserAccounts(userId)
      ]);

      if (userResponse.data.header.status_code === 200) {
        setUser(userResponse.data.body);
      }

      if (accountsResponse.data.header.status_code === 200) {
        setAccounts(accountsResponse.data.body || []);
      }
    } catch (err) {
      setError('Failed to load user details');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleDepositChange = (e) => {
    const { name, value } = e.target;
    setDepositForm(prev => ({ ...prev, [name]: value }));
    setDepositError('');
    setDepositSuccess(null);
  };

  const handleDepositSubmit = async (e) => {
    e.preventDefault();
    setDepositLoading(true);
    setDepositError('');
    setDepositSuccess(null);

    try {
      const amount = parseFloat(depositForm.amount);
      if (isNaN(amount) || amount <= 0) {
        setDepositError('Please enter a valid amount greater than zero');
        setDepositLoading(false);
        return;
      }

      const account = accounts.find(acc => acc.id === depositForm.account_id);
      if (!account) {
        setDepositError('Account not found');
        setDepositLoading(false);
        return;
      }

      const response = await fetch('http://localhost:8080/api/v1/accounts/deposit', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${localStorage.getItem('authToken')}`
        },
        body: JSON.stringify({
          account_number: account.account_no,
          amount: Math.round(amount * 100) // Convert rupees to paise
        })
      });

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.header?.message || 'Failed to deposit funds');
      }

      setDepositSuccess({
        account_number: data.body.account_number,
        previous_balance: data.body.previous_balance,
        deposit_amount: data.body.deposit_amount,
        new_balance: data.body.new_balance
      });

      // Reset form
      setDepositForm({ account_id: '', amount: '' });
      setShowDepositForm(false);

      // Refresh user details
      await fetchUserDetails();

    } catch (err) {
      console.error('Deposit error:', err);
      setDepositError(err.message || 'Failed to deposit funds');
    } finally {
      setDepositLoading(false);
    }
  };

  const formatAmount = (amountInPaise) => {
    return new Intl.NumberFormat('en-IN', {
      style: 'currency',
      currency: 'INR'
    }).format(amountInPaise / 100);
  };

  if (loading) {
    return <LoadingSpinner message="Loading user details..." />;
  }

  if (error || !user) {
    return (
      <div className="container" style={{ marginTop: '40px' }}>
        <div className="alert alert-error">{error || 'User not found'}</div>
        <Link to="/users" className="btn btn-primary">Back to Users</Link>
      </div>
    );
  }

  return (
    <div className="container" style={{ marginTop: '40px' }}>
      <Link to="/users" className="btn btn-outline" style={{ marginBottom: '20px' }}>
        ← Back to Users
      </Link>

      <div className="card">
        <div className="card-header flex-between">
          <span>User Details</span>
          <span className="badge badge-info">{user.role}</span>
        </div>
        <div className="card-body">
          <div className="grid grid-2">
            <div>
              <p className="text-secondary text-sm">User ID</p>
              <p className="text-bold">{user.id}</p>
            </div>
            <div>
              <p className="text-secondary text-sm">Email</p>
              <p className="text-bold">{user.email}</p>
            </div>
            <div>
              <p className="text-secondary text-sm">Name</p>
              <p className="text-bold">{user.name}</p>
            </div>
            <div>
              <p className="text-secondary text-sm">Phone</p>
              <p className="text-bold">{user.phone}</p>
            </div>
            <div>
              <p className="text-secondary text-sm">Created At</p>
              <p className="text-bold">{formatDate(user.created_at)}</p>
            </div>
            {user.device_info && (
              <div>
                <p className="text-secondary text-sm">Device Info</p>
                <p className="text-bold">{user.device_info}</p>
              </div>
            )}
            {user.registration_latitude && (
              <div>
                <p className="text-secondary text-sm">Location</p>
                <p className="text-bold">
                  {user.registration_latitude}, {user.registration_longitude}
                </p>
              </div>
            )}
          </div>
        </div>
      </div>

      {depositSuccess && (
        <div className="card" style={{ marginTop: '24px' }}>
          <div className="card-body">
            <div className="alert alert-success">
              <h4 style={{ margin: '0 0 12px 0', fontSize: '16px', fontWeight: '600' }}>
                Funds Deposited Successfully!
              </h4>
              <div style={{ fontSize: '14px', lineHeight: '1.6' }}>
                <div><strong>Account Number:</strong> {depositSuccess.account_number}</div>
                <div><strong>Previous Balance:</strong> {formatAmount(depositSuccess.previous_balance)}</div>
                <div><strong>Deposit Amount:</strong> {formatAmount(depositSuccess.deposit_amount)}</div>
                <div style={{ 
                  marginTop: '8px', 
                  paddingTop: '8px', 
                  borderTop: '1px solid rgba(255,255,255,0.2)',
                  fontSize: '16px',
                  fontWeight: '600'
                }}>
                  <strong>New Balance:</strong> {formatAmount(depositSuccess.new_balance)}
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      <div className="card" style={{ marginTop: '24px' }}>
        <div className="card-header flex-between">
          <span>User Accounts ({accounts.length})</span>
          {isAdmin && accounts.length > 0 && (
            <button 
              onClick={() => setShowDepositForm(!showDepositForm)}
              className="btn btn-sm btn-primary"
              style={{ fontSize: '13px', padding: '6px 12px' }}
            >
              {showDepositForm ? 'Cancel' : 'Deposit Funds'}
            </button>
          )}
        </div>
        <div className="card-body">
          {showDepositForm && (
            <div style={{ 
              marginBottom: '24px', 
              padding: '20px', 
              backgroundColor: 'var(--bg-secondary)', 
              borderRadius: '8px',
              border: '1px solid var(--border-color)'
            }}>
              <h4 style={{ fontSize: '16px', fontWeight: '600', marginBottom: '16px' }}>
                Deposit Funds
              </h4>
              
              {depositError && (
                <div className="alert alert-danger" style={{ marginBottom: '16px' }}>
                  {depositError}
                </div>
              )}

              <form onSubmit={handleDepositSubmit}>
                <div style={{ marginBottom: '16px' }}>
                  <label style={{ display: 'block', marginBottom: '8px', fontWeight: '500' }}>
                    Select Account *
                  </label>
                  <select
                    name="account_id"
                    value={depositForm.account_id}
                    onChange={handleDepositChange}
                    required
                    disabled={depositLoading}
                    style={{
                      width: '100%',
                      padding: '10px',
                      fontSize: '14px',
                      border: '1px solid var(--border-color)',
                      borderRadius: '6px',
                      backgroundColor: 'var(--bg-primary)',
                      color: 'var(--text-primary)'
                    }}
                  >
                    <option value="">Choose an account</option>
                    {accounts.map(account => (
                      <option key={account.id} value={account.id}>
                        {account.account_no} - Current: {formatAmount(account.balance)}
                      </option>
                    ))}
                  </select>
                </div>

                <div style={{ marginBottom: '16px' }}>
                  <label style={{ display: 'block', marginBottom: '8px', fontWeight: '500' }}>
                    Amount (₹) *
                  </label>
                  <input
                    type="number"
                    name="amount"
                    value={depositForm.amount}
                    onChange={handleDepositChange}
                    placeholder="50000 for ₹50,000"
                    step="0.01"
                    min="0.01"
                    required
                    disabled={depositLoading}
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
                    Enter amount in rupees. Example: 50000 = ₹50,000
                  </small>
                </div>

                <div style={{ display: 'flex', gap: '12px' }}>
                  <button
                    type="submit"
                    disabled={depositLoading}
                    className="btn btn-primary"
                    style={{ flex: 1 }}
                  >
                    {depositLoading ? 'Processing...' : 'Deposit Funds'}
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      setShowDepositForm(false);
                      setDepositForm({ account_id: '', amount: '' });
                      setDepositError('');
                    }}
                    disabled={depositLoading}
                    className="btn btn-secondary"
                  >
                    Cancel
                  </button>
                </div>
              </form>
            </div>
          )}

          {accounts.length === 0 ? (
            <div className="empty-state">

              <p className="empty-state-text">No accounts found</p>
              <p className="empty-state-subtext">This user doesn't have any accounts yet</p>
            </div>
          ) : (
            <div className="table-container">
              <table className="table">
                <thead>
                  <tr>
                    <th>Account Number</th>
                    <th>Balance</th>
                    <th>Currency</th>
                    <th>Created At</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {accounts.map((account) => (
                    <tr key={account.id}>
                      <td className="text-bold">{account.account_no}</td>
                      <td className="text-success text-bold">
                        {formatCurrency(account.balance)}
                      </td>
                      <td>{account.currency}</td>
                      <td>{formatDate(account.created_at)}</td>
                      <td>
                        <Link 
                          to={`/accounts/${account.id}`}
                          className="btn btn-primary"
                          style={{ padding: '6px 12px', fontSize: '12px' }}
                        >
                          View
                        </Link>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default UserDetails;
