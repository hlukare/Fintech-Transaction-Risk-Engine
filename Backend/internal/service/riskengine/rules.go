package riskengine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"fraud-detection-engine/internal/domain"
	"fraud-detection-engine/pkg/utils"
)

type LargeAmountRule struct {
	threshold int64 // Amount in INR
	maxScore  int
}

func NewLargeAmountRule(threshold int64, maxScore int) *LargeAmountRule {
	return &LargeAmountRule{
		threshold: threshold,
		maxScore:  maxScore,
	}
}

func (r *LargeAmountRule) Evaluate(ctx context.Context, txn *domain.Transaction, userContext *domain.UserContext) (*domain.RuleResult, error) {
	result := &domain.RuleResult{
		RuleName:  "LARGE_AMOUNT",
		Score:     0,
		MaxScore:  r.maxScore,
		Triggered: false,
		Reason:    "",
	}

	if txn.SenderAmount > r.threshold {
		result.Score = int64(r.maxScore)
		result.Triggered = true
		result.Reason = "Transaction amount exceeds threshold"
	}

	return result, nil
}

type VelocityRule struct {
	maxTransactionsInWindow int
	windowMinutes           int
	maxScore                int
}

func NewVelocityRule(maxTransactionsInWindow int, windowMinutes int, maxScore int) *VelocityRule {
	return &VelocityRule{
		maxTransactionsInWindow: maxTransactionsInWindow,
		windowMinutes:           windowMinutes,
		maxScore:                maxScore,
	}
}

func (r *VelocityRule) Evaluate(ctx context.Context, txn *domain.Transaction, userContext *domain.UserContext) (*domain.RuleResult, error) {
	result := &domain.RuleResult{
		RuleName:  "VELOCITY",
		Score:     0,
		MaxScore:  r.maxScore,
		Triggered: false,
		Reason:    "",
	}

	if userContext == nil || userContext.RecentTransactions == nil {
		return result, nil
	}

	count := len(userContext.RecentTransactions)
	if count > r.maxTransactionsInWindow {
		score := (count - r.maxTransactionsInWindow) * (r.maxScore / r.maxTransactionsInWindow)
		if score > r.maxScore {
			score = r.maxScore
		}
		result.Score = int64(score)
		result.Triggered = true
		result.Reason = "Multiple transactions detected in short time window"
	}

	return result, nil
}

type NewDeviceRule struct {
	maxScore int
}

func NewNewDeviceRule(maxScore int) *NewDeviceRule {
	return &NewDeviceRule{
		maxScore: maxScore,
	}
}

func (r *NewDeviceRule) Evaluate(ctx context.Context, txn *domain.Transaction, userContext *domain.UserContext) (*domain.RuleResult, error) {
	result := &domain.RuleResult{
		RuleName:  "NEW_DEVICE",
		Score:     0,
		MaxScore:  r.maxScore,
		Triggered: false,
		Reason:    "",
	}

	// Check if transaction has device info
	if txn.DeviceInfo == "" {
		result.Reason = "No device information in transaction"
		return result, nil
	}

	// Check if user has any known devices
	if userContext == nil || userContext.KnownDevices == nil || len(userContext.KnownDevices) == 0 {
		result.Score = int64(r.maxScore)
		result.Triggered = true
		result.Reason = "No known devices for user"
		return result, nil
	}

	// Generate hash of transaction device
	txnDeviceHash := generateDeviceHash(txn.DeviceInfo)

	// Check if device hash matches any known device
	for _, knownDevice := range userContext.KnownDevices {
		if knownDevice.FingerprintHash == txnDeviceHash {
			result.Reason = "Device matches known device"
			return result, nil
		}
	}

	// Device not found in known devices
	result.Score = int64(r.maxScore)
	result.Triggered = true
	result.Reason = "Transaction from new/unknown device"
	return result, nil
}

type GeoAnomalyRule struct {
	maxScore int
}

func NewGeoAnomalyRule(maxScore int) *GeoAnomalyRule {
	return &GeoAnomalyRule{
		maxScore: maxScore,
	}
}

