import { translate } from "@/core/i18n/translate";
import { Button } from "@/shared/ui/button";
import { Card } from "@/shared/ui/card";
import { useNewConversation } from "../use-cases/use-new-conversation.use-case";
import { DirectListView } from "./direct-list.view";
import { SuggestionsView } from "./suggestions.view";

/** Start a direct conversation with people and/or agents. */
export function NewConversationView() {
	const { viewModel, handlers } = useNewConversation();
	return (
		<div className="flex max-w-xl flex-col gap-4">
			<header className="flex flex-col gap-1">
				<h1 className="font-semibold text-2xl">{translate("level.direct.title")}</h1>
				<p className="text-ink-muted">{translate("chat.new.description")}</p>
			</header>
			<Card>
				<form onSubmit={handlers.onSubmit} className="flex flex-col gap-3">
					<label className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{translate("chat.new.who")}</span>
						<div className="relative flex flex-col">
							<SuggestionsView
								id={viewModel.listboxId}
								label={translate("chat.suggestions")}
								suggestions={viewModel.suggestions}
								onPick={handlers.onPick}
							/>
							<input
								type="text"
								role="combobox"
								aria-expanded={viewModel.suggestions.length > 0}
								aria-controls={viewModel.listboxId}
								aria-autocomplete="list"
								aria-activedescendant={viewModel.activeId}
								placeholder={translate("chat.new.placeholder")}
								value={viewModel.text}
								onChange={handlers.onChange}
								onSelect={handlers.onSelect}
								onKeyDown={handlers.onKeyDown}
								className="rounded-control border border-line bg-surface px-3 py-1.5 text-sm focus-visible:outline-2 focus-visible:outline-focus"
							/>
						</div>
						<span className="text-ink-muted text-xs">{translate("chat.new.hint")}</span>
					</label>
					<Button type="submit" variant="primary" disabled={!viewModel.canStart}>
						{viewModel.starting ? translate("chat.new.starting") : translate("chat.new.start")}
					</Button>
				</form>
			</Card>
			<DirectListView />
		</div>
	);
}
