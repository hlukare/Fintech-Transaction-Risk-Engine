// Format date from Unix timestamp
export const formatDate = (timestamp) => {
  if (!timestamp) return 'N/A';
  const date = new Date(timestamp * 1000);
  return date.toLocaleString('en-IN', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
};

// Format currency in INR
export const formatCurrency = (amount) => {
  if (amount === undefined || amount === null) return '₹0';
  return `₹${(amount / 100).toLocaleString('en-IN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
};

// Get status badge color
export const getStatusColor = (status) => {
  const colors = {
    PENDING: '#f39c12',
    APPROVED: '#27ae60',
    FLAGGED: '#e74c3c',
    BLOCKED: '#c0392b',
    MANUAL_REVIEW: '#3498db',
    pending: '#f39c12',
    approved: '#27ae60',
    rejected: '#e74c3c',
  };
  return colors[status] || '#95a5a6';
};

// Get risk score color
export const getRiskScoreColor = (score) => {
  if (score <= 30) return '#27ae60'; // Low risk - green
  if (score <= 60) return '#f39c12'; // Medium risk - orange
  return '#e74c3c'; // High risk - red
};

// Get risk level text
export const getRiskLevel = (score) => {
  if (score <= 30) return 'Low Risk';
  if (score <= 60) return 'Medium Risk';
  return 'High Risk';
};

// Validate email
export const validateEmail = (email) => {
  const re = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return re.test(email);
};

// Validate phone
export const validatePhone = (phone) => {
  const re = /^[6-9]\d{9}$/;
  return re.test(phone);
};

// Copy to clipboard
export const copyToClipboard = (text) => {
  if (navigator.clipboard) {
    navigator.clipboard.writeText(text);
    return true;
  }
  return false;
};

// Generate random account number
export const generateAccountNumber = () => {
  return Math.floor(100000000000 + Math.random() * 900000000000).toString();
};

// Truncate string
export const truncateString = (str, maxLength = 20) => {
  if (!str) return '';
  if (str.length <= maxLength) return str;
  return str.substring(0, maxLength) + '...';
};
