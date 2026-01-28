import React, { useEffect, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import LoadingSpinner from '../components/LoadingSpinner';

const VerifyTransaction = () => {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const [status, setStatus] = useState('verifying'); // verifying, success, error
  const [message, setMessage] = useState('Verifying transaction...');

  useEffect(() => {
    verifyTransaction();
  }, []);

  const verifyTransaction = async () => {
    const txnId = searchParams.get('txn');
    const exp = searchParams.get('exp');
    const sig = searchParams.get('sig');

    if (!txnId || !exp || !sig) {
      setStatus('error');
      setMessage('Invalid verification link');
      return;
    }

    try {
      const response = await fetch(
        `http://localhost:8080/verify-transaction?txn=${txnId}&exp=${exp}&sig=${sig}`,
        {
          method: 'GET',
          headers: {
            'Content-Type': 'application/json'
          }
        }
      );

      const data = await response.json();

      if (response.ok) {
        setStatus('success');
        setMessage('Transaction verified and approved successfully!');
        // Redirect to transaction details after 2 seconds
        setTimeout(() => {
          navigate(`/transactions/${txnId}`);
        }, 2000);
      } else {
        setStatus('error');
        setMessage(data.header?.message || 'Verification failed');
      }
    } catch (err) {
      setStatus('error');
      setMessage('Failed to verify transaction. Please try again.');
      console.error('Verification error:', err);
    }
  };

  if (status === 'verifying') {
    return <LoadingSpinner message="Verifying transaction..." />;
  }

  return (
    <div className="container" style={{ marginTop: '80px', textAlign: 'center' }}>
      <div className="card" style={{ maxWidth: '500px', margin: '0 auto' }}>
        <div className="card-body">
          {status === 'success' ? (
            <>
              <div style={{ fontSize: '48px', marginBottom: '20px' }}>✓</div>
              <h2 style={{ color: '#10b981', marginBottom: '12px' }}>Success!</h2>
              <p style={{ color: 'var(--text-secondary)' }}>{message}</p>
              <p style={{ marginTop: '20px', fontSize: '14px', color: 'var(--text-secondary)' }}>
                Redirecting to transaction details...
              </p>
            </>
          ) : (
            <>
              <div style={{ fontSize: '48px', marginBottom: '20px' }}>✗</div>
              <h2 style={{ color: '#ef4444', marginBottom: '12px' }}>Verification Failed</h2>
              <p style={{ color: 'var(--text-secondary)' }}>{message}</p>
              <button
                onClick={() => navigate('/transactions')}
                className="btn btn-primary"
                style={{ marginTop: '20px' }}
              >
                Go to Transactions
              </button>
            </>
          )}
        </div>
      </div>
    </div>
  );
};

export default VerifyTransaction;
