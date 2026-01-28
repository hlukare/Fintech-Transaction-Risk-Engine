# Fraud Detection Engine - Frontend

A modern React-based frontend application for the Fraud Detection Engine with a Striver DSA Sheet-inspired theme.

## Features

- 🔐 **Authentication**: Login, OTP verification
- 👥 **User Management**: Create users, view profiles, manage accounts
- 💸 **Transaction Management**: Create, view, evaluate transactions
- 📋 **Account Requests**: Submit and manage account creation requests
- 👨‍💼 **Admin Panel**: Comprehensive admin dashboard with approval workflows
- 🎨 **Striver DSA Theme**: Clean, professional UI inspired by the popular DSA sheet

## Tech Stack

- React 18.2
- React Router v6
- Axios for API calls
- Vite for build tooling
- CSS3 for styling

## Getting Started

### Prerequisites

- Node.js (v16 or higher)
- npm or yarn
- Backend API running on http://localhost:8080

### Installation

```bash
# Install dependencies
npm install

# Start development server
npm run dev

# Build for production
npm run build

# Preview production build
npm run preview
```

## Project Structure

```
Frontend/
├── src/
│   ├── components/      # Reusable components
│   ├── pages/           # Page components
│   ├── services/        # API services
│   ├── utils/           # Utility functions
│   ├── styles/          # CSS styles
│   ├── App.jsx          # Main app component
│   └── main.jsx         # Entry point
├── public/              # Static assets
├── index.html           # HTML template
├── package.json         # Dependencies
└── vite.config.js       # Vite configuration
```

## Available Scripts

- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run preview` - Preview production build

## API Endpoints Implemented

### Authentication
- POST /login - User login
- POST /verify-otp - OTP verification

### Users (Admin Only)
- POST /api/v1/users - Create user
- GET /api/v1/users/:id - Get user
- POST /api/v1/accounts - Create account
- GET /api/v1/accounts/:id - Get account
- GET /api/v1/users/:id/accounts - Get user accounts

### Transactions
- POST /api/v1/transactions - Create transaction
- GET /api/v1/transactions/:id - Get transaction
- POST /api/v1/transactions/:id/evaluate - Evaluate transaction
- GET /api/v1/transactions/:id/audit - Get transaction audit
- GET/POST /api/v1/verify-transaction/:token - Verify transaction (Public)

### Account Requests
- POST /api/v1/account-requests - Create request
- GET /api/v1/account-requests/my-requests - Get user's requests
- GET /api/v1/account-requests/pending - Get pending requests (Admin)
- GET /api/v1/account-requests/:id - Get request by ID (Admin)
- POST /api/v1/account-requests/:id/approve - Approve request (Admin)
- POST /api/v1/account-requests/:id/reject - Reject request (Admin)

## Environment Variables

Create a `.env` file in the root directory:

```env
VITE_API_BASE_URL=http://localhost:8080
```

## License

Private