func (r *GeoAnomalyRule) Evaluate(ctx context.Context, txn *domain.Transaction, userContext *domain.UserContext) (*domain.RuleResult, error) {
	result := &domain.RuleResult{
		RuleName:  "GEO_ANOMALY",
		Score:     0,
		MaxScore:  r.maxScore,
		Triggered: false,
		Reason:    "",
	}

	// Check if transaction has location data
	if txn.TransactionLatitude == nil || txn.TransactionLongitude == nil {
		result.Reason = "No location data in transaction"
		return result, nil
	}

	// Check if user has registration location
	if userContext == nil || userContext.User == nil ||
		userContext.User.RegistrationLatitude == nil || userContext.User.RegistrationLongitude == nil {
		result.Reason = "No registration location for user"
		return result, nil
	}

	// Calculate distance using Haversine formula
	distance := utils.Haversine(
		*userContext.User.RegistrationLatitude,
		*userContext.User.RegistrationLongitude,
		*txn.TransactionLatitude,
		*txn.TransactionLongitude,
	)

	// Flag if distance is greater than 100km
	if distance > 100.0 {
		result.Score = int64(r.maxScore)
		result.Triggered = true
		result.Reason = "Transaction location significantly different from registration location"
		return result, nil
	}

	result.Reason = "Transaction location within acceptable range"
	return result, nil
}

// DynamicAmountRule checks if transaction amount is significantly higher than user's average
// This uses the account aggregate fields to dynamically determine suspicious amounts
type DynamicAmountRule struct {
	accountRepo       domain.AccountRepository
	multiplier        float64 // e.g., 2.0 means flag if transaction is 2x the average
	maxScore          int
	fallbackThreshold int64 // Used if no aggregate exists (e.g., 100000 INR = 1 lakh)
}

func NewDynamicAmountRule(accountRepo domain.AccountRepository, multiplier float64, maxScore int, fallbackThreshold int64) *DynamicAmountRule {
	return &DynamicAmountRule{
		accountRepo:       accountRepo,
		multiplier:        multiplier,
		maxScore:          maxScore,
		fallbackThreshold: fallbackThreshold,
	}
}

func (r *DynamicAmountRule) Evaluate(ctx context.Context, txn *domain.Transaction, userContext *domain.UserContext) (*domain.RuleResult, error) {
	result := &domain.RuleResult{
		RuleName:  "DYNAMIC_LARGE_AMOUNT",
		Score:     0,
		MaxScore:  r.maxScore,
		Triggered: false,
		Reason:    "",
	}

	// Get account with aggregate fields
	account, err := r.accountRepo.GetByID(ctx, txn.AccountID)

	var threshold int64

	if err != nil {
		// If account fetch fails, use fallback threshold
		threshold = r.fallbackThreshold
		result.Reason = "Error retrieving account, using fallback threshold"
	} else if account.TransactionCount == 0 || account.LastUpdated == nil {
		// If no transaction history exists, use fallback threshold
		threshold = r.fallbackThreshold
		result.Reason = "Using fallback threshold (no transaction history)"
	} else {
		// Calculate dynamic threshold based on average
		threshold = int64(float64(account.AggAmount) * r.multiplier)
		result.Reason = fmt.Sprintf("Dynamic threshold: agg_amount=%d, count=%d, threshold=%d (2x avg)", 
			account.AggAmount, account.TransactionCount, threshold)
	}

	// Check if transaction exceeds threshold
	if txn.SenderAmount > threshold {
		result.Score = int64(r.maxScore)
		result.Triggered = true
		if account != nil && account.TransactionCount > 0 {
			result.Reason = "Transaction amount significantly exceeds average transaction pattern"
		} else {
			result.Reason = "Transaction amount exceeds fallback threshold"
		}
	}

	return result, nil
}

// generateDeviceHash creates a SHA256 hash of the device info
func generateDeviceHash(deviceInfo string) string {
	if deviceInfo == "" {
		return ""
	}
	hash := sha256.Sum256([]byte(deviceInfo))
	return hex.EncodeToString(hash[:])
}
