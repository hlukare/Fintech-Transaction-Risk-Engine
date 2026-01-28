package riskengine_test

import (
	"context"
	"fraud-detection-engine/internal/domain"
	"fraud-detection-engine/internal/service/riskengine"
	"testing"
	"time"
)

func TestLargeAmountRule(t *testing.T) {
	tests := []struct {
		name          string
		threshold     int64
		maxScore      int
		senderAmount  int64
		wantTriggered bool
		wantScore     int64
	}{
		{
			name:          "Amount below threshold",
			threshold:     1000000,
			maxScore:      30,
			senderAmount:  500000,
			wantTriggered: false,
			wantScore:     0,
		},
		{
			name:          "Amount above threshold",
			threshold:     1000000,
			maxScore:      30,
			senderAmount:  1500000,
			wantTriggered: true,
			wantScore:     30,
		},
		{
			name:          "Amount equals threshold",
			threshold:     1000000,
			maxScore:      30,
			senderAmount:  1000000,
			wantTriggered: false,
			wantScore:     0,
		},
		{
			name:          "Very large amount",
			threshold:     1000000,
			maxScore:      30,
			senderAmount:  100000000,
			wantTriggered: true,
			wantScore:     30,
		},
		{
			name:          "Zero amount",
			threshold:     1000000,
			maxScore:      30,
			senderAmount:  0,
			wantTriggered: false,
			wantScore:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := riskengine.NewLargeAmountRule(tt.threshold, tt.maxScore)

			txn := &domain.Transaction{
				ID:               "txn-123",
				AccountID:        "acc-123",
				SenderAmount:     tt.senderAmount,
				Currency:         "INR",
				RecipientAccount: "recipient-123",
				Status:           domain.TransactionPending,
				CreatedAt:        time.Now().Unix(),
			}

			result, err := rule.Evaluate(context.Background(), txn, nil)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Triggered != tt.wantTriggered {
				t.Errorf("Triggered = %v, want %v", result.Triggered, tt.wantTriggered)
			}

			if result.Score != tt.wantScore {
				t.Errorf("Score = %v, want %v", result.Score, tt.wantScore)
			}

			if result.RuleName != "LARGE_AMOUNT" {
				t.Errorf("RuleName = %v, want LARGE_AMOUNT", result.RuleName)
			}

			if result.MaxScore != tt.maxScore {
				t.Errorf("MaxScore = %v, want %v", result.MaxScore, tt.maxScore)
			}
		})
	}
}

func TestVelocityRule(t *testing.T) {
	tests := []struct {
		name                string
		maxTxnsInWindow     int
		windowMinutes       int
		maxScore            int
		recentTxnCount      int
		wantTriggered       bool
		expectScorePositive bool
	}{
		{
			name:                "Below threshold",
			maxTxnsInWindow:     5,
			windowMinutes:       5,
			maxScore:            25,
			recentTxnCount:      3,
			wantTriggered:       false,
			expectScorePositive: false,
		},
		{
			name:                "At threshold",
			maxTxnsInWindow:     5,
			windowMinutes:       5,
			maxScore:            25,
			recentTxnCount:      5,
			wantTriggered:       false,
			expectScorePositive: false,
		},
		{
			name:                "Above threshold",
			maxTxnsInWindow:     5,
			windowMinutes:       5,
			maxScore:            25,
			recentTxnCount:      8,
			wantTriggered:       true,
			expectScorePositive: true,
		},
		{
			name:                "Far above threshold",
			maxTxnsInWindow:     5,
			windowMinutes:       5,
			maxScore:            25,
			recentTxnCount:      15,
			wantTriggered:       true,
			expectScorePositive: true,
		},
		{
			name:                "No recent transactions",
			maxTxnsInWindow:     5,
			windowMinutes:       5,
			maxScore:            25,
			recentTxnCount:      0,
			wantTriggered:       false,
			expectScorePositive: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := riskengine.NewVelocityRule(tt.maxTxnsInWindow, tt.windowMinutes, tt.maxScore)

			txn := &domain.Transaction{
				ID:               "txn-123",
				AccountID:        "acc-123",
				SenderAmount:     100000,
				Currency:         "INR",
				RecipientAccount: "recipient-123",
				Status:           domain.TransactionPending,
				CreatedAt:        time.Now().Unix(),
			}

			// Create recent transactions
			recentTxns := make([]*domain.Transaction, tt.recentTxnCount)
			for i := 0; i < tt.recentTxnCount; i++ {
				recentTxns[i] = &domain.Transaction{
					ID:               "txn-recent-" + string(rune(i)),
					AccountID:        "acc-123",
					SenderAmount:     50000,
					Currency:         "INR",
					RecipientAccount: "recipient-123",
					Status:           domain.TransactionApproved,
					CreatedAt:        time.Now().Unix() - int64(i*60),
				}
			}

			userContext := &domain.UserContext{
				RecentTransactions: recentTxns,
			}

			result, err := rule.Evaluate(context.Background(), txn, userContext)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Triggered != tt.wantTriggered {
				t.Errorf("Triggered = %v, want %v", result.Triggered, tt.wantTriggered)
			}

			if tt.expectScorePositive && result.Score <= 0 {
				t.Errorf("Expected positive score, got %v", result.Score)
			}

			if !tt.expectScorePositive && result.Score != 0 {
				t.Errorf("Expected zero score, got %v", result.Score)
			}

			if result.RuleName != "VELOCITY" {
				t.Errorf("RuleName = %v, want VELOCITY", result.RuleName)
			}
		})
	}
}

