import { markdownLabels } from "@/core/i18n/markdown-labels";
import { translate } from "@/core/i18n/translate";
import { AskView } from "@/features/asks";
import { InboxEmptyView } from "@/features/onboarding";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { Icon } from "@/shared/ui/icon";
import { List, ListRow } from "@/shared/ui/list";
import { Markdown } from "@/shared/ui/markdown";
import { useInbox } from "../use-cases/use-inbox.use-case";

/** What needs you: asks, mentions, direct messages and replies, newest first. */
export function InboxView() {
	const { viewModel, handlers } = useInbox();
	return (
		<div className="flex max-w-3xl flex-col gap-4">
			<h1 className="font-semibold text-2xl">{translate("inbox.title")}</h1>
			{!viewModel.loaded && !viewModel.failed && (
				<p className="text-ink-muted">{translate("inbox.loading")}</p>
			)}
			{viewModel.failed && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("inbox.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{viewModel.isEmpty && <InboxEmptyView />}
			{viewModel.items.length > 0 && (
				<List aria-label={translate("inbox.title")}>
					{viewModel.items.map((item) => (
						<ListRow
							key={item.id}
							selected={item.id === viewModel.selectedId}
							onSelect={() => handlers.onSelect(item.id)}
							className="px-3 py-3"
						>
							<div className="flex flex-col gap-2">
								<header className="flex flex-wrap items-baseline gap-x-2 text-sm">
									{item.icon && <Icon name={item.icon} className="self-center text-danger" />}
									<span className="font-medium">{item.why}</span>
									{item.author !== "" && <span>{item.author}</span>}
									<span className="text-ink-muted">{item.where}</span>
									<time className="text-ink-muted text-xs">{item.time}</time>
								</header>
								{item.reason && <p className="text-sm">{item.reason}</p>}
								{item.body !== "" && <Markdown body={item.body} labels={markdownLabels()} />}
								{item.ask && (
									<AskView
										ask={item.ask}
										heading={item.author}
										onAnswer={(answer, confirm, note) =>
											handlers.onAnswer(item.id, item.ask?.id ?? "", answer, confirm, note)
										}
										onConfirm={handlers.onConfirmAnswer}
										onCancel={handlers.onCancelAnswer}
										onOpenNote={() => handlers.onOpenNote(item.ask?.id ?? "")}
										onChangeNote={(text) => handlers.onChangeNote(item.ask?.id ?? "", text)}
										onToggleContext={() =>
											handlers.onToggleContext(
												item.ask?.id ?? "",
												item.ask?.context?.expanded === true,
											)
										}
									/>
								)}
								<footer className="flex gap-2">
									<Button asChild variant="primary">
										<CommandLink href={item.path}>{item.openLabel}</CommandLink>
									</Button>
									<Button onClick={() => handlers.onDone(item.id)}>
										{translate("inbox.done")}
									</Button>
								</footer>
							</div>
						</ListRow>
					))}
				</List>
			)}
		</div>
	);
}
