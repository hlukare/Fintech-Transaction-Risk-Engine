import React, { useState, useEffect } from 'react';
import { getUsers, transactionService, accountRequestService } from '../services/api';
import LoadingSpinner from '../components/LoadingSpinner';

const AdminDashboard = () => {
  const [loading, setLoading] = useState(true);
  const [stats, setStats] = useState({
    totalUsers: 0,
    totalTransactions: 0,
    totalRiskyTransactions: 0,
    pendingRequests: 0,
    approvedTransactions: 0,
    flaggedTransactions: 0,
    blockedTransactions: 0,
    totalAmount: 0,
    topUsers: [],
    riskDistribution: [],
    statusDistribution: [],
  });

  useEffect(() => {
    fetchDashboardData();
  }, []);

  const fetchDashboardData = async () => {
    try {
      setLoading(true);
      
      // Fetch all data in parallel
      const [usersResponse, transactionsResponse, requestsResponse] = await Promise.all([
        getUsers(),
        transactionService.getAllTransactions(),
        accountRequestService.getPendingRequests(),
      ]);

      console.log('Users Response:', usersResponse.data);
      console.log('Users Body:', usersResponse.data?.body);
      console.log('Transactions Response:', transactionsResponse.data);
      console.log('Transactions Body:', transactionsResponse.data?.body);
      console.log('Requests Response:', requestsResponse.data);

      const users = usersResponse.data?.body?.users || [];
      const transactions = transactionsResponse.data?.body?.transactions || [];
      const requests = requestsResponse.data?.body || requestsResponse.data?.requests || [];

      console.log('Extracted users:', users);
      console.log('Extracted transactions:', transactions);
      console.log('Extracted requests:', requests);

      // Calculate statistics
      const totalAmount = transactions.reduce((sum, txn) => sum + (txn.sender_amount / 100), 0);
      
      const statusCounts = transactions.reduce((acc, txn) => {
        acc[txn.status] = (acc[txn.status] || 0) + 1;
        return acc;
      }, {});

      // Group transactions by user to find top users
      const userTransactions = transactions.reduce((acc, txn) => {
        const userId = txn.account_id;
        if (!acc[userId]) {
          acc[userId] = { count: 0, amount: 0 };
        }
        acc[userId].count += 1;
        acc[userId].amount += txn.sender_amount / 100;
        return acc;
      }, {});

      const topUsers = Object.entries(userTransactions)
        .map(([userId, data]) => ({
          userId,
          count: data.count,
          amount: data.amount,
        }))
        .sort((a, b) => b.count - a.count)
        .slice(0, 5);

      // Risk distribution
      const riskDistribution = [
        { name: 'Low Risk (Approved)', value: statusCounts['APPROVED'] || 0, color: '#10b981' },
        { name: 'Medium Risk (Flagged)', value: statusCounts['FLAGGED'] || 0, color: '#f59e0b' },
        { name: 'High Risk (Blocked)', value: statusCounts['BLOCKED'] || 0, color: '#ef4444' },
        { name: 'Manual Review', value: statusCounts['MANUAL_REVIEW'] || 0, color: '#3b82f6' },
      ];

      // Status distribution
      const statusDistribution = Object.entries(statusCounts).map(([status, count]) => ({
        status,
        count,
      }));

      setStats({
        totalUsers: users.length,
        totalTransactions: transactions.length,
        totalRiskyTransactions: (statusCounts['FLAGGED'] || 0) + (statusCounts['BLOCKED'] || 0),
        pendingRequests: requests.length,
        approvedTransactions: statusCounts['APPROVED'] || 0,
        flaggedTransactions: statusCounts['FLAGGED'] || 0,
        blockedTransactions: statusCounts['BLOCKED'] || 0,
        totalAmount,
        topUsers,
        riskDistribution,
        statusDistribution,
      });
    } catch (error) {
      console.error('Failed to fetch dashboard data:', error);
    } finally {
      setLoading(false);
    }
  };

  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('en-IN', {
      style: 'currency',
      currency: 'INR',
    }).format(amount);
  };

  if (loading) {
    return <LoadingSpinner message="Loading dashboard..." />;
  }

  return (
    <div className="container" style={{ marginTop: '40px' }}>
      <h1 style={{ fontSize: '28px', fontWeight: '700', marginBottom: '32px' }}>
        Admin Dashboard
      </h1>

      {/* Key Metrics */}
      <div className="grid grid-4" style={{ marginBottom: '32px', gap: '20px' }}>
        <div className="card" style={{ background: 'linear-gradient(135deg, #2a2a2a 0%, #1a1a1a 100%)', color: 'white', border: '1px solid #333' }}>
          <div className="card-body">
            <div style={{ fontSize: '14px', opacity: 0.7, marginBottom: '8px' }}>Total Users</div>
            <div style={{ fontSize: '32px', fontWeight: '700', color: 'var(--primary-color)' }}>{stats.totalUsers}</div>
          </div>
        </div>

        <div className="card" style={{ background: 'linear-gradient(135deg, #2a2a2a 0%, #1a1a1a 100%)', color: 'white', border: '1px solid #333' }}>
          <div className="card-body">
            <div style={{ fontSize: '14px', opacity: 0.7, marginBottom: '8px' }}>Total Transactions</div>
            <div style={{ fontSize: '32px', fontWeight: '700', color: 'var(--primary-color)' }}>{stats.totalTransactions}</div>
          </div>
        </div>

        <div className="card" style={{ background: 'linear-gradient(135deg, #2a2a2a 0%, #1a1a1a 100%)', color: 'white', border: '1px solid #333' }}>
          <div className="card-body">
            <div style={{ fontSize: '14px', opacity: 0.7, marginBottom: '8px' }}>Risky Transactions</div>
            <div style={{ fontSize: '32px', fontWeight: '700', color: 'var(--primary-color)' }}>{stats.totalRiskyTransactions}</div>
          </div>
        </div>

        <div className="card" style={{ background: 'linear-gradient(135deg, #2a2a2a 0%, #1a1a1a 100%)', color: 'white', border: '1px solid #333' }}>
          <div className="card-body">
            <div style={{ fontSize: '14px', opacity: 0.7, marginBottom: '8px' }}>Pending Requests</div>
            <div style={{ fontSize: '32px', fontWeight: '700', color: 'var(--primary-color)' }}>{stats.pendingRequests}</div>
          </div>
        </div>
      </div>

      {/* Transaction Volume and Amount */}
      <div className="grid grid-2" style={{ marginBottom: '32px', gap: '20px' }}>
        <div className="card">
          <div className="card-header">Transaction Volume</div>
          <div className="card-body">
            <div style={{ height: '200px', display: 'flex', alignItems: 'center', justifyContent: 'center', flexDirection: 'column' }}>
              <div style={{ fontSize: '48px', fontWeight: '700', color: 'var(--primary-color)' }}>
                {stats.totalTransactions}
              </div>
              <div style={{ fontSize: '14px', color: 'var(--text-secondary)', marginTop: '8px' }}>
                Total Transactions Processed
              </div>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="card-header">Total Amount Transacted</div>
          <div className="card-body">
            <div style={{ height: '200px', display: 'flex', alignItems: 'center', justifyContent: 'center', flexDirection: 'column' }}>
              <div style={{ fontSize: '36px', fontWeight: '700', color: 'var(--primary-color)' }}>
                {formatCurrency(stats.totalAmount)}
              </div>
              <div style={{ fontSize: '14px', color: 'var(--text-secondary)', marginTop: '8px' }}>
                Total Transaction Value
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Risk Distribution */}
      <div className="grid grid-2" style={{ marginBottom: '32px', gap: '20px' }}>
        <div className="card">
          <div className="card-header">Risk Distribution</div>
          <div className="card-body">
            <div style={{ padding: '20px', display: 'flex', alignItems: 'center', gap: '32px' }}>
              {/* Pie Chart */}
              <div style={{ flex: '0 0 200px' }}>
                <svg width="200" height="200" viewBox="0 0 200 200">
                  {(() => {
                    const riskTotal = stats.riskDistribution.reduce((sum, item) => sum + item.value, 0) || 1;
                    let currentAngle = -90; // Start from top
                    
                    return stats.riskDistribution.map((item, index) => {
                      const percentage = (item.value / riskTotal) * 100;
                      const angle = (percentage / 100) * 360;
                      
                      if (item.value === 0) return null;
                      
                      const startAngle = currentAngle;
                      const endAngle = currentAngle + angle;
                      currentAngle = endAngle;
                      
                      const startRad = (startAngle * Math.PI) / 180;
                      const endRad = (endAngle * Math.PI) / 180;
                      
                      const x1 = 100 + 80 * Math.cos(startRad);
                      const y1 = 100 + 80 * Math.sin(startRad);
                      const x2 = 100 + 80 * Math.cos(endRad);
                      const y2 = 100 + 80 * Math.sin(endRad);
                      
                      const largeArc = angle > 180 ? 1 : 0;
                      
                      return (
                        <g key={index}>
                          <path
                            d={`M 100 100 L ${x1} ${y1} A 80 80 0 ${largeArc} 1 ${x2} ${y2} Z`}
                            fill={item.color}
                            stroke="var(--card-bg)"
                            strokeWidth="2"
                          />
                        </g>
                      );
                    });
                  })()}
                  {/* Center circle for donut effect */}
                  <circle cx="100" cy="100" r="50" fill="var(--card-bg)" />
                  <text x="100" y="95" textAnchor="middle" fill="var(--text-primary)" fontSize="24" fontWeight="700">
                    {stats.riskDistribution.reduce((sum, item) => sum + item.value, 0)}
                  </text>
                  <text x="100" y="110" textAnchor="middle" fill="var(--text-secondary)" fontSize="10">
                    Total
                  </text>
                </svg>
              </div>
              
              {/* Legend */}
              <div style={{ flex: 1 }}>
                {stats.riskDistribution.map((item, index) => {
                  const riskTotal = stats.riskDistribution.reduce((sum, i) => sum + i.value, 0);
                  const percentage = riskTotal > 0 
                    ? ((item.value / riskTotal) * 100).toFixed(1) 
                    : 0;
                  return (
                    <div key={index} style={{ display: 'flex', alignItems: 'center', marginBottom: '12px' }}>
                      <div style={{ 
                        width: '16px', 
                        height: '16px', 
                        borderRadius: '4px', 
                        background: item.color,
                        marginRight: '12px',
                        flexShrink: 0
                      }} />
                      <div style={{ flex: 1 }}>
                        <div style={{ fontSize: '14px', fontWeight: '500', color: 'var(--text-primary)' }}>
                          {item.name}
                        </div>
                        <div style={{ fontSize: '12px', color: 'var(--text-secondary)' }}>
                          {item.value} transactions ({percentage}%)
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          </div>
        </div>

        <div className="card">
          <div className="card-header">Transaction Status Breakdown</div>
          <div className="card-body">
            <div style={{ padding: '20px' }}>
              {stats.statusDistribution.map((item, index) => {
                const percentage = ((item.count / stats.totalTransactions) * 100).toFixed(1);
                const colors = {
                  'APPROVED': '#10b981',
                  'PENDING': '#f59e0b',
                  'FLAGGED': '#f59e0b',
                  'BLOCKED': '#ef4444',
                  'REJECTED': '#ef4444',
                  'MANUAL_REVIEW': '#3b82f6',
                };
                return (
                  <div key={index} style={{ 
                    display: 'flex', 
                    justifyContent: 'space-between', 
                    padding: '12px', 
                    marginBottom: '8px',
                    background: 'var(--light-bg)',
                    borderRadius: '6px',
                    border: `2px solid ${colors[item.status] || 'var(--border-color)'}`
                  }}>
                    <span style={{ fontSize: '14px', fontWeight: '500' }}>{item.status}</span>
                    <div>
                      <span style={{ fontSize: '14px', fontWeight: '600', marginRight: '12px' }}>{item.count}</span>
                      <span style={{ fontSize: '12px', color: 'var(--text-secondary)' }}>({percentage}%)</span>
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        </div>
      </div>

      {/* Top Users */}
      <div className="card">
        <div className="card-header">Top Users by Transaction Count</div>
        <div className="card-body">
          <div style={{ overflowX: 'auto' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ 
                  backgroundColor: 'var(--bg-secondary)', 
                  borderBottom: '2px solid var(--border-color)' 
                }}>
                  <th style={{ padding: '12px', textAlign: 'left', fontWeight: '600' }}>Rank</th>
                  <th style={{ padding: '12px', textAlign: 'left', fontWeight: '600' }}>Account ID</th>
                  <th style={{ padding: '12px', textAlign: 'right', fontWeight: '600' }}>Transactions</th>
                  <th style={{ padding: '12px', textAlign: 'right', fontWeight: '600' }}>Total Amount</th>
                </tr>
              </thead>
              <tbody>
                {stats.topUsers.length === 0 ? (
                  <tr>
                    <td colSpan="4" style={{ padding: '40px', textAlign: 'center', color: 'var(--text-secondary)' }}>
                      No transaction data available
                    </td>
                  </tr>
                ) : (
                  stats.topUsers.map((user, index) => (
                    <tr key={user.userId} style={{ borderBottom: '1px solid var(--border-color)' }}>
                      <td style={{ padding: '12px' }}>
                        <span style={{ 
                          display: 'inline-flex',
                          alignItems: 'center',
                          justifyContent: 'center',
                          width: '32px',
                          height: '32px',
                          borderRadius: '50%',
                          background: index === 0 ? '#fbbf24' : index === 1 ? '#94a3b8' : index === 2 ? '#fb923c' : 'var(--light-bg)',
                          color: index < 3 ? 'white' : 'var(--text-primary)',
                          fontWeight: '700',
                          fontSize: '14px'
                        }}>
                          #{index + 1}
                        </span>
                      </td>
                      <td style={{ padding: '12px', fontFamily: 'monospace', fontSize: '13px' }}>
                        {user.userId.substring(0, 12)}...
                      </td>
                      <td style={{ padding: '12px', textAlign: 'right', fontWeight: '600', color: 'var(--primary-color)' }}>
                        {user.count}
                      </td>
                      <td style={{ padding: '12px', textAlign: 'right', fontWeight: '500' }}>
                        {formatCurrency(user.amount)}
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  );
};

export default AdminDashboard;
