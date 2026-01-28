import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { accountRequestService } from '../services/api';
import LoadingSpinner from '../components/LoadingSpinner';
import { formatDate, getStatusColor } from '../utils/helpers';

const AccountRequests = () => {
  const [requests, setRequests] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchMyRequests();
  }, []);

  const fetchMyRequests = async () => {
    try {
      const response = await accountRequestService.getMyRequests();
      setRequests(response.data?.body?.requests || []);
    } catch (err) {
      setError('Failed to load your requests');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return <LoadingSpinner message="Loading your requests..." />;
  }

  return (
    <div className="container" style={{ marginTop: '40px' }}>
      <div className="flex-between" style={{ marginBottom: '24px' }}>
        <h1 style={{ fontSize: '28px', fontWeight: '700' }}>My Account Requests</h1>
        <Link to="/account-requests/create" className="btn btn-primary">
          + New Request
        </Link>
      </div>

      {error && (
        <div className="alert alert-error">{error}</div>
      )}

      <div className="card">
        <div className="card-header">
          Your Account Creation Requests
        </div>
        <div className="card-body">
          {requests.length === 0 ? (
            <div className="empty-state">

              <p className="empty-state-text">No requests found</p>
              <p className="empty-state-subtext">
                You haven't submitted any account creation requests yet
              </p>
              <Link 
                to="/account-requests/create" 
                className="btn btn-primary"
                style={{ marginTop: '16px' }}
              >
                Create Your First Request
              </Link>
            </div>
          ) : (
            <div className="table-container">
              <table className="table">
                <thead>
                  <tr>
                    <th>Request ID</th>
                    <th>Account Type</th>
                    <th>Status</th>
                    <th>Submitted</th>
                    <th>Reviewed</th>
                    <th>Details</th>
                  </tr>
                </thead>
                <tbody>
                  {requests.map((request) => (
                    <tr key={request.id}>
                      <td className="text-bold text-sm">
                        <span style={{ fontFamily: 'monospace', color: 'var(--primary-color)' }}>
                          REQ-{request.id.substring(0, 8).toUpperCase()}
                        </span>
                      </td>
                      <td>{request.account_type || 'SAVINGS'}</td>
                      <td>
                        <span 
                          className="badge"
                          style={{ 
                            backgroundColor: getStatusColor(request.status) + '20',
                            color: getStatusColor(request.status),
                            border: `1px solid ${getStatusColor(request.status)}`
                          }}
                        >
                          {request.status}
                        </span>
                      </td>
                      <td>{formatDate(request.created_at)}</td>
                      <td>
                        {request.reviewed_at ? formatDate(request.reviewed_at) : '-'}
                      </td>
                      <td>
                        {request.status === 'approved' && request.account_id && (
                          <span className="text-success text-sm">
                            Account: {request.account_id}
                          </span>
                        )}
                        {request.status === 'rejected' && request.rejection_reason && (
                          <span className="text-danger text-sm">
                            {request.rejection_reason}
                          </span>
                        )}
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

export default AccountRequests;
