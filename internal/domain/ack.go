package domain

import "time"

type Acknowledgement struct {
	AlertID string
	Actor   string
	At      time.Time
	Channel string
	Comment string
}

func (a Acknowledgement) Valid() bool {
	return a.AlertID != "" && a.Actor != "" && !a.At.IsZero() && a.Channel != ""
}

func (a Acknowledgement) Label() string {
	return a.Actor + " via " + a.Channel
}

func (a Acknowledgement) IsRecent(now time.Time, limit time.Duration) bool {
	return a.Valid() && !a.At.After(now) && now.Sub(a.At) <= limit
}

func (a Acknowledgement) ChannelKnown() bool {
	switch a.Channel {
	case "radio", "mobile", "console":
		return true
	default:
		return false
	}
}
