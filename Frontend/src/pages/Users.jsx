import React, { useState, useEffect } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import LoadingSpinner from '../components/LoadingSpinner';

const Users = () => {
  const navigate = useNavigate();
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchUsers();
  }, []);

  const fetchUsers = async () => {
    try {
      setLoading(true);
      const response = await fetch('http://localhost:8080/api/v1/users', {
        headers: {
          'Authorization': `Bearer ${localStorage.getItem('authToken')}`
        }
      });

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.header?.message || 'Failed to fetch users');
      }

      setUsers(data.body.users || []);
      setError('');
    } catch (err) {
      console.error('Failed to fetch users:', err);
      setError(err.message || 'Failed to load users');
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

  const formatDate = (timestamp) => {
    return new Date(timestamp * 1000).toLocaleDateString('en-IN', {
      day: '2-digit',
      month: 'short',
      year: 'numeric'
    });
  };

  if (loading) {
    return <LoadingSpinner />;
  }

  return (
    <div className="container" style={{ marginTop: '40px' }}>
      <div className="flex-between" style={{ marginBottom: '24px' }}>
        <h1 style={{ fontSize: '28px', fontWeight: '700' }}>User Management</h1>
        <Link to="/users/create" className="btn btn-primary">
          + Create New User
        </Link>
      </div>

      {error && (
        <div className="alert alert-danger" style={{ marginBottom: '20px' }}>
          {error}
        </div>
      )}

      <div className="card">
        <div className="card-header flex-between">
          <span>Users & Accounts</span>
          <span className="badge badge-secondary">{users.length} Total Users</span>
        </div>
        <div className="card-body" style={{ padding: 0 }}>
          {users.length === 0 ? (
            <div style={{ padding: '40px', textAlign: 'center' }}>
              <p className="text-secondary">
                No users found. Create your first user to get started.
              </p>
            </div>
          ) : (
            <div style={{ overflowX: 'auto' }}>
              <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                <thead>
                  <tr style={{ 
                    backgroundColor: 'var(--bg-secondary)', 
                    borderBottom: '2px solid var(--border-color)' 
                  }}>
                    <th style={{ padding: '12px', textAlign: 'left', fontWeight: '600' }}>Name</th>
                    <th style={{ padding: '12px', textAlign: 'left', fontWeight: '600' }}>Email</th>
                    <th style={{ padding: '12px', textAlign: 'left', fontWeight: '600' }}>Phone</th>
                    <th style={{ padding: '12px', textAlign: 'left', fontWeight: '600' }}>Account Number</th>
                    <th style={{ padding: '12px', textAlign: 'right', fontWeight: '600' }}>Total Balance</th>
                    <th style={{ padding: '12px', textAlign: 'center', fontWeight: '600' }}>Created</th>
                    <th style={{ padding: '12px', textAlign: 'center', fontWeight: '600' }}>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {users.map((user) => (
                    <tr key={user.id} style={{ borderBottom: '1px solid var(--border-color)' }}>
                      <td style={{ padding: '12px' }}>
                        <div style={{ fontWeight: '500' }}>{user.name}</div>
                        <div style={{ 
                          fontSize: '12px', 
                          color: 'var(--text-secondary)',
                          marginTop: '2px'
                        }}>
                          <span className={`badge ${user.role === 'admin' ? 'badge-danger' : 'badge-info'}`}>
                            {user.role}
                          </span>
                        </div>
                      </td>
                      <td style={{ padding: '12px', fontSize: '14px' }}>
                        {user.email}
                      </td>
                      <td style={{ padding: '12px', fontSize: '14px' }}>
                        {user.phone}
                      </td>
                      <td style={{ padding: '12px' }}>
                        {user.accounts && user.accounts.length > 0 ? (
                          <div>
                            {user.accounts.map((account, idx) => (
                              <code 
                                key={account.id}
                                style={{ 
                                  fontSize: '12px', 
                                  backgroundColor: 'var(--bg-secondary)', 
                                  padding: '2px 6px', 
                                  borderRadius: '4px',
                                  display: 'block',
                                  marginBottom: idx < user.accounts.length - 1 ? '4px' : '0'
                                }}
                              >
                                {account.account_no}
                              </code>
                            ))}
                          </div>
                        ) : (
                          <span style={{ color: 'var(--text-secondary)', fontSize: '13px' }}>No accounts</span>
                        )}
                      </td>
                      <td style={{ 
                        padding: '12px', 
                        textAlign: 'right', 
                        fontWeight: '600',
                        color: user.total_balance > 0 ? 'var(--success)' : 'var(--text-secondary)'
                      }}>
                        {formatAmount(user.total_balance)}
                      </td>
                      <td style={{ padding: '12px', textAlign: 'center', fontSize: '13px', color: 'var(--text-secondary)' }}>
                        {formatDate(user.created_at)}
                      </td>
                      <td style={{ padding: '12px', textAlign: 'center' }}>
                        <Link 
                          to={`/users/${user.id}`}
                          className="btn btn-sm btn-outline-primary"
                          style={{ fontSize: '12px', padding: '4px 12px' }}
                        >
                          View Details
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

      <div className="card" style={{ marginTop: '24px' }}>
        <div className="card-body">
          <p className="text-secondary">
            As an admin, you can directly create users and their accounts here.
            Use the "Create New User" button to add users to the system.
          </p>
          <div style={{ marginTop: '16px' }}>
            <p className="text-sm text-secondary">
              <strong>Tip:</strong> Regular users can also request account creation through the "Account Requests" feature,
              which you can approve from the "Pending Requests" section. Balances are updated automatically after each transaction.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
};

export default Users;
