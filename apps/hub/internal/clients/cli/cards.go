package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const cardFlagUsage = "attach a card from the catalog: <type>[@<version>]=@<file.json>, or <type>=- to read its JSON " +
	"from stdin (then the text goes in the arguments). Repeatable, up to 5. e.g. --card facts=@pr.json"

// readCards turns --card values ("facts=@pr.json", "facts@1=-") into the cards to post. Without a version it is the
// newest one this hub binary knows. It reports whether a card took stdin, which then can't also hold the text.
func readCards(values []string, stdin io.Reader) (out *[]client.CardInput, usedStdin bool, err error) {
	if len(values) == 0 {
		return nil, false, nil
	}
	list := make([]client.CardInput, 0, len(values))
	for _, v := range values {
		key, source, ok := strings.Cut(v, "=")
		if !ok || key == "" || source != "-" && !strings.HasPrefix(source, "@") {
			return nil, false, cardUsage("--card " + v + " needs <type>=@<file.json> or <type>=-")
		}
		cardType, version, err := cardKey(key)
		if err != nil {
			return nil, false, err
		}
		var raw []byte
		if source == "-" {
			if usedStdin {
				return nil, false, cardUsage("only one --card can read stdin")
			}
			usedStdin = true
			raw, err = io.ReadAll(io.LimitReader(stdin, 1<<20))
		} else {
			raw, err = os.ReadFile(strings.TrimPrefix(source, "@"))
		}
		if err != nil {
			return nil, false, cardUsage(fmt.Sprintf("--card %s: %v", key, err))
		}
		if !json.Valid(raw) {
			return nil, false, cardUsage(fmt.Sprintf("--card %s: the data is not valid JSON", key))
		}
		c := client.CardInput{Type: cardType, Version: version}
		if err := c.Data.UnmarshalJSON(raw); err != nil {
			return nil, false, err
		}
		list = append(list, c)
	}
	return &list, usedStdin, nil
}

// cardKey parses "facts" or "facts@1".
func cardKey(key string) (string, int, error) {
	cardType, v, versioned := strings.Cut(key, "@")
	if !versioned {
		return cardType, max(cards.Latest(cardType), 1), nil // an unknown type: the hub says which ones it has
	}
	version, err := strconv.Atoi(v)
	if err != nil || version < 1 {
		return "", 0, cardUsage("--card " + key + ": the version must be a number, e.g. facts@1")
	}
	return cardType, version, nil
}

func cardUsage(msg string) error {
	return &exitError{
		code: ExitUsage, msg: msg,
		hint: "card types: " + strings.Join(slices.DeleteFunc(cards.Keys(), cards.HubOnly), ", ") + "; e.g. hub reply msg_… \"PR is up\" --card facts=@pr.json (see hub skill)",
	}
}

// postText is the message text for post, reply and dm: from the arguments, or from stdin unless a card read it.
func postText(args []string, stdin io.Reader, cardsUsedStdin bool) (string, error) {
	if cardsUsedStdin && (len(args) == 0 || len(args) == 1 && args[0] == "-") {
		return "", &exitError{
			code: ExitUsage, msg: "a card read stdin, so the message text must be in the arguments",
			hint: "e.g. hub reply msg_… \"PR is up\" --card facts=- < pr.json",
		}
	}
	if cardsUsedStdin {
		return messageText(args, strings.NewReader(""))
	}
	return messageText(args, stdin)
}

// writeCards prints a message's cards (their text version from the hub) below its body, indented like it.
func writeCards(w io.Writer, cs *[]client.Card) {
	if cs == nil {
		return
	}
	for _, c := range *cs {
		writeCardText(w, c.Text)
	}
}

func writeCardText(w io.Writer, text string) {
	if text == "" {
		return // a card with nothing to add to its body (an external event without a URL)
	}
	_, _ = fmt.Fprintln(w)
	for _, line := range strings.Split(text, "\n") {
		_, _ = fmt.Fprintln(w, "  "+line)
	}
}

// writeEventCards prints the cards of a message.posted event, whose payload holds their data as stored; the text
// version comes from the catalog in this binary.
func writeEventCards(w io.Writer, payload map[string]any) {
	raw, err := json.Marshal(payload["cards"])
	if err != nil {
		return
	}
	var cs []cards.Card
	if json.Unmarshal(raw, &cs) != nil {
		return
	}
	for _, c := range cs {
		writeCardText(w, cards.Text(c))
	}
}
