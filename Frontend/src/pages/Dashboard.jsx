import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { authService, healthCheck } from '../services/api';
import LoadingSpinner from '../components/LoadingSpinner';

const Dashboard = () => {
  const [loading, setLoading] = useState(true);
  const [healthStatus, setHealthStatus] = useState(null);
  const isAdmin = authService.isAdmin();
  const userEmail = localStorage.getItem('userEmail');
  const userRole = localStorage.getItem('userRole');

  useEffect(() => {
    checkHealth();
  }, []);

  const checkHealth = async () => {
    try {
      const response = await healthCheck();
      setHealthStatus(response.data);
    } catch (error) {
      console.error('Health check failed:', error);
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return <LoadingSpinner message="Loading dashboard..." />;
  }

  return (
    <div className="container" style={{ marginTop: '40px' }}>
      <div className="card">
        <div className="card-header">
          Welcome to Fraud Detection Engine
        </div>
        <div className="card-body">
          <div className="flex-between" style={{ marginBottom: '24px' }}>
            <div>
              <h2 style={{ fontSize: '24px', marginBottom: '8px' }}>
                Hello, <span className="text-primary">{userEmail}</span>
              </h2>
              <p className="text-secondary">
                Role: <span className="badge badge-info">{userRole}</span>
              </p>
            </div>
          </div>
        </div>
      </div>

      <div className="grid grid-2" style={{ marginTop: '24px' }}>
        {isAdmin && (
          <>
            <Link to="/users" className="card" style={{ textDecoration: 'none', color: 'inherit' }}>
              <div className="card-body">
                <h3 style={{ fontSize: '18px', marginBottom: '8px', fontWeight: '600' }}>User Management</h3>
                <p className="text-secondary">Create and manage users and accounts</p>
              </div>
            </Link>

            <Link to="/admin/account-requests" className="card" style={{ textDecoration: 'none', color: 'inherit' }}>
              <div className="card-body">
                <h3 style={{ fontSize: '18px', marginBottom: '8px', fontWeight: '600' }}>Pending Requests</h3>
                <p className="text-secondary">Review and approve account requests</p>
              </div>
            </Link>
          </>
        )}

        <Link to="/transactions" className="card" style={{ textDecoration: 'none', color: 'inherit' }}>
          <div className="card-body">
            <h3 style={{ fontSize: '18px', marginBottom: '8px', fontWeight: '600' }}>Transactions</h3>
            <p className="text-secondary">Create and monitor transactions</p>
          </div>
        </Link>

        <Link to="/account-requests" className="card" style={{ textDecoration: 'none', color: 'inherit' }}>
          <div className="card-body">
            <h3 style={{ fontSize: '18px', marginBottom: '8px', fontWeight: '600' }}>My Requests</h3>
            <p className="text-secondary">View your account creation requests</p>
          </div>
        </Link>
      </div>


    </div>
  );
};

export default Dashboard;
