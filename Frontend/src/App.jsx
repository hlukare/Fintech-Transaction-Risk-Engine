import React, { useState, useEffect } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import Navbar from './components/Navbar';
import Sidebar from './components/Sidebar';
import ProtectedRoute from './components/ProtectedRoute';
import Login from './pages/Login';
import VerifyOTP from './pages/VerifyOTP';
import VerifyTransaction from './pages/VerifyTransaction';
import ApproveTransaction from './pages/ApproveTransaction';
import Dashboard from './pages/Dashboard';
import AdminDashboard from './pages/AdminDashboard';
import Users from './pages/Users';
import CreateUser from './pages/CreateUser';
import UserDetails from './pages/UserDetails';
import Transactions from './pages/Transactions';
import CreateTransaction from './pages/CreateTransaction';
import TransactionDetails from './pages/TransactionDetails';
import AccountRequests from './pages/AccountRequests';
import CreateAccountRequest from './pages/CreateAccountRequest';
import AdminAccountRequests from './pages/AdminAccountRequests';
import DepositFunds from './pages/DepositFunds';
import { authService } from './services/api';
import './styles/global.css';

function App() {
  const [isAuthenticated, setIsAuthenticated] = useState(authService.isAuthenticated());
  const [sidebarOpen, setSidebarOpen] = useState(false);

  // Listen for storage changes (logout from another tab)
  useEffect(() => {
    const handleStorageChange = () => {
      setIsAuthenticated(authService.isAuthenticated());
    };

    window.addEventListener('storage', handleStorageChange);
    return () => window.removeEventListener('storage', handleStorageChange);
  }, []);

  const toggleSidebar = () => {
    setSidebarOpen(!sidebarOpen);
  };

  const closeSidebar = () => {
    setSidebarOpen(false);
  };

  return (
    <Router>
      <div className="App">
        <Navbar 
          isAuthenticated={isAuthenticated} 
          setIsAuthenticated={setIsAuthenticated}
          onMenuToggle={toggleSidebar}
        />
        <Sidebar isOpen={sidebarOpen} onClose={closeSidebar} />
        <Routes>
          {/* Public Routes */}
          <Route 
            path="/login" 
            element={!isAuthenticated ? <Login setIsAuthenticated={setIsAuthenticated} /> : <Navigate to="/dashboard" replace />} 
          />
          <Route 
            path="/verify-otp" 
            element={!isAuthenticated ? <VerifyOTP setIsAuthenticated={setIsAuthenticated} /> : <Navigate to="/dashboard" replace />} 
          />
          <Route 
            path="/verify-transaction" 
            element={<VerifyTransaction />} 
          />
          <Route 
            path="/approve-transaction" 
            element={<ApproveTransaction />} 
          />

          {/* Protected Routes */}
          <Route
            path="/dashboard"
            element={
              <ProtectedRoute>
                {authService.isAdmin() ? <AdminDashboard /> : <Dashboard />}
              </ProtectedRoute>
            }
          />

          {/* User Management Routes (Admin Only) */}
          <Route
            path="/users"
            element={
              <ProtectedRoute adminOnly>
                <Users />
              </ProtectedRoute>
            }
          />
          <Route
            path="/users/create"
            element={
              <ProtectedRoute adminOnly>
                <CreateUser />
              </ProtectedRoute>
            }
          />
          <Route
            path="/users/:userId"
            element={
              <ProtectedRoute adminOnly>
                <UserDetails />
              </ProtectedRoute>
            }
          />

          {/* Deposit Funds Route (Admin Only) */}
          <Route
            path="/deposit"
            element={
              <ProtectedRoute adminOnly>
                <DepositFunds />
              </ProtectedRoute>
            }
          />

          {/* Transaction Routes */}
          <Route
            path="/transactions"
            element={
              <ProtectedRoute>
                <Transactions />
              </ProtectedRoute>
            }
          />
          <Route
            path="/transactions/create"
            element={
              <ProtectedRoute>
                <CreateTransaction />
              </ProtectedRoute>
            }
          />
          <Route
            path="/transactions/:transactionId"
            element={
              <ProtectedRoute>
                <TransactionDetails />
              </ProtectedRoute>
            }
          />

          {/* Account Request Routes */}
          <Route
            path="/account-requests"
            element={
              <ProtectedRoute>
                <AccountRequests />
              </ProtectedRoute>
            }
          />
          <Route
            path="/account-requests/create"
            element={
              <ProtectedRoute>
                <CreateAccountRequest />
              </ProtectedRoute>
            }
          />

          {/* Admin Account Request Routes */}
          <Route
            path="/admin/account-requests"
            element={
              <ProtectedRoute adminOnly>
                <AdminAccountRequests />
              </ProtectedRoute>
            }
          />

          {/* Default Route */}
          <Route 
            path="/" 
            element={
              isAuthenticated ? <Navigate to="/dashboard" /> : <Navigate to="/login" />
            } 
          />

          {/* 404 Route */}
          <Route 
            path="*" 
            element={
              <div className="container" style={{ marginTop: '40px' }}>
                <div className="card">
                  <div className="card-header">404 - Page Not Found</div>
                  <div className="card-body">
                    <p>The page you're looking for doesn't exist.</p>
                    <a href="/dashboard" className="btn btn-primary" style={{ marginTop: '16px' }}>
                      Go to Dashboard
                    </a>
                  </div>
                </div>
              </div>
            } 
          />
        </Routes>
      </div>
    </Router>
  );
}

export default App;
