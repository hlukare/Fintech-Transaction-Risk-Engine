import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { getTransactions } from '../services/api';
import LoadingSpinner from '../components/LoadingSpinner';

const Transactions = () => {
  const [transactions, setTransactions] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchTransactions();
  }, []);

  const fetchTransactions = async () => {
    try {
      setLoading(true);
      const response = await getTransactions();
      console.log('Transactions response:', response);
      console.log('Transactions data:', response.data);
      console.log('Transactions body:', response.data?.body);
      console.log('Transactions body.transactions:', response.data?.body?.transactions);
      // Check if body has transactions property - ensure it's an array
      const txnList = Array.isArray(response.data?.body?.transactions) 
        ? response.data.body.transactions 
        : [];
      console.log('Final transactions list:', txnList);
      setTransactions(txnList);
      setError('');
    } catch (err) {
      console.error('Failed to fetch transactions:', err);
      setError(err.response?.data?.error || 'Failed to load transactions');
    } finally {
      setLoading(false);
    }
  };

  const getStatusBadge = (status) => {
    const statusMap = {
      'PENDING': 'badge-warning',
      'APPROVED': 'badge-success',
      'FLAGGED': 'badge-warning',
      'BLOCKED': 'badge-danger',
      'REJECTED': 'badge-danger',
      'MANUAL_REVIEW': 'badge-info',
      'VERIFIED': 'badge-success'
    };
    return statusMap[status] || 'badge-secondary';
  };

  const formatAmount = (amount) => {
    return new Intl.NumberFormat('en-IN', {
      style: 'currency',
      currency: 'INR'
    }).format(amount / 100);
  };

  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    // Backend sends Unix timestamp in seconds, JavaScript Date needs milliseconds
    const date = new Date(timestamp * 1000);
    return date.toLocaleString('en-IN', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  if (loading) {
    return <LoadingSpinner />;
  }

  return (
    <div className="container" style={{ marginTop: '40px' }}>
      <div className="flex-between" style={{ marginBottom: '24px' }}>
        <h1 style={{ fontSize: '28px', fontWeight: '700' }}>Transactions</h1>
        <Link to="/transactions/create" className="btn btn-primary">
          + Create New Transaction
        </Link>
      </div>

      {error && (
        <div className="alert alert-danger" style={{ marginBottom: '20px' }}>
          {error}
        </div>
      )}

      <div className="card">
        <div className="card-header flex-between">
          <span>All Transactions</span>
          <span className="badge badge-secondary">{transactions.length} Total</span>
        </div>
        <div className="card-body" style={{ padding: 0 }}>
          {transactions.length === 0 ? (
            <div style={{ padding: '40px', textAlign: 'center', color: 'var(--text-secondary)' }}>
              <p>No transactions found. Create your first transaction to get started.</p>
            </div>
          ) : (
            <div style={{ overflowX: 'auto' }}>
              <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                <thead>
                  <tr style={{ 
                    backgroundColor: 'var(--bg-secondary)', 
                    borderBottom: '2px solid var(--border-color)' 
                  }}>
                    <th style={{ padding: '12px', textAlign: 'left', fontWeight: '600' }}>Transaction ID</th>
                    <th style={{ padding: '12px', textAlign: 'left', fontWeight: '600' }}>Recipient</th>
                    <th style={{ padding: '12px', textAlign: 'right', fontWeight: '600' }}>Amount</th>
                    <th style={{ padding: '12px', textAlign: 'center', fontWeight: '600' }}>Status</th>
                    <th style={{ padding: '12px', textAlign: 'left', fontWeight: '600' }}>Date</th>
                    <th style={{ padding: '12px', textAlign: 'center', fontWeight: '600' }}>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {transactions.map((txn) => (
                    <tr key={txn.id} style={{ borderBottom: '1px solid var(--border-color)' }}>
                      <td style={{ padding: '12px' }}>
                        <code style={{ 
                          fontSize: '12px', 
                          backgroundColor: 'var(--bg-secondary)', 
                          padding: '2px 6px', 
                          borderRadius: '4px' 
                        }}>
                          {txn.id.substring(0, 8)}...
                        </code>
                      </td>
                      <td style={{ padding: '12px' }}>
                        <div>
                          <div style={{ fontWeight: '500' }}>{txn.recipient_account}</div>
                          {txn.note && (
                            <div style={{ 
                              fontSize: '12px', 
                              color: 'var(--text-secondary)', 
                              marginTop: '2px' 
                            }}>
                              {txn.note}
                            </div>
                          )}
                        </div>
                      </td>
                      <td style={{ padding: '12px', textAlign: 'right', fontWeight: '500' }}>
                        {formatAmount(txn.sender_amount)}
                      </td>
                      <td style={{ padding: '12px', textAlign: 'center' }}>
                        <span className={`badge ${getStatusBadge(txn.status)}`}>
                          {txn.status}
                        </span>
                      </td>
                      <td style={{ padding: '12px', fontSize: '13px', color: 'var(--text-secondary)' }}>
                        {formatDate(txn.created_at)}
                      </td>
                      <td style={{ padding: '12px', textAlign: 'center' }}>
                        <Link 
                          to={`/transactions/${txn.id}`}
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


    </div>
  );
};

export default Transactions;
