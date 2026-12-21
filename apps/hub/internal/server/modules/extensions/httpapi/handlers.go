// Package httpapi implements the extension and command operations of the generated API (ADR-0016, ADR-0038).
package httpapi

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/api"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

// Extensions serves the extension and command operations.
type Extensions struct {
	svc      *app.Service
	messages Messages
}

// Messages reads messages by id for the caller, as the API shows them (messaging's handlers): a command's result is a message.
type Messages func(ctx context.Context, ids []string) (map[string]api.Message, error)

// New creates the handlers.
func New(svc *app.Service, messages Messages) *Extensions {
	return &Extensions{svc: svc, messages: messages}
}

// ListExtensions implements list_extensions.
func (h *Extensions) ListExtensions(ctx context.Context, _ api.ListExtensionsRequestObject) (api.ListExtensionsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	exts, err := h.svc.Extensions(ctx, a)
	if err != nil {
		return nil, err
	}
	out := api.ListExtensions200JSONResponse{Data: make([]api.Extension, len(exts))}
	for i, e := range exts {
		out.Data[i] = toExtension(e)
	}
	return out, nil
}

// RegisterExtension implements register_extension.
func (h *Extensions) RegisterExtension(ctx context.Context, req api.RegisterExtensionRequestObject) (api.RegisterExtensionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	e, err := h.svc.Register(ctx, a, req.Params.IdempotencyKey, toManifest(*req.Body))
	if err != nil {
		return nil, err
	}
	return api.RegisterExtension201JSONResponse(toExtension(e)), nil
}

// UnlinkExtension implements unlink_extension.
func (h *Extensions) UnlinkExtension(ctx context.Context, req api.UnlinkExtensionRequestObject) (api.UnlinkExtensionResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.svc.Unlink(ctx, a, req.Params.IdempotencyKey, req.ExtensionId); err != nil {
		return nil, err
	}
	return api.UnlinkExtension204Response{}, nil
}

// ListCommands implements list_commands.
func (h *Extensions) ListCommands(ctx context.Context, _ api.ListCommandsRequestObject) (api.ListCommandsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	cmds, err := h.svc.Commands(ctx, a)
	if err != nil {
		return nil, err
	}
	out := api.ListCommands200JSONResponse{Data: make([]api.Command, len(cmds))}
	for i, c := range cmds {
		out.Data[i] = api.Command{
			ExtensionId: c.ExtensionID, ExtensionName: c.ExtensionName, Id: c.Command.ID, Source: api.CommandSource(c.Source),
			Kind: api.CommandKind(c.Command.Kind), Title: c.Command.Title, Description: c.Command.Description,
			Effects: api.CommandEffects(c.Command.Effects), Args: toArgs(c.Command.Args), Output: toOutput(c.Command.Output),
		}
		if c.Prompt != "" {
			out.Data[i].Prompt = &c.Prompt
		}
	}
	return out, nil
}

// RunCommand implements run_command.
func (h *Extensions) RunCommand(ctx context.Context, req api.RunCommandRequestObject) (api.RunCommandResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	var target app.Target
	var args map[string]string
	if b := req.Body; b != nil {
		target = app.Target{Thread: deref(b.Thread), Space: deref(b.Space), Title: deref(b.Title), Repo: deref(b.Repo)}
		if b.Args != nil {
			args = *b.Args
		}
	}
	inv, err := h.svc.Run(ctx, a, req.Params.IdempotencyKey, req.ExtensionId, req.CommandId, target, args)
	if err != nil {
		return nil, err
	}
	return api.RunCommand201JSONResponse(toInvocation(inv)), nil
}

// ListCommandInvocations implements list_command_invocations (the daemon of the caller's agent).
func (h *Extensions) ListCommandInvocations(ctx context.Context, req api.ListCommandInvocationsRequestObject) (api.ListCommandInvocationsResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	state, limit := "", 50
	if req.Params.State != nil {
		state = string(*req.Params.State)
	}
	if req.Params.Limit != nil && *req.Params.Limit > 0 {
		limit = min(*req.Params.Limit, 100)
	}
	invs, err := h.svc.Invocations(ctx, a, state, limit)
	if err != nil {
		return nil, err
	}
	out := api.ListCommandInvocations200JSONResponse{Data: make([]api.CommandInvocation, len(invs))}
	for i, inv := range invs {
		out.Data[i] = toInvocation(inv)
	}
	return out, nil
}

// StartCommandInvocation implements start_command_invocation.
func (h *Extensions) StartCommandInvocation(ctx context.Context, req api.StartCommandInvocationRequestObject) (api.StartCommandInvocationResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	inv, err := h.svc.Start(ctx, a, req.Params.IdempotencyKey, req.InvocationId)
	if err != nil {
		return nil, err
	}
	return api.StartCommandInvocation200JSONResponse(toInvocation(inv)), nil
}

// FinishCommandInvocation implements finish_command_invocation.
func (h *Extensions) FinishCommandInvocation(ctx context.Context, req api.FinishCommandInvocationRequestObject) (api.FinishCommandInvocationResponseObject, error) {
	a, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	reason := ""
	if req.Body.Reason != nil {
		reason = *req.Body.Reason
	}
	inv, err := h.svc.Finish(ctx, a, req.Params.IdempotencyKey, req.InvocationId, string(req.Body.State), reason)
	if err != nil {
		return nil, err
	}
	return api.FinishCommandInvocation200JSONResponse(toInvocation(inv)), nil
}

