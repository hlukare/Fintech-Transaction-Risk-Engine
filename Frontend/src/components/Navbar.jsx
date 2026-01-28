import React from 'react';
import { useNavigate } from 'react-router-dom';
import { authService } from '../services/api';
import './Navbar.css';

const Navbar = ({ isAuthenticated, setIsAuthenticated, onMenuToggle }) => {
  const navigate = useNavigate();
  const userEmail = localStorage.getItem('userEmail');
  const userRole = localStorage.getItem('userRole');

  const handleLogout = () => {
    authService.logout();
    setIsAuthenticated(false);
    navigate('/login', { replace: true });
  };

  const handleBrandClick = () => {
    navigate('/dashboard');
  };

  const isActive = (path) => {
    return location.pathname === path ? 'active' : '';
  };

  if (!isAuthenticated) {
    return null;
  }

  return (
    <nav className="navbar">
      <div className="navbar-container">
        <div className="navbar-left">
          <button className="navbar-menu-btn" onClick={onMenuToggle}>
            <span className="hamburger-icon">☰</span>
          </button>

          <div className="navbar-brand" onClick={handleBrandClick}>
            <span>Fraud Detection Engine</span>
          </div>
        </div>

        <div className="navbar-right">
          {userEmail && (
            <div className="navbar-user">
              <span className="navbar-user-email">{userEmail}</span>
              <span className="navbar-user-separator">•</span>
              <span className="navbar-user-role">{userRole}</span>
            </div>
          )}

          <button 
            onClick={handleLogout} 
            className="navbar-logout"
          >
            Logout
          </button>
        </div>
      </div>
    </nav>
  );
};

export default Navbar;
