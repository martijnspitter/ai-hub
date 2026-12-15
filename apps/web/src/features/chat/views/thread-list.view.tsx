import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { IconButton } from "@/shared/ui/icon-button";
import { ScrollArea } from "@/shared/ui/scroll-area";
import type { SpaceLink } from "../types/chat.types";
import type { ThreadListItemViewModel } from "../types/thread.types";
import { SpaceLinkView } from "./space-link.view";

const entry =
	"flex flex-col gap-0.5 border-line border-b px-4 py-2.5 hover:bg-hover focus-visible:outline-2 focus-visible:outline-focus focus-visible:-outline-offset-2";
const active = "bg-selected hover:bg-selected";

/**
 * The space's threads beside the open one (#159), compact: each thread's first line, who started it, its replies and
 * its unread marker, latest activity first. Shown from `lg` up.
 */
export function ThreadListView({
	title,
	onHide,
	link,
	items,
	older,
	onLoadOlder,
}: {
	title: string;
	/** Hides the list (`[`). */
	onHide: () => void;
	link: SpaceLink;
	items: readonly ThreadListItemViewModel[];
	older: "none" | "more" | "loading";
	onLoadOlder: () => void;
}) {
	return (
		<nav
			aria-label={translate("threads.list.label")}
			className="hidden w-72 shrink-0 flex-col border-line border-r bg-surface lg:flex"
		>
			<header className="flex items-center justify-between gap-2 border-line border-b py-2 pr-2 pl-4">
				<SpaceLinkView link={link} className="truncate font-semibold hover:underline">
					{title}
				</SpaceLinkView>
				<IconButton
					icon="panelLeftClose"
					label={translate("thread.list.hide")}
					hint={translate("thread.list.hide.hint")}
					expanded={true}
					onClick={onHide}
				/>
			</header>
			<ScrollArea className="flex-1">
				<ol>
					{items.map((item) => (
						<li key={item.id}>
							<SpaceLinkView
								link={link}
								threadId={item.id}
								className={entry}
								activeClassName={active}
							>
								<span className="flex items-start justify-between gap-2">
									<span
										className={
											item.unreadCount > 0
												? "line-clamp-2 font-semibold text-sm"
												: "line-clamp-2 text-sm"
										}
									>
										{item.title}
									</span>
									{item.stateLabel && <Badge>{item.stateLabel}</Badge>}
									{item.unread && (
										<Badge tone="accent" aria-label={item.unread}>
											{item.unreadCount}
										</Badge>
									)}
								</span>
								<span className="truncate text-ink-muted text-xs">{item.byline}</span>
							</SpaceLinkView>
						</li>
					))}
					{older !== "none" && (
						<li className="flex justify-center p-2">
							<Button
								variant="ghost"
								className="text-xs"
								disabled={older === "loading"}
								onClick={onLoadOlder}
							>
								{older === "loading" ? translate("chat.loadingOlder") : translate("chat.loadOlder")}
							</Button>
						</li>
					)}
				</ol>
			</ScrollArea>
		</nav>
	);
}
