import React, { useState, useEffect } from 'react';
import { accountRequestService } from '../services/api';
import LoadingSpinner from '../components/LoadingSpinner';
import { formatDate, formatCurrency, getStatusColor } from '../utils/helpers';

const AdminAccountRequests = () => {
  const [requests, setRequests] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [processingId, setProcessingId] = useState(null);
  const [rejectModalOpen, setRejectModalOpen] = useState(false);
  const [selectedRequest, setSelectedRequest] = useState(null);
  const [rejectionReason, setRejectionReason] = useState('');

  useEffect(() => {
    fetchPendingRequests();
  }, []);

  const fetchPendingRequests = async () => {
    try {
      const response = await accountRequestService.getPendingRequests();
      setRequests(response.data?.body?.requests || []);
    } catch (err) {
      setError('Failed to load pending requests');
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleApprove = async (requestId) => {
    if (!confirm('Are you sure you want to approve this request?')) {
      return;
    }

    setProcessingId(requestId);
    try {
      await accountRequestService.approveRequest(requestId);
      // Remove from list
      setRequests(requests.filter(r => r.id !== requestId));
      alert('Request approved successfully!');
    } catch (err) {
      alert(err.response?.data?.message || 'Failed to approve request');
    } finally {
      setProcessingId(null);
    }
  };

  const openRejectModal = (request) => {
    setSelectedRequest(request);
    setRejectModalOpen(true);
    setRejectionReason('');
  };

  const handleReject = async () => {
    if (!rejectionReason.trim()) {
      alert('Please provide a rejection reason');
      return;
    }

    setProcessingId(selectedRequest.id);
    try {
      await accountRequestService.rejectRequest(selectedRequest.id, rejectionReason);
      // Remove from list
      setRequests(requests.filter(r => r.id !== selectedRequest.id));
      setRejectModalOpen(false);
      alert('Request rejected successfully!');
    } catch (err) {
      alert(err.response?.data?.message || 'Failed to reject request');
    } finally {
      setProcessingId(null);
    }
  };

  if (loading) {
    return <LoadingSpinner message="Loading pending requests..." />;
  }

  return (
    <div className="container" style={{ marginTop: '40px' }}>
      <h1 style={{ fontSize: '28px', fontWeight: '700', marginBottom: '24px' }}>
        Pending Account Requests
      </h1>

      {error && (
        <div className="alert alert-error">{error}</div>
      )}

      <div className="card">
        <div className="card-header">
          Review & Approve Requests ({requests.length})
        </div>
        <div className="card-body">
          {requests.length === 0 ? (
            <div className="empty-state">

              <p className="empty-state-text">All caught up!</p>
              <p className="empty-state-subtext">
                There are no pending account requests at the moment
              </p>
            </div>
          ) : (
            <div className="table-container">
              <table className="table">
                <thead>
                  <tr>
                    <th>User ID</th>
                    <th>Account Type</th>
                    <th>Account Number</th>
                    <th>Initial Balance</th>
                    <th>Submitted</th>
                    <th>Reason</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {requests.map((request) => (
                    <tr key={request.id}>
                      <td className="text-bold text-sm">{request.user_id}</td>
                      <td>{request.account_type || 'SAVINGS'}</td>
                      <td className="text-bold">{request.account_no}</td>
                      <td className="text-success text-bold">
                        {formatCurrency(request.initial_balance)}
                      </td>
                      <td>{formatDate(request.created_at)}</td>
                      <td className="text-sm">
                        {request.reason || '-'}
                      </td>
                      <td>
                        <div className="flex gap-1">
                          <button
                            onClick={() => handleApprove(request.id)}
                            className="btn btn-success"
                            style={{ padding: '6px 12px', fontSize: '12px' }}
                            disabled={processingId === request.id}
                          >
                            {processingId === request.id ? '...' : 'Approve'}
                          </button>
                          <button
                            onClick={() => openRejectModal(request)}
                            className="btn btn-danger"
                            style={{ padding: '6px 12px', fontSize: '12px' }}
                            disabled={processingId === request.id}
                          >
                            Reject
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      {/* Reject Modal */}
      {rejectModalOpen && (
        <div className="modal-overlay" onClick={() => setRejectModalOpen(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              Reject Account Request
            </div>
            <div className="modal-body">
              <p className="text-secondary" style={{ marginBottom: '16px' }}>
                Please provide a reason for rejecting this request:
              </p>
              <div className="form-group">
                <label className="form-label">Rejection Reason *</label>
                <textarea
                  className="form-control"
                  placeholder="e.g., Insufficient documentation, Invalid account details, etc."
                  value={rejectionReason}
                  onChange={(e) => setRejectionReason(e.target.value)}
                  rows="4"
                  autoFocus
                />
              </div>
            </div>
            <div className="modal-footer">
              <button
                onClick={() => setRejectModalOpen(false)}
                className="btn btn-outline"
                disabled={processingId}
              >
                Cancel
              </button>
              <button
                onClick={handleReject}
                className="btn btn-danger"
                disabled={processingId || !rejectionReason.trim()}
              >
                {processingId ? 'Rejecting...' : 'Confirm Rejection'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default AdminAccountRequests;
