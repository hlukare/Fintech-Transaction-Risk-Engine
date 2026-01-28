import axios from 'axios';

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';

// Create axios instance
const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add request interceptor to include auth token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('authToken');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Add response interceptor to handle errors
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // Unauthorized - clear token and redirect to login
      localStorage.removeItem('authToken');
      localStorage.removeItem('userRole');
      localStorage.removeItem('userEmail');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// Auth Service
export const authService = {
  login: (email, password) => 
    api.post('/login', { email, password }),
  
  verifyOTP: (email, otp, otpToken) => 
    api.post('/verify-otp', { email, otp, otp_token: otpToken }),
  
  logout: () => {
    localStorage.removeItem('authToken');
    localStorage.removeItem('userRole');
    localStorage.removeItem('userEmail');
    localStorage.removeItem('userId');
  },
  
  isAuthenticated: () => !!localStorage.getItem('authToken'),
  
  getUserRole: () => localStorage.getItem('userRole'),
  
  isAdmin: () => localStorage.getItem('userRole') === 'admin',
};

// User Service
export const userService = {
  createUser: (userData) => 
    api.post('/api/v1/users', userData),
  
  getUser: (userId) => 
    api.get(`/api/v1/users/${userId}`),
  
  createAccount: (accountData) => 
    api.post('/api/v1/accounts', accountData),
  
  getAccount: (accountId) => 
    api.get(`/api/v1/accounts/${accountId}`),
  
  getUserAccounts: (userId) => 
    api.get(`/api/v1/users/${userId}/accounts`),
};

// Transaction Service
export const transactionService = {
  createTransaction: (transactionData) => 
    api.post('/api/v1/transactions', transactionData),
  
  getTransactions: () =>
    api.get('/api/v1/transactions'),
  
  getAllTransactions: () =>
    api.get('/api/v1/admin/transactions'),
  
  getTransaction: (transactionId) => 
    api.get(`/api/v1/transactions/${transactionId}`),
  
  evaluateTransaction: (transactionId) => 
    api.post(`/api/v1/transactions/${transactionId}/evaluate`),
  
  getTransactionAudit: (transactionId) => 
    api.get(`/api/v1/transactions/${transactionId}/audit`),
  
  verifyTransaction: (token) => 
    api.post(`/api/v1/verify-transaction/${token}`),
};

// Account Request Service
export const accountRequestService = {
  createRequest: (requestData) => 
    api.post('/api/v1/account-requests', requestData),
  
  getMyRequests: () => 
    api.get('/api/v1/account-requests/my-requests'),
  
  getPendingRequests: () => 
    api.get('/api/v1/account-requests/pending'),
  
  getRequestById: (requestId) => 
    api.get(`/api/v1/account-requests/${requestId}`),
  
  approveRequest: (requestId) => 
    api.post(`/api/v1/account-requests/${requestId}/approve`),
  
  rejectRequest: (requestId, reason) => 
    api.post(`/api/v1/account-requests/${requestId}/reject`, { reason }),
};

// Health Check
export const healthCheck = () => api.get('/health');

// Export convenience functions
export const getUsers = () => api.get('/api/v1/users');
export const getTransactions = () => transactionService.getTransactions();
export const getTransaction = (id) => transactionService.getTransaction(id);
export const createTransaction = (data) => transactionService.createTransaction(data);
export const evaluateTransaction = (id) => transactionService.evaluateTransaction(id);
export const getTransactionAudit = (id) => transactionService.getTransactionAudit(id);

export default api;
