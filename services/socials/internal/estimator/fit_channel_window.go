package estimator

import "math"

// fitChannelWindow returns the messages to send (newest first, trimmed to the
// char budget) and the window they actually cover. When nothing is trimmed the
// nominal window is returned: a quiet stretch at the start of the window is
// real signal, not missing data. When the tail is trimmed the observed span is
// returned so per-week rates stay honest.
func fitChannelWindow(messages []channelMessage, nominalDays int) ([]channelMessage, int) {
	if len(messages) == 0 {
		return nil, nominalDays
	}

	used := 0
	sent := make([]channelMessage, 0, len(messages))
	for _, m := range messages {
		cost := len(m.Text) + len(m.Id) + len(m.Date) + channelMessageOverhead
		if len(sent) > 0 && used+cost > channelCharBudget {
			break
		}
		used += cost
		sent = append(sent, m)
	}

	if len(sent) == len(messages) {
		return sent, nominalDays
	}

	// messages are newest first, so the span runs from the last kept to the first
	span := sent[0].at.Sub(sent[len(sent)-1].at)
	days := int(math.Ceil(span.Hours() / 24))
	if days < 1 {
		days = 1
	}
	if days > nominalDays {
		days = nominalDays
	}

	return sent, days
}
