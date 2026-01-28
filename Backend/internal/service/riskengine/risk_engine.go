package riskengine

import (
	"context"
	"fraud-detection-engine/internal/domain"
)

type RiskEngine struct {
	rules []domain.Rule
}

func NewRiskEngine() *RiskEngine {
	return &RiskEngine{
		rules: make([]domain.Rule, 0),
	}
}

func (re *RiskEngine) AddRule(rule domain.Rule) {
	re.rules = append(re.rules, rule)
}

func (re *RiskEngine) EvaluateTransaction(ctx context.Context, txn *domain.Transaction, userContext *domain.UserContext) (int, []domain.RuleResult, string) {
	totalScore := 0
	var results []domain.RuleResult
	riskLevel := "LOW"

	for _, rule := range re.rules {
		result, err := rule.Evaluate(ctx, txn, userContext)
		if err != nil {
			continue
		}
		if result != nil {
			results = append(results, *result)
			totalScore += int(result.Score)
		}
	}

	if totalScore >= 70 {
		riskLevel = "HIGH"
	} else if totalScore >= 40 {
		riskLevel = "MEDIUM"
	}

	return totalScore, results, riskLevel
}
