import React, { useState, useEffect } from 'react';
import { useParams, Link } from 'react-router-dom';
import { transactionService } from '../services/api';
import LoadingSpinner from '../components/LoadingSpinner';
import { formatDate, formatCurrency, getStatusColor, getRiskScoreColor, getRiskLevel } from '../utils/helpers';

const TransactionDetails = () => {
  const { transactionId } = useParams();
  const [transaction, setTransaction] = useState(null);
  const [fraudScore, setFraudScore] = useState(null);
  const [auditTrail, setAuditTrail] = useState([]);
  const [loading, setLoading] = useState(true);
  const [evaluating, setEvaluating] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchTransactionDetails();
  }, [transactionId]);

  const fetchTransactionDetails = async () => {
    try {
      const [txnResponse, auditResponse] = await Promise.all([
        transactionService.getTransaction(transactionId),
        transactionService.getTransactionAudit(transactionId)
      ]);

      if (txnResponse.data.header.status_code === 200) {
        setTransaction(txnResponse.data.body);
      }

      if (auditResponse.data.header.status_code === 200) {
        setAuditTrail(auditResponse.data.body || []);
      }
    } catch (err) {
      setError('Failed to load transaction details');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleEvaluate = async () => {
    setEvaluating(true);
    setError('');

    try {
      const response = await transactionService.evaluateTransaction(transactionId);
      
      if (response.data.header.status_code === 200) {
        setFraudScore(response.data.body);
        // Refresh transaction details
        fetchTransactionDetails();
      }
    } catch (err) {
      setError(
        err.response?.data?.header?.message || 
        'Failed to evaluate transaction'
      );
    } finally {
      setEvaluating(false);
    }
  };

  if (loading) {
    return <LoadingSpinner message="Loading transaction details..." />;
  }

  if (error && !transaction) {
    return (
      <div className="container" style={{ marginTop: '40px' }}>
        <div className="alert alert-error">{error}</div>
        <Link to="/transactions" className="btn btn-primary">Back to Transactions</Link>
      </div>
    );
  }

  return (
    <div className="container" style={{ marginTop: '40px' }}>
      <Link to="/transactions" className="btn btn-outline" style={{ marginBottom: '20px' }}>
        ← Back to Transactions
      </Link>

      <div className="card">
        <div className="card-header flex-between">
          <span>Transaction Details</span>
          <span 
            className="badge"
            style={{ 
              backgroundColor: getStatusColor(transaction?.status) + '20',
              color: getStatusColor(transaction?.status),
              border: `1px solid ${getStatusColor(transaction?.status)}`
            }}
          >
            {transaction?.status}
          </span>
        </div>
        <div className="card-body">
          <div className="grid grid-3">
            <div>
              <p className="text-secondary text-sm">Transaction ID</p>
              <p className="text-bold text-sm">{transaction?.id}</p>
            </div>
            <div>
              <p className="text-secondary text-sm">Account ID</p>
              <p className="text-bold">{transaction?.account_id}</p>
            </div>
            <div>
              <p className="text-secondary text-sm">Amount</p>
              <p className="text-bold text-success text-lg">
                {formatCurrency(transaction?.sender_amount)}
              </p>
            </div>
            <div>
              <p className="text-secondary text-sm">Currency</p>
              <p className="text-bold">{transaction?.currency}</p>
            </div>
            <div>
              <p className="text-secondary text-sm">Recipient Account</p>
              <p className="text-bold">{transaction?.recipient_account}</p>
            </div>
            <div>
              <p className="text-secondary text-sm">Created At</p>
              <p className="text-bold">{formatDate(transaction?.created_at)}</p>
            </div>
            {transaction?.payment_method && (
              <div>
                <p className="text-secondary text-sm">Payment Method</p>
                <p className="text-bold">{transaction.payment_method}</p>
              </div>
            )}
            {transaction?.device_info && (
              <div>
                <p className="text-secondary text-sm">Device Info</p>
                <p className="text-bold">{transaction.device_info}</p>
              </div>
            )}
            {transaction?.transaction_latitude && (
              <div style={{ gridColumn: '1 / -1' }}>
                <p className="text-secondary text-sm">Transaction Location</p>
                <p className="text-bold">
                  Lat: {transaction.transaction_latitude}, Long: {transaction.transaction_longitude}
                </p>
              </div>
            )}
          </div>

          {transaction?.status === 'PENDING' && (
            <div style={{ marginTop: '20px' }}>
              <button
                onClick={handleEvaluate}
                className="btn btn-primary"
                disabled={evaluating}
              >
                {evaluating ? 'Evaluating...' : 'Evaluate Transaction'}
              </button>
            </div>
          )}

          {transaction?.status === 'FLAGGED' && (
            <div style={{ marginTop: '20px' }}>
              <div className="alert alert-warning" style={{ display: 'flex', alignItems: 'flex-start', gap: '12px' }}>
                <div style={{ fontSize: '24px', lineHeight: '1', flexShrink: 0 }}>⚠️</div>
                <div style={{ flex: 1 }}>
                  <strong style={{ display: 'block', marginBottom: '8px' }}>Approval Required</strong>
                  <p style={{ margin: '0', lineHeight: '1.5' }}>
                    This transaction has been flagged for security review. 
                    <strong> Please check your email</strong> for an approval link to approve or reject this transaction.
                  </p>
                </div>
              </div>
            </div>
          )}
        </div>
      </div>

      {fraudScore && (
        <div className="card" style={{ marginTop: '24px' }}>
          <div className="card-header">
            Fraud Risk Assessment
          </div>
          <div className="card-body">
            <div className="grid grid-3">
              <div>
                <p className="text-secondary text-sm">Risk Score</p>
                <p 
                  className="text-bold"
                  style={{ 
                    fontSize: '32px',
                    color: getRiskScoreColor(fraudScore.risk_score)
                  }}
                >
                  {fraudScore.risk_score}/100
                </p>
                <p style={{ color: getRiskScoreColor(fraudScore.risk_score) }}>
                  {getRiskLevel(fraudScore.risk_score)}
                </p>
              </div>
              <div>
                <p className="text-secondary text-sm">Decision</p>
                <p className="text-bold text-lg">{fraudScore.decision}</p>
              </div>
              <div>
                <p className="text-secondary text-sm">Evaluated At</p>
                <p className="text-bold">{formatDate(fraudScore.created_at)}</p>
              </div>
            </div>

            {fraudScore.verification_token && (
              <div className="alert alert-warning" style={{ marginTop: '20px' }}>
                <div>
                  <strong>Verification Required</strong>
                  <p style={{ marginTop: '8px' }}>
                    This transaction requires email verification. Please check your email
                    for the verification link.
                  </p>
                  <p className="text-sm" style={{ marginTop: '4px', opacity: 0.8 }}>
                    Verification Token: <code>{fraudScore.verification_token}</code>
                  </p>
                </div>
              </div>
            )}
          </div>
        </div>
      )}

      {auditTrail.length > 0 && (
        <div className="card" style={{ marginTop: '24px' }}>
          <div className="card-header">
            Audit Trail ({auditTrail.length})
          </div>
          <div className="card-body">
            <div className="table-container">
              <table className="table">
                <thead>
                  <tr>
                    <th>Event Type</th>
                    <th>Old Status</th>
                    <th>New Status</th>
                    <th>Timestamp</th>
                  </tr>
                </thead>
                <tbody>
                  {auditTrail.map((event) => (
                    <tr key={event.id}>
                      <td className="text-bold">{event.event_type}</td>
                      <td>
                        {event.old_status ? (
                          <span 
                            className="badge"
                            style={{ 
                              backgroundColor: getStatusColor(event.old_status) + '20',
                              color: getStatusColor(event.old_status)
                            }}
                          >
                            {event.old_status}
                          </span>
                        ) : (
                          '-'
                        )}
                      </td>
                      <td>
                        <span 
                          className="badge"
                          style={{ 
                            backgroundColor: getStatusColor(event.new_status) + '20',
                            color: getStatusColor(event.new_status)
                          }}
                        >
                          {event.new_status}
                        </span>
                      </td>
                      <td>{formatDate(event.created_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}

      {error && (
        <div className="alert alert-error" style={{ marginTop: '20px' }}>
          {error}
        </div>
      )}
    </div>
  );
};

export default TransactionDetails;
