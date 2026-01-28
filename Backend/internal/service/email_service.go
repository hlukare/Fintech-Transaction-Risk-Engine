package service

import (
	"fmt"
	"net/smtp"
	"strings"
	"time"
	"go.uber.org/zap"
)

// EmailService handles email notifications with real SMTP
type EmailService struct {
	logger    *zap.Logger
	smtpHost  string
	smtpPort  string
	smtpUser  string
	smtpPass  string
	fromEmail string
}

func NewEmailService(logger *zap.Logger, smtpUser, smtpPass string) *EmailService {
	logger.Info("EmailService initialized", 
		zap.String("smtp_user", smtpUser), 
		zap.Bool("has_password", smtpPass != ""))
	return &EmailService{
		logger:    logger,
		smtpHost:  "smtp.gmail.com",
		smtpPort:  "587",
		smtpUser:  smtpUser,
		smtpPass:  smtpPass,
		fromEmail: smtpUser,
	}
}

type EmailNotification struct {
	To      string
	Subject string
	Body    string
	Type    string // "OTP", "VERIFICATION_LINK", "BLOCKED"
}

func (s *EmailService) SendOTP(email, otp string, purpose string) error {
	subject := fmt.Sprintf("Your OTP Code for %s", purpose)
	body := fmt.Sprintf(`
Hello,

Your OTP code is: %s

This code is valid for 5 minutes.
Time: %s

Please do not share this code with anyone.

Best regards,
Fraud Detection System
`, otp, time.Now().Format("2006-01-02 15:04:05"))

	// Print to terminal for visibility
	fmt.Printf("\n" + strings.Repeat("═", 60) + "\n")
	fmt.Printf("EMAIL NOTIFICATION - %s OTP\n", purpose)
	fmt.Printf(strings.Repeat("═", 60) + "\n")
	fmt.Printf("To: %s\n", email)
	fmt.Printf("Subject: %s\n", subject)
	fmt.Printf(strings.Repeat("-", 60) + "\n")
	fmt.Printf("Your OTP code is: %s\n", otp)
	fmt.Printf("Valid for: 5 minutes\n")
	fmt.Printf("Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf(strings.Repeat("═", 60) + "\n\n")

	// Send actual email only if credentials are configured
	if s.smtpUser != "" && s.smtpPass != "" {
		s.logger.Info("Attempting to send OTP email", zap.String("to", email))
		return s.sendEmail(email, subject, body)
	}
	s.logger.Warn("OTP email not sent - credentials not configured")
	return nil
}

func (s *EmailService) SendVerificationLink(email string, amount int64, link string) error {
	subject := "Transaction Approval Required - Action Needed"
	body := fmt.Sprintf(`
Hello,

Your transaction needs your approval for security reasons.

Amount: ₹%d
Status: FLAGGED for review

Click the link below to review and approve/reject this transaction:
%s

This link expires in 30 minutes.
Time: %s

If you did not initiate this transaction, please reject it immediately.

Best regards,
Fraud Detection System
`, amount, link, time.Now().Format("2006-01-02 15:04:05"))

	// Print to terminal for visibility
	fmt.Printf("\n" + strings.Repeat("═", 60) + "\n")
	fmt.Printf("EMAIL NOTIFICATION - Transaction Approval Required\n")
	fmt.Printf(strings.Repeat("═", 60) + "\n")
	fmt.Printf("To: %s\n", email)
	fmt.Printf("Subject: %s\n", subject)
	fmt.Printf(strings.Repeat("-", 60) + "\n")
	fmt.Printf("Your transaction needs your approval.\n\n")
	fmt.Printf("Amount: ₹%d\n", amount)
	fmt.Printf("Status: FLAGGED for review\n\n")
	fmt.Printf("Click the link below to review and approve/reject:\n")
	fmt.Printf("%s\n\n", link)
	fmt.Printf("Link expires in 30 minutes.\n")
	fmt.Printf("Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf(strings.Repeat("═", 60) + "\n\n")

	// Send actual email only if credentials are configured
	if s.smtpUser != "" && s.smtpPass != "" {
		return s.sendEmail(email, subject, body)
	}
	return nil
}

func (s *EmailService) SendBlockedNotification(email string, amount int64, reasons []string) error {
	subject := fmt.Sprintf("Transaction of ₹%d Has Been Blocked", amount)
	
	reasonsList := ""
	for i, reason := range reasons {
		reasonsList += fmt.Sprintf("%d. %s\n", i+1, reason)
	}
	
	body := fmt.Sprintf(`
Hello,

We've blocked your transaction for security reasons.

Amount: ₹%d
Status: BLOCKED

Reasons:
%s

If this was you, please contact our support team.
Time: %s

Best regards,
Fraud Detection System
`, amount, reasonsList, time.Now().Format("2006-01-02 15:04:05"))

	// Print to terminal for visibility
	fmt.Printf("\n" + strings.Repeat("═", 60) + "\n")
	fmt.Printf("EMAIL NOTIFICATION - Transaction Blocked\n")
	fmt.Printf(strings.Repeat("═", 60) + "\n")
	fmt.Printf("To: %s\n", email)
	fmt.Printf("Subject: %s\n", subject)
	fmt.Printf(strings.Repeat("-", 60) + "\n")
	fmt.Printf("We've blocked your transaction for security reasons.\n\n")
	fmt.Printf("Amount: ₹%d\n", amount)
	fmt.Printf("Status: BLOCKED\n\n")
	fmt.Printf("Reasons:\n")
	for i, reason := range reasons {
		fmt.Printf("%d. %s\n", i+1, reason)
	}
	fmt.Printf("\nIf this was you, please contact support.\n")
	fmt.Printf("Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf(strings.Repeat("═", 60) + "\n\n")

	// Send actual email only if credentials are configured
	if s.smtpUser != "" && s.smtpPass != "" {
		return s.sendEmail(email, subject, body)
	}
	return nil
}

// sendEmail sends an email using SMTP
func (s *EmailService) sendEmail(to, subject, body string) error {
	// Setup authentication
	auth := smtp.PlainAuth("", s.smtpUser, s.smtpPass, s.smtpHost)

	// Compose message
	msg := []byte("To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"\r\n" +
		body + "\r\n")

	// Send email
	addr := s.smtpHost + ":" + s.smtpPort
	err := smtp.SendMail(addr, auth, s.fromEmail, []string{to}, msg)
	if err != nil {
		s.logger.Error("Failed to send email", zap.Error(err), zap.String("to", to))
		return fmt.Errorf("failed to send email: %w", err)
	}

	s.logger.Info("Email sent successfully", zap.String("to", to), zap.String("subject", subject))
	return nil
}

// SendInsufficientBalanceAlert sends an email when account balance is insufficient
func (s *EmailService) SendInsufficientBalanceAlert(email string, currentBalance int64, attemptedAmount int64) error {
	subject := "Insufficient Account Balance - Transaction Failed"
	body := fmt.Sprintf(`
Hello,

Your transaction could not be processed due to insufficient account balance.

Transaction Amount: ₹%d
Current Balance: ₹%d
Shortfall: ₹%d
Status: REJECTED

Please ensure your account has sufficient funds before attempting another transaction.
Time: %s

If you believe this is an error, please contact support.

Best regards,
Fraud Detection System
`, attemptedAmount, currentBalance, attemptedAmount-currentBalance, time.Now().Format("2006-01-02 15:04:05"))

	// Print to terminal for visibility
	fmt.Printf("\n" + strings.Repeat("═", 60) + "\n")
	fmt.Printf("EMAIL NOTIFICATION - Insufficient Balance Alert\n")
	fmt.Printf(strings.Repeat("═", 60) + "\n")
	fmt.Printf("To: %s\n", email)
	fmt.Printf("Subject: %s\n", subject)
	fmt.Printf(strings.Repeat("-", 60) + "\n")
	fmt.Printf("Transaction could not be processed due to insufficient funds.\n\n")
	fmt.Printf("Transaction Amount: ₹%d\n", attemptedAmount)
	fmt.Printf("Current Balance: ₹%d\n", currentBalance)
	fmt.Printf("Shortfall: ₹%d\n", attemptedAmount-currentBalance)
	fmt.Printf("Status: REJECTED\n\n")
	fmt.Printf("Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf(strings.Repeat("═", 60) + "\n\n")

	// Send actual email only if credentials are configured
	if s.smtpUser != "" && s.smtpPass != "" {
		return s.sendEmail(email, subject, body)
	}
	return nil
}

// SendAccountCreatedNotification sends credentials to newly created users
func (s *EmailService) SendAccountCreatedNotification(email, name, password string) error {
	subject := "Welcome - Your Account Has Been Created"
	body := fmt.Sprintf(`
Hello %s,

Your account has been created successfully by an administrator.

Login Credentials:
Email: %s
Password: %s

IMPORTANT: Please login and change your password immediately.

Login Steps:
1. Go to the login page
2. Enter your email and password
3. You will receive an OTP code via email
4. Enter the OTP to complete login

Time: %s

Best regards,
Fraud Detection System
`, name, email, password, time.Now().Format("2006-01-02 15:04:05"))

	// Print to terminal for visibility
	fmt.Printf("\n" + strings.Repeat("═", 60) + "\n")
	fmt.Printf("EMAIL NOTIFICATION - Account Created\n")
	fmt.Printf(strings.Repeat("═", 60) + "\n")
	fmt.Printf("To: %s\n", email)
	fmt.Printf("Subject: %s\n", subject)
	fmt.Printf(strings.Repeat("-", 60) + "\n")
	fmt.Printf("Welcome %s!\n\n", name)
	fmt.Printf("Your account has been created by an administrator.\n\n")
	fmt.Printf("Login Credentials:\n")
	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Password: %s\n", password)
	fmt.Printf("\nIMPORTANT: Please login and change your password immediately.\n")
	fmt.Printf("Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf(strings.Repeat("═", 60) + "\n\n")

	// Send actual email only if credentials are configured
	if s.smtpUser != "" && s.smtpPass != "" {
		return s.sendEmail(email, subject, body)
	}
	return nil
}

// SendAccountRequestApproved sends notification when account request is approved
func (s *EmailService) SendAccountRequestApproved(email, name, accountNo string) error {
	subject := "Account Request Approved"
	
	body := fmt.Sprintf(`
Hello %s,

Great news! Your account creation request has been approved.

Account Details:
Account Number: %s
Status: Active

You can now use this account for transactions.

Time: %s

Best regards,
Fraud Detection System
`, name, accountNo, time.Now().Format("2006-01-02 15:04:05"))

	// Print to terminal for visibility
	fmt.Printf("\n" + strings.Repeat("═", 60) + "\n")
	fmt.Printf("EMAIL NOTIFICATION - Account Request Approved\n")
	fmt.Printf(strings.Repeat("═", 60) + "\n")
	fmt.Printf("To: %s\n", email)
	fmt.Printf("Subject: %s\n", subject)
	fmt.Printf(strings.Repeat("-", 60) + "\n")
	fmt.Printf("Hello %s!\n\n", name)
	fmt.Printf("Your account request has been APPROVED.\n\n")
	fmt.Printf("Account Number: %s\n", accountNo)
	fmt.Printf("Status: Active\n")
	fmt.Printf("Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf(strings.Repeat("═", 60) + "\n\n")

	// Send actual email only if credentials are configured
	if s.smtpUser != "" && s.smtpPass != "" {
		return s.sendEmail(email, subject, body)
	}
	return nil
}

// SendAccountRequestRejected sends notification when account request is rejected
func (s *EmailService) SendAccountRequestRejected(email, name, accountNo, reason string) error {
	subject := "Account Request Rejected"
	
	body := fmt.Sprintf(`
Hello %s,

Unfortunately, your account creation request has been rejected.

Account Number: %s
Status: Rejected
Reason: %s

If you have questions, please contact our support team.

Time: %s

Best regards,
Fraud Detection System
`, name, accountNo, reason, time.Now().Format("2006-01-02 15:04:05"))

	// Print to terminal for visibility
	fmt.Printf("\n" + strings.Repeat("═", 60) + "\n")
	fmt.Printf("EMAIL NOTIFICATION - Account Request Rejected\n")
	fmt.Printf(strings.Repeat("═", 60) + "\n")
	fmt.Printf("To: %s\n", email)
	fmt.Printf("Subject: %s\n", subject)
	fmt.Printf(strings.Repeat("-", 60) + "\n")
	fmt.Printf("Hello %s!\n\n", name)
	fmt.Printf("Your account request has been REJECTED.\n\n")
	fmt.Printf("Account Number: %s\n", accountNo)
	fmt.Printf("Reason: %s\n", reason)
	fmt.Printf("Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf(strings.Repeat("═", 60) + "\n\n")

	// Send actual email only if credentials are configured
	if s.smtpUser != "" && s.smtpPass != "" {
		return s.sendEmail(email, subject, body)
	}
	return nil
}

// GetNotificationDetails returns email notification details for API response
func (s *EmailService) GetNotificationDetails(notifType string, data map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{
		"notification_sent": true,
		"notification_type": notifType,
		"sent_at":           time.Now().UTC().Format(time.RFC3339),
	}

	for k, v := range data {
		result[k] = v
	}

	return result
}
