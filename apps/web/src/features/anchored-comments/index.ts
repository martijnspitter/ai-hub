// Public surface of the anchored-comments feature (#444): the box and threads the diff view draws under a line (their
// view models, handlers and views), the quote above an anchored message, and `ask_agent_about` for a search result.

export { anchoredCommentsFeature } from "./anchored-comments.feature";
export { toHunkSelection } from "./services/anchor.mapper";
export { toDiffCommentsViewModel, toVersionLinks } from "./services/comments.mapper";
export { toQuoteViewModel } from "./services/quote.mapper";
export type {
	DiffCommentHandlers,
	DiffCommentState,
	DiffCommentsViewModel,
	DiffSelection,
	QuoteViewModel,
} from "./types/anchored-comments.types";
export { initialDiffComment, noComments } from "./types/anchored-comments.types";
export { useDiffComments } from "./use-cases/use-diff-comments.use-case";
export { CommentedHunkView } from "./views/commented-hunk.view";
export { OutdatedCommentsView } from "./views/inline-comments.view";
export { QuoteView } from "./views/quote.view";