func toInvocation(inv app.Invocation) api.CommandInvocation {
	out := api.CommandInvocation{
		Id: inv.Row.ID, ExtensionId: inv.Row.ExtensionID, CommandId: inv.Row.CommandID, Source: api.CommandSource(inv.Row.Source),
		Kind: inv.Row.Kind, Effects: inv.Row.Effects, ThreadId: inv.Row.ThreadID, Agent: toActor(inv.Agent), Invoker: toActor(inv.Invoker),
		Args: inv.Args, State: api.CommandInvocationState(inv.Row.State), CreatedAt: inv.Row.CreatedAt, Output: toOutput(inv.Output),
		ResultMessageId: inv.Row.ResultMessageID,
	}
	if inv.Row.Reason != "" {
		out.Reason = &inv.Row.Reason
	}
	if inv.Prompt != "" {
		out.Prompt = &inv.Prompt
	}
	out.RunnerId = inv.Row.RunnerID
	if len(inv.References) > 0 {
		refs := make(map[string]api.CommandReference, len(inv.References))
		for id, r := range inv.References {
			refs[id] = toReference(r)
		}
		out.References = &refs
	}
	return out
}

func toReference(r domain.Reference) api.CommandReference {
	out := api.CommandReference{Kind: r.Kind, Repo: r.Repo, Number: r.Number, Url: r.URL, Label: r.Label, State: r.State, InThread: r.InThread}
	if r.Title != "" {
		title := r.Title
		out.Title = &title
	}
	if r.CI != nil {
		out.Ci = &api.ThreadReferenceCI{State: r.CI.State, Done: r.CI.Done, Total: r.CI.Total, Failed: r.CI.Failed}
	}
	return out
}

func toManifest(r api.RegisterExtensionRequest) extmanifest.Manifest {
	m := extmanifest.Manifest{ID: r.Id, Name: r.Name, Version: r.Version}
	if r.MinHubVersion != nil {
		m.MinHubVersion = *r.MinHubVersion
	}
	for _, c := range r.Commands {
		cmd := extmanifest.Command{ID: c.Id, Kind: string(c.Kind), Title: c.Title, Description: c.Description, Effects: string(c.Effects)}
		cmd.Args = toManifestArgs(c.Args)
		cmd.Output = fromOutput(c.Output)
		m.Commands = append(m.Commands, cmd)
	}
	return m
}

func toManifestArgs(args *[]api.CommandArg) []extmanifest.Arg {
	if args == nil {
		return nil
	}
	var out []extmanifest.Arg
	for _, a := range *args {
		arg := extmanifest.Arg{ID: a.Id, Title: a.Title, Type: string(a.Type), Required: a.Required}
		if a.Description != nil {
			arg.Description = *a.Description
		}
		if a.Default != nil {
			arg.Default = *a.Default
		}
		if a.Options != nil {
			arg.Options = *a.Options
		}
		if a.Kinds != nil {
			for _, k := range *a.Kinds {
				arg.Kinds = append(arg.Kinds, string(k))
			}
		}
		out = append(out, arg)
	}
	return out
}

func toExtension(e app.Extension) api.Extension {
	out := api.Extension{Id: e.Row.ID, Name: e.Row.Name, Version: e.Row.Version, RegisteredAt: e.Row.RegisteredAt, Commands: make([]api.CommandDeclaration, len(e.Commands))}
	if e.Row.MinHubVersion != "" {
		out.MinHubVersion = &e.Row.MinHubVersion
	}
	for i, c := range e.Commands {
		args := toArgs(c.Args)
		out.Commands[i] = api.CommandDeclaration{
			Id: c.ID, Kind: api.CommandDeclarationKind(c.Kind), Title: c.Title, Description: c.Description,
			Effects: api.CommandDeclarationEffects(c.Effects), Args: &args, Output: toOutput(c.Output),
		}
	}
	return out
}

func toArgs(args []domain.Arg) []api.CommandArg {
	out := make([]api.CommandArg, len(args))
	for i, a := range args {
		out[i] = api.CommandArg{Id: a.ID, Title: a.Title, Type: api.CommandArgType(a.Type), Required: a.Required}
		if a.Description != "" {
			out[i].Description = &a.Description
		}
		if a.Default != "" {
			out[i].Default = &a.Default
		}
		if len(a.Options) > 0 {
			out[i].Options = &a.Options
		}
		if len(a.Kinds) > 0 {
			kinds := make([]api.CommandReferenceKind, len(a.Kinds))
			for j, k := range a.Kinds {
				kinds[j] = api.CommandReferenceKind(k)
			}
			out[i].Kinds = &kinds
		}
	}
	return out
}

func toActor(p auth.Profile) api.Actor {
	a := api.Actor{Type: api.ActorType(p.Kind), Id: p.ID, Handle: p.Handle, DisplayName: p.DisplayName}
	if p.OnBehalfOf != nil {
		owner := toActor(*p.OnBehalfOf)
		a.OnBehalfOf = &owner
	}
	return a
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
