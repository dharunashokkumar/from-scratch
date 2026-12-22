// Package notify sends order messages through any Notifier.
package notify

import "errors"

// Notifier is anything that can send a message to someone.
type Notifier interface {
	Notify(to, msg string) error
}

// ErrTooLong is returned by SMSNotifier for messages longer than its Limit.
var ErrTooLong = errors.New("sms: message too long")

// EmailNotifier is a fake email sender.
type EmailNotifier struct {
	Sent []string
}

// Notify records the email.
func (e *EmailNotifier) Notify(to, msg string) error {
	e.Sent = append(e.Sent, to+": "+msg)
	return nil
}

// SMSNotifier is a fake SMS sender with a length limit.
type SMSNotifier struct {
	Limit int
	Sent  []string
}

// Notify records the SMS or returns ErrTooLong.
func (s *SMSNotifier) Notify(to, msg string) error {
	if len(msg) > s.Limit {
		return ErrTooLong
	}
	s.Sent = append(s.Sent, to+": "+msg)
	return nil
}

// Broadcast sends msg through every notifier and collects errors.
func Broadcast(ns []Notifier, to, msg string) (sent int, errs []error) {
	for _, n := range ns {
		if err := n.Notify(to, msg); err != nil {
			errs = append(errs, err)
			continue
		}
		sent++
	}
	return sent, errs
}

// FindNotifier returns a ready notifier for kind, or nil.
func FindNotifier(kind string) Notifier {
	switch kind {
	case "email":
		return &EmailNotifier{}
	case "sms":
		return &SMSNotifier{Limit: 160}
	}
	return nil
}
