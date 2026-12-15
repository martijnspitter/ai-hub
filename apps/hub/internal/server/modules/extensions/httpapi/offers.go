package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

// ListHubExtensions implements list_hub_extensions (admins).
func (h *Extensions) ListHubExtensions(ctx context.Context, _ api.ListHubExtensionsRequestObject) (api.ListHubExtensionsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	exts, err := h.svc.HubExtensions(ctx, a)
	if err != nil {
		return nil, err
	}
	out := api.ListHubExtensions200JSONResponse{Data: make([]api.HubExtension, len(exts))}
	for i, e := range exts {
		out.Data[i] = toHubExtension(e)
	}
	return out, nil
}

// OfferExtension implements offer_extension (admins).
func (h *Extensions) OfferExtension(ctx context.Context, req api.OfferExtensionRequestObject) (api.OfferExtensionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	m, prompts := toOffer(*req.Body)
	e, err := h.svc.Offer(ctx, a, req.Params.IdempotencyKey, m, prompts)
	if err != nil {
		return nil, err
	}
	return api.OfferExtension201JSONResponse(toHubExtension(e)), nil
}

// WithdrawExtension implements withdraw_extension (admins).
func (h *Extensions) WithdrawExtension(ctx context.Context, req api.WithdrawExtensionRequestObject) (api.WithdrawExtensionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.Withdraw(ctx, a, req.Params.IdempotencyKey, req.ExtensionId); err != nil {
		return nil, err
	}
	return api.WithdrawExtension204Response{}, nil
}

// SetCommandEnabled implements set_command_enabled (admins).
func (h *Extensions) SetCommandEnabled(ctx context.Context, req api.SetCommandEnabledRequestObject) (api.SetCommandEnabledResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	e, err := h.svc.SetEnabled(ctx, a, req.Params.IdempotencyKey, req.ExtensionId, req.CommandId, req.Body.Enabled)
	if err != nil {
		return nil, err
	}
	return api.SetCommandEnabled200JSONResponse(toHubExtension(e)), nil
}

// toOffer splits an offer into the manifest the hub checks as the CLI does and the prompts by command id.
func toOffer(r api.OfferExtensionRequest) (extmanifest.Manifest, map[string]string) {
	m := extmanifest.Manifest{ID: r.Id, Name: r.Name, Version: r.Version}
	if r.MinHubVersion != nil {
		m.MinHubVersion = *r.MinHubVersion
	}
	prompts := map[string]string{}
	for _, c := range r.Commands {
		m.Commands = append(m.Commands, extmanifest.Command{
			ID: c.Id, Kind: string(c.Kind), Title: c.Title, Description: c.Description, Effects: string(c.Effects), Args: toManifestArgs(c.Args),
			Output: fromOutput(c.Output),
		})
		prompts[c.Id] = c.Prompt
	}
	return m, prompts
}

func toHubExtension(e app.HubExtension) api.HubExtension {
	out := api.HubExtension{Id: e.ID, Name: e.Name, Version: e.Version, Default: e.Default, OfferedAt: e.OfferedAt, Commands: make([]api.HubCommand, len(e.Commands))}
	if e.MinHubVersion != "" {
		out.MinHubVersion = &e.MinHubVersion
	}
	if e.OfferedBy != "" {
		out.OfferedBy = &e.OfferedBy
	}
	for i, c := range e.Commands {
		out.Commands[i] = api.HubCommand{
			Id: c.Command.ID, Kind: api.HubCommandKind(c.Command.Kind), Title: c.Command.Title, Description: c.Command.Description,
			Effects: api.HubCommandEffects(c.Command.Effects), Args: toArgs(c.Command.Args), Prompt: c.Prompt, Enabled: c.Enabled,
			Output: toOutput(c.Command.Output),
		}
	}
	return out
}
