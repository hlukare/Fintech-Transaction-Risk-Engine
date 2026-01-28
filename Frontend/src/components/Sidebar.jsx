import React from 'react';
import { Link, useLocation } from 'react-router-dom';
import { authService } from '../services/api';
import './Sidebar.css';

const Sidebar = ({ isOpen, onClose }) => {
  const location = useLocation();
  const isAdmin = authService.isAdmin();

  const isActive = (path) => {
    return location.pathname === path ? 'active' : '';
  };

  return (
    <>
      <div className={`sidebar-overlay ${isOpen ? 'open' : ''}`} onClick={onClose}></div>
      <div className={`sidebar ${isOpen ? 'open' : ''}`}>
        <div className="sidebar-header">
          <h2>Menu</h2>
          <button className="sidebar-close" onClick={onClose}>✕</button>
        </div>
        
        <nav className="sidebar-nav">
          <Link 
            to="/dashboard" 
            className={`sidebar-link ${isActive('/dashboard')}`}
            onClick={onClose}
          >
            <span>Dashboard</span>
          </Link>
          
          {isAdmin ? (
            <>
              <Link 
                to="/users" 
                className={`sidebar-link ${isActive('/users')}`}
                onClick={onClose}
              >
                <span>Users</span>
              </Link>
              
              <Link 
                to="/deposit" 
                className={`sidebar-link ${isActive('/deposit')}`}
                onClick={onClose}
              >
                <span>Deposit Funds</span>
              </Link>
              
              <Link 
                to="/admin/account-requests" 
                className={`sidebar-link ${isActive('/admin/account-requests')}`}
                onClick={onClose}
              >
                <span>Pending Requests</span>
              </Link>
            </>
          ) : (
            <>
              <Link 
                to="/transactions" 
                className={`sidebar-link ${isActive('/transactions')}`}
                onClick={onClose}
              >
                <span>Transactions</span>
              </Link>
              
              <Link 
                to="/account-requests" 
                className={`sidebar-link ${isActive('/account-requests')}`}
                onClick={onClose}
              >
                <span>My Requests</span>
              </Link>
            </>
          )}
        </nav>
      </div>
    </>
  );
};

export default Sidebar;
