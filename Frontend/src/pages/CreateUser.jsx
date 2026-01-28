import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { userService } from '../services/api';
import { validateEmail, validatePhone } from '../utils/helpers';

const CreateUser = () => {
  const navigate = useNavigate();
  const [formData, setFormData] = useState({
    email: '',
    name: '',
    phone: '',
    password: '',
    role: 'user',
    device_info: '',
    latitude: '',
    longitude: '',
    initial_balance: '',
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
    setError('');
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setSuccess('');

    // Validation
    if (!validateEmail(formData.email)) {
      setError('Please enter a valid email address');
      return;
    }

    if (!validatePhone(formData.phone)) {
      setError('Please enter a valid 10-digit phone number');
      return;
    }

    if (formData.password.length < 6) {
      setError('Password must be at least 6 characters long');
      return;
    }

    setLoading(true);

    try {
      const payload = {
        email: formData.email,
        name: formData.name,
        phone: formData.phone,
        password: formData.password,
        device_info: formData.device_info,
        latitude: formData.latitude ? parseFloat(formData.latitude) : null,
        longitude: formData.longitude ? parseFloat(formData.longitude) : null,
        initial_balance: formData.initial_balance ? Math.round(parseFloat(formData.initial_balance) * 100) : 0, // Convert rupees to paise
      };

      const response = await userService.createUser(payload);
      
      if (response.data.header.status_code === 201) {
        setSuccess('User created successfully!');
        setTimeout(() => {
          navigate('/users');
        }, 2000);
      }
    } catch (err) {
      setError(
        err.response?.data?.header?.message || 
        'Failed to create user. Please try again.'
      );
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="container" style={{ marginTop: '40px', maxWidth: '800px' }}>
      <div className="card">
        <div className="card-header">
          Create New User
        </div>
        <div className="card-body">
          {error && (
            <div className="alert alert-error">
              {error}
            </div>
          )}

          {success && (
            <div className="alert alert-success">
              {success}
            </div>
          )}

          <form onSubmit={handleSubmit}>
            <div className="grid grid-2">
              <div className="form-group">
                <label className="form-label">Email Address *</label>
                <input
                  type="email"
                  name="email"
                  className="form-control"
                  placeholder="user@example.com"
                  value={formData.email}
                  onChange={handleChange}
                  required
                  disabled={loading}
                />
              </div>

              <div className="form-group">
                <label className="form-label">Full Name *</label>
                <input
                  type="text"
                  name="name"
                  className="form-control"
                  placeholder="John Doe"
                  value={formData.name}
                  onChange={handleChange}
                  required
                  disabled={loading}
                />
              </div>

              <div className="form-group">
                <label className="form-label">Phone Number *</label>
                <input
                  type="tel"
                  name="phone"
                  className="form-control"
                  placeholder="9876543210"
                  value={formData.phone}
                  onChange={handleChange}
                  required
                  disabled={loading}
                  pattern="[6-9][0-9]{9}"
                />
              </div>

              <div className="form-group">
                <label className="form-label">Password *</label>
                <input
                  type="password"
                  name="password"
                  className="form-control"
                  placeholder="Minimum 6 characters"
                  value={formData.password}
                  onChange={handleChange}
                  required
                  disabled={loading}
                  minLength="6"
                />
              </div>

              <div className="form-group">
                <label className="form-label">Role *</label>
                <select
                  name="role"
                  className="form-control"
                  value={formData.role}
                  onChange={handleChange}
                  required
                  disabled={loading}
                >
                  <option value="user">User</option>
                  <option value="admin">Admin</option>
                </select>
              </div>

              <div className="form-group">
                <label className="form-label">Device Info</label>
                <input
                  type="text"
                  name="device_info"
                  className="form-control"
                  placeholder="Device identifier"
                  value={formData.device_info}
                  onChange={handleChange}
                  disabled={loading}
                />
              </div>

              <div className="form-group">
                <label className="form-label">Initial Balance (₹) *</label>
                <input
                  type="number"
                  name="initial_balance"
                  className="form-control"
                  placeholder="Enter initial deposit amount"
                  value={formData.initial_balance}
                  onChange={handleChange}
                  required
                  disabled={loading}
                  min="0"
                  step="0.01"
                />
                <p className="text-sm text-secondary" style={{ marginTop: '4px' }}>
                  Enter amount in rupees (e.g., 50000 for ₹50,000)
                </p>
              </div>

              <div className="form-group">
                <label className="form-label">Registration Latitude</label>
                <input
                  type="number"
                  step="any"
                  name="latitude"
                  className="form-control"
                  placeholder="28.7041"
                  value={formData.latitude}
                  onChange={handleChange}
                  disabled={loading}
                />
              </div>

              <div className="form-group">
                <label className="form-label">Registration Longitude</label>
                <input
                  type="number"
                  step="any"
                  name="longitude"
                  className="form-control"
                  placeholder="77.1025"
                  value={formData.longitude}
                  onChange={handleChange}
                  disabled={loading}
                />
              </div>
            </div>

            <div className="flex gap-2" style={{ marginTop: '24px' }}>
              <button
                type="submit"
                className="btn btn-primary"
                disabled={loading}
              >
                {loading ? 'Creating User...' : 'Create User'}
              </button>
              <button
                type="button"
                className="btn btn-outline"
                onClick={() => navigate('/users')}
                disabled={loading}
              >
                Cancel
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
};

export default CreateUser;
