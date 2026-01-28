import React, { useState, useEffect } from 'react';
import { useSearchParams, useNavigate } from 'react-router-dom';
import LoadingSpinner from '../components/LoadingSpinner';
import { formatCurrency } from '../utils/helpers';

const ApproveTransaction = () => {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [processing, setProcessing] = useState(false);
  const [transaction, setTransaction] = useState(null);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const txnId = searchParams.get('txn');
  const exp = searchParams.get('exp');
  const sig = searchParams.get('sig');

  useEffect(() => {
    if (!txnId || !exp || !sig) {
      setError('Invalid approval link. Missing required parameters.');
      setLoading(false);
      return;
    }

    // Check if link has expired
    const expiryTime = parseInt(exp);
    const currentTime = Math.floor(Date.now() / 1000);
    
    if (currentTime > expiryTime) {
      setError('This approval link has expired. Please contact support if you need assistance.');
      setLoading(false);
      return;
    }

    // Fetch transaction details
    fetchTransactionDetails();
  }, [txnId]);

  const fetchTransactionDetails = async () => {
    try {
      // Fetch transaction details using the HMAC-secured public endpoint
      const response = await fetch(
        `http://localhost:8080/transaction-details-for-verification?txn=${txnId}&exp=${exp}&sig=${sig}`
      );

      if (response.ok) {
        const data = await response.json();
        setTransaction(data.body);
      } else {
        const errorData = await response.json();
        setError(errorData.header?.message || 'Failed to load transaction details');
        // Still set minimal transaction data
        setTransaction({ 
          id: txnId,
          status: 'FLAGGED' 
        });
      }
    } catch (err) {
      console.error('Failed to fetch transaction details:', err);
      setError('Failed to load transaction details. Please try again.');
      // Show basic info even if fetch fails
      setTransaction({ 
        id: txnId,
        status: 'FLAGGED' 
      });
    } finally {
      setLoading(false);
    }
  };

  const handleApprove = async () => {
    if (!window.confirm('Are you sure you want to APPROVE this transaction?')) {
      return;
    }

    setProcessing(true);
    setError('');

    try {
      const response = await fetch(
        `http://localhost:8080/approve-email?txn=${txnId}&exp=${exp}&sig=${sig}`,
        {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json'
          }
        }
      );

      const data = await response.json();

      if (response.ok) {
        setSuccess('Transaction approved successfully! You can close this page.');
        setTimeout(() => {
          window.close();
        }, 3000);
      } else {
        setError(data.header?.message || 'Failed to approve transaction');
      }
    } catch (err) {
      setError('Failed to approve transaction. Please try again.');
      console.error(err);
    } finally {
      setProcessing(false);
    }
  };

  const handleReject = async () => {
    if (!window.confirm('Are you sure you want to REJECT this transaction? This action cannot be undone.')) {
      return;
    }

    setProcessing(true);
    setError('');

    try {
      const response = await fetch(
        `http://localhost:8080/reject-email?txn=${txnId}&exp=${exp}&sig=${sig}`,
        {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json'
          }
        }
      );

      const data = await response.json();

      if (response.ok) {
        setSuccess('Transaction rejected successfully! You can close this page.');
        setTimeout(() => {
          window.close();
        }, 3000);
      } else {
        setError(data.header?.message || 'Failed to reject transaction');
      }
    } catch (err) {
      setError('Failed to reject transaction. Please try again.');
      console.error(err);
    } finally {
      setProcessing(false);
    }
  };

  if (loading) {
    return <LoadingSpinner message="Loading transaction details..." />;
  }

  if (success) {
    return (
      <div className="container" style={{ marginTop: '40px', maxWidth: '600px', textAlign: 'center' }}>
        <div className="card">
          <div className="card-body">
            <div style={{ fontSize: '64px', marginBottom: '20px' }}>✅</div>
            <h2 style={{ color: '#10b981', marginBottom: '16px' }}>Success!</h2>
            <p style={{ fontSize: '16px', color: 'var(--text-secondary)' }}>
              {success}
            </p>
          </div>
        </div>
      </div>
    );
  }

  if (error && !transaction) {
    return (
      <div className="container" style={{ marginTop: '40px', maxWidth: '600px' }}>
        <div className="card">
          <div className="card-body" style={{ textAlign: 'center' }}>
            <div style={{ fontSize: '64px', marginBottom: '20px' }}>⚠️</div>
            <h2 style={{ color: '#ef4444', marginBottom: '16px' }}>Invalid Link</h2>
            <div className="alert alert-error">
              {error}
            </div>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="container" style={{ marginTop: '40px', maxWidth: '700px' }}>
      <div className="card">
        <div className="card-header" style={{ textAlign: 'center', fontSize: '20px' }}>
          <strong>Transaction Approval Required</strong>
        </div>
        <div className="card-body">
          <div className="alert alert-warning" style={{ marginBottom: '24px', display: 'flex', alignItems: 'flex-start', gap: '12px' }}>
            <div style={{ fontSize: '24px', lineHeight: '1', flexShrink: 0 }}>⚠️</div>
            <div style={{ flex: 1 }}>
              <strong style={{ display: 'block', marginBottom: '8px' }}>Security Alert</strong>
              <p style={{ margin: '0', lineHeight: '1.5' }}>
                This transaction has been flagged for review. Please verify the details below and choose to approve or reject.
              </p>
            </div>
          </div>

          {transaction && (
            <div style={{ marginBottom: '24px' }}>
              <div className="grid grid-2" style={{ gap: '16px' }}>
                <div style={{ gridColumn: '1 / -1' }}>
                  <p className="text-secondary text-sm">Transaction ID</p>
                  <p className="text-bold" style={{ wordBreak: 'break-all', fontSize: '13px' }}>
                    {transaction.id}
                  </p>
                </div>
                {transaction.sender_amount && (
                  <div>
                    <p className="text-secondary text-sm">Amount</p>
                    <p className="text-bold text-lg" style={{ color: '#10b981' }}>
                      {formatCurrency(transaction.sender_amount)}
                    </p>
                  </div>
                )}
                {transaction.currency && (
                  <div>
                    <p className="text-secondary text-sm">Currency</p>
                    <p className="text-bold">{transaction.currency}</p>
                  </div>
                )}
                {transaction.recipient_account && (
                  <div>
                    <p className="text-secondary text-sm">Recipient Account</p>
                    <p className="text-bold">{transaction.recipient_account}</p>
                  </div>
                )}
                {transaction.payment_method && (
                  <div>
                    <p className="text-secondary text-sm">Payment Method</p>
                    <p className="text-bold">{transaction.payment_method}</p>
                  </div>
                )}
                {transaction.device_info && (
                  <div>
                    <p className="text-secondary text-sm">Device</p>
                    <p className="text-bold">{transaction.device_info}</p>
                  </div>
                )}
                {transaction.transaction_latitude && transaction.transaction_longitude && (
                  <div style={{ gridColumn: '1 / -1' }}>
                    <p className="text-secondary text-sm">Transaction Location</p>
                    <p className="text-bold">
                      Lat: {transaction.transaction_latitude}, Long: {transaction.transaction_longitude}
                    </p>
                  </div>
                )}
                {transaction.created_at && (
                  <div style={{ gridColumn: '1 / -1' }}>
                    <p className="text-secondary text-sm">Transaction Date</p>
                    <p className="text-bold">
                      {new Date(transaction.created_at * 1000).toLocaleString()}
                    </p>
                  </div>
                )}
              </div>

              <div style={{ 
                marginTop: '24px', 
                padding: '16px', 
                backgroundColor: 'var(--bg-tertiary)', 
                borderRadius: '8px',
                border: '1px solid var(--border-color)',
                display: 'flex',
                alignItems: 'flex-start',
                gap: '12px'
              }}>
                <div style={{ fontSize: '20px', lineHeight: '1', flexShrink: 0 }}>⚠️</div>
                <p style={{ fontSize: '14px', margin: '0', color: 'var(--text-secondary)', lineHeight: '1.5' }}>
                  <strong>Important:</strong> If you did not initiate this transaction, please reject it immediately 
                  and contact support.
                </p>
              </div>
            </div>
          )}

          {error && (
            <div className="alert alert-error" style={{ marginBottom: '20px' }}>
              {error}
            </div>
          )}

          <div style={{ display: 'flex', gap: '12px', justifyContent: 'center', marginTop: '24px' }}>
            <button
              onClick={handleApprove}
              className="btn btn-success"
              disabled={processing}
              style={{
                backgroundColor: '#10b981',
                color: 'white',
                minWidth: '140px',
                fontSize: '16px',
                fontWeight: '600'
              }}
            >
              {processing ? 'Processing...' : 'Approve'}
            </button>
            <button
              onClick={handleReject}
              className="btn btn-danger"
              disabled={processing}
              style={{
                backgroundColor: '#ef4444',
                color: 'white',
                minWidth: '140px',
                fontSize: '16px',
                fontWeight: '600'
              }}
            >
              {processing ? 'Processing...' : 'Reject'}
            </button>
          </div>

          <p style={{ 
            textAlign: 'center', 
            marginTop: '24px', 
            fontSize: '13px', 
            color: 'var(--text-secondary)' 
          }}>
            This link will expire in 30 minutes from when it was sent.
          </p>
        </div>
      </div>
    </div>
  );
};

export default ApproveTransaction;