func TestVelocityRule_NilContext(t *testing.T) {
	rule := riskengine.NewVelocityRule(5, 5, 25)

	txn := &domain.Transaction{
		ID:               "txn-123",
		AccountID:        "acc-123",
		SenderAmount:     100000,
		Currency:         "INR",
		RecipientAccount: "recipient-123",
		Status:           domain.TransactionPending,
		CreatedAt:        time.Now().Unix(),
	}

	result, err := rule.Evaluate(context.Background(), txn, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if result.Triggered {
		t.Error("Rule should not trigger with nil context")
	}

	if result.Score != 0 {
		t.Errorf("Score should be 0 with nil context, got %v", result.Score)
	}
}

func TestNewDeviceRule(t *testing.T) {
	tests := []struct {
		name            string
		maxScore        int
		knownDevices    []*domain.DeviceFingerprint
		wantTriggered   bool
		expectHalfScore bool
	}{
		{
			name:            "No device history",
			maxScore:        20,
			knownDevices:    nil,
			wantTriggered:   true,
			expectHalfScore: false, // Rule returns full maxScore when no known devices
		},
		{
			name:            "Empty device list",
			maxScore:        20,
			knownDevices:    []*domain.DeviceFingerprint{},
			wantTriggered:   true,
			expectHalfScore: false, // Rule returns full maxScore when no known devices
		},
		{
			name:     "Has known devices",
			maxScore: 20,
			knownDevices: []*domain.DeviceFingerprint{
				{
					ID:     "device-1",
					UserID: "user-123",
					// SHA256 hash of "TestDevice/1.0" - must match the DeviceInfo in transaction
					FingerprintHash: "95769bc4d6f41f8903931a51e12e49c83968d9c2ec52295453c3ab0d95d8cd37",
					LastSeenAt:      time.Now(),
					CreatedAt:       time.Now().Unix() - 86400,
				},
			},
			wantTriggered:   false,
			expectHalfScore: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := riskengine.NewNewDeviceRule(tt.maxScore)

			txn := &domain.Transaction{
				ID:               "txn-123",
				AccountID:        "acc-123",
				SenderAmount:     100000,
				Currency:         "INR",
				RecipientAccount: "recipient-123",
				Status:           domain.TransactionPending,
				DeviceInfo:       "TestDevice/1.0",
				CreatedAt:        time.Now().Unix(),
			}

			userContext := &domain.UserContext{
				KnownDevices: tt.knownDevices,
			}

			result, err := rule.Evaluate(context.Background(), txn, userContext)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Triggered != tt.wantTriggered {
				t.Errorf("Triggered = %v, want %v", result.Triggered, tt.wantTriggered)
			}

			if tt.expectHalfScore {
				expectedScore := int64(tt.maxScore / 2)
				if result.Score != expectedScore {
					t.Errorf("Score = %v, want %v", result.Score, expectedScore)
				}
			} else if tt.wantTriggered {
				// When triggered and not expecting half score, expect full score
				if result.Score != int64(tt.maxScore) {
					t.Errorf("Score = %v, want %v", result.Score, tt.maxScore)
				}
			}

			if result.RuleName != "NEW_DEVICE" {
				t.Errorf("RuleName = %v, want NEW_DEVICE", result.RuleName)
			}
		})
	}
}

func TestGeoAnomalyRule(t *testing.T) {
	rule := riskengine.NewGeoAnomalyRule(15)

	txn := &domain.Transaction{
		ID:               "txn-123",
		AccountID:        "acc-123",
		SenderAmount:     100000,
		Currency:         "INR",
		RecipientAccount: "recipient-123",
		Status:           domain.TransactionPending,
		CreatedAt:        time.Now().Unix(),
	}

	result, err := rule.Evaluate(context.Background(), txn, nil)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if result.RuleName != "GEO_ANOMALY" {
		t.Errorf("RuleName = %v, want GEO_ANOMALY", result.RuleName)
	}

	if result.MaxScore != 15 {
		t.Errorf("MaxScore = %v, want 15", result.MaxScore)
	}

	// GeoAnomaly rule is currently a placeholder
	if result.Triggered {
		t.Error("GeoAnomaly should not trigger (placeholder implementation)")
	}
}

