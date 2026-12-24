import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { Avatar } from "@/shared/ui/avatar";
import { Badge } from "@/shared/ui/badge";
import { CommandLink } from "@/shared/ui/command-link";
import type { AuthorViewModel } from "../types/author.types";

/**
 * Who wrote a message (#160): avatar (round person, agent hexagon, hub square), name, a person's handle and an agent's
 * `Agent` badge. Shape and words carry the distinction; the unit colour (from the message's `data-unit`) only adds to it.
 */
export function AuthorView({ author }: { author: AuthorViewModel }) {
	return (
		<>
			<Avatar shape={author.shape} initials={author.initials} />
			<span
				className={author.voice === "person" ? "font-medium" : "font-medium text-ink-muted"}
				title={author.handle}
			>
				{author.agentId ? (
					<CommandLink href={paths.agentProfile(author.agentId)} className="hover:underline">
						{author.name}
					</CommandLink>
				) : (
					author.name
				)}
			</span>
			{author.kind === "person" && <span className="text-ink-muted">{author.handle}</span>}
			{author.isAgent && <Badge tone="accent">{translate("message.agent")}</Badge>}
		</>
	);
}
