package estimator

import (
	"fmt"
	"strings"
	"time"
)

type Level string
type WorkType string
type Usage string

type channelMessages struct {
	tgID     int64
	title    string
	messages []channelMessage
}

// channelMessage is one message as the evaluator prompt expects it. Id is the
// real messages.id so the returned source_message_ids can be joined back.
type channelMessage struct {
	Id   string `json:"id"`
	Date string `json:"date"`
	Text string `json:"text"`

	// at is the parsed date, used to derive the observed window. Unexported so
	// it stays out of the payload sent to the model.
	at time.Time
}

// channelInput is the envelope documented in the channel evaluator prompt.
type channelInput struct {
	WindowDays int              `json:"window_days"`
	Messages   []channelMessage `json:"messages"`
}

func (chi channelInput) messagesToMarkdown() string {
	var b strings.Builder

	b.WriteString("# Channel input\n\n")
	fmt.Fprintf(&b, "- Window days: %d\\n\\n", chi.WindowDays)
	b.WriteString("## Messages:")

	for _, message := range chi.Messages {
		fence := markdownFence(message.Text)

		fmt.Fprintf(
			&b,
			"### Message `%s`\n\n",
			escapeInlineCode(message.Id),
		)
		fmt.Fprintf(
			&b,
			"- Date: `%s`\n\n",
			escapeInlineCode(message.Date),
		)

		fmt.Fprintf(&b, "%stext\n", fence)
		b.WriteString(message.Text)
		if !strings.HasSuffix(message.Text, "\n") {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%s\n\n", fence)
	}
	return b.String()
}

func escapeInlineCode(value string) string {
	return strings.ReplaceAll(value, "`", "'")
}