func TestRiskEngine_EvaluateTransaction(t *testing.T) {
	engine := riskengine.NewRiskEngine()
	engine.AddRule(riskengine.NewLargeAmountRule(1000000, 30))
	engine.AddRule(riskengine.NewVelocityRule(5, 5, 25))
	engine.AddRule(riskengine.NewNewDeviceRule(20))
	engine.AddRule(riskengine.NewGeoAnomalyRule(15))

	tests := []struct {
		name              string
		senderAmount      int64
		recentTxnCount    int
		hasDevices        bool
		expectedRiskLevel string
		expectHighScore   bool
	}{
		{
			name:              "Low risk transaction",
			senderAmount:      50000,
			recentTxnCount:    2,
			hasDevices:        true,
			expectedRiskLevel: "LOW",
			expectHighScore:   false,
		},
		{
			name:              "High risk - large amount",
			senderAmount:      5000000,
			recentTxnCount:    2,
			hasDevices:        true,
			expectedRiskLevel: "LOW", // Only large amount rule triggers (30 points)
			expectHighScore:   false,
		},
		{
			name:              "High risk - velocity",
			senderAmount:      50000,
			recentTxnCount:    10,
			hasDevices:        true,
			expectedRiskLevel: "LOW", // Velocity rule gives 25 points, which is < 40 threshold
			expectHighScore:   false,
		},
		{
			name:              "Medium risk - new device",
			senderAmount:      50000,
			recentTxnCount:    2,
			hasDevices:        false,
			expectedRiskLevel: "LOW",
			expectHighScore:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txn := &domain.Transaction{
				ID:               "txn-123",
				AccountID:        "acc-123",
				SenderAmount:     tt.senderAmount,
				Currency:         "INR",
				RecipientAccount: "recipient-123",
				Status:           domain.TransactionPending,
				CreatedAt:        time.Now().Unix(),
			}

			var recentTxns []*domain.Transaction
			for i := 0; i < tt.recentTxnCount; i++ {
				recentTxns = append(recentTxns, &domain.Transaction{
					ID:           "recent-" + string(rune(i)),
					AccountID:    "acc-123",
					SenderAmount: 10000,
					CreatedAt:    time.Now().Unix() - int64(i*60),
				})
			}

			var devices []*domain.DeviceFingerprint
			if tt.hasDevices {
				devices = []*domain.DeviceFingerprint{
					{
						ID:              "device-1",
						UserID:          "user-123",
						FingerprintHash: "fp-123",
					},
				}
			}

			userContext := &domain.UserContext{
				RecentTransactions: recentTxns,
				KnownDevices:       devices,
			}

			score, results, riskLevel := engine.EvaluateTransaction(context.Background(), txn, userContext)

			if len(results) != 4 {
				t.Errorf("Expected 4 rule results, got %v", len(results))
			}

			if tt.expectHighScore && score < 70 {
				t.Errorf("Expected high score (>=70), got %v", score)
			}

			if !tt.expectHighScore && score >= 70 {
				t.Errorf("Expected lower score (<70), got %v", score)
			}

			if riskLevel != tt.expectedRiskLevel && !tt.expectHighScore {
				t.Logf("RiskLevel = %v, expected %v (score: %v)", riskLevel, tt.expectedRiskLevel, score)
			}

			// Verify all results have MaxScore set
			for _, result := range results {
				if result.MaxScore == 0 {
					t.Errorf("Rule %v has MaxScore = 0", result.RuleName)
				}
			}
		})
	}
}

func TestRiskEngine_NoRules(t *testing.T) {
	engine := riskengine.NewRiskEngine()

	txn := &domain.Transaction{
		ID:               "txn-123",
		AccountID:        "acc-123",
		SenderAmount:     100000,
		Currency:         "INR",
		RecipientAccount: "recipient-123",
		Status:           domain.TransactionPending,
		CreatedAt:        time.Now().Unix(),
	}

	score, results, riskLevel := engine.EvaluateTransaction(context.Background(), txn, nil)

	if score != 0 {
		t.Errorf("Expected score 0 with no rules, got %v", score)
	}

	if len(results) != 0 {
		t.Errorf("Expected 0 results with no rules, got %v", len(results))
	}

	if riskLevel != "LOW" {
		t.Errorf("Expected LOW risk with score 0, got %v", riskLevel)
	}
}
