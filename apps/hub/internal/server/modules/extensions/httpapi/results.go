package httpapi

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// PostCommandResult implements post_command_result (the invocation's agent): the answer as sent is the service's to check.
func (h *Extensions) PostCommandResult(ctx context.Context, req api.PostCommandResultRequestObject) (api.PostCommandResultResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var ifMatch *int
	if req.Params.IfMatch != nil {
		v, err := versionOf(*req.Params.IfMatch)
		if err != nil {
			return nil, err
		}
		ifMatch = &v
	}
	raw, err := json.Marshal(req.Body)
	if err != nil {
		return nil, err
	}
	posted, err := h.svc.PostResult(ctx, a, req.Params.IdempotencyKey, req.InvocationId, ifMatch, raw)
	if err != nil {
		return nil, err
	}
	msgs, err := h.messages(ctx, []string{posted.MessageID})
	if err != nil {
		return nil, err
	}
	m, ok := msgs[posted.MessageID]
	if !ok {
		return nil, domain.ErrInvocationNotFound
	}
	if posted.Replaced {
		return api.PostCommandResult200JSONResponse(m), nil
	}
	return api.PostCommandResult201JSONResponse(m), nil
}

var errInvalidIfMatch = kernel.Invalid("invalid_if_match", `If-Match must be the result message's version as an entity tag, e.g. "1"`,
	`Read the message (hub read msg_… --json shows its version) and send it quoted.`)

// versionOf reads a message version from an entity tag: "3", W/"3" or a bare 3.
func versionOf(tag string) (int, error) {
	tag = strings.Trim(strings.TrimPrefix(strings.TrimSpace(tag), "W/"), `"`)
	v, err := strconv.Atoi(tag)
	if err != nil || v < 1 {
		return 0, errInvalidIfMatch
	}
	return v, nil
}

// toOutput is a declared output as the API shows it; the two have the same JSON shape.
func toOutput(o *domain.Output) *api.CommandOutput {
	if o == nil {
		return nil
	}
	var out api.CommandOutput
	if b, err := json.Marshal(o); err != nil || json.Unmarshal(b, &out) != nil {
		return nil
	}
	return &out
}

// fromOutput is a declared output as a client sent it, for extmanifest to check.
func fromOutput(o *api.CommandOutput) *extmanifest.Output {
	if o == nil {
		return nil
	}
	var out extmanifest.Output
	if b, err := json.Marshal(o); err != nil || json.Unmarshal(b, &out) != nil {
		return nil
	}
	return &out
}
