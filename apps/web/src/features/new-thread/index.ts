// Public surface of the new-thread feature (#769): a channel is a list of threads and New thread is a form (a dialog:
// title, first message, repo, ask my agent, or a command). The chat shows the button and the dialog in a channel; the
// workshop's specimens draw the same form and button.

export { newThreadFeature } from "./new-thread.feature";
export type {
	CommandFormViewModel,
	NewThreadFormViewModel,
	NewThreadHandlers,
} from "./types/new-thread.types";
export { NewThreadButtonView, NewThreadHeaderButtonView } from "./views/new-thread-button.view";
export { NewThreadDialogView } from "./views/new-thread-dialog.view";
export { NewThreadFormView } from "./views/new-thread-form.view";
