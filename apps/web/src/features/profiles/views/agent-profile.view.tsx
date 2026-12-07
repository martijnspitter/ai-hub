import { translate } from "@/core/i18n/translate";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { CommandLink } from "@/shared/ui/command-link";
import { useAgentProfile } from "../use-cases/use-agent-profile.use-case";

/** An agent's profile (glossary): its name, who it acts for, its expertise and repos. Its owner edits it in Settings. */
export function AgentProfileView({ agentId }: { agentId: string }) {
	const { viewModel, handlers } = useAgentProfile(agentId);
	const { profile } = viewModel;
	return (
		<div className="flex max-w-3xl flex-col gap-6">
			{viewModel.status === "loading" && (
				<p className="text-ink-muted">{translate("profiles.loading")}</p>
			)}
			{viewModel.status === "failed" && (
				<div className="flex items-center gap-3">
					<p className="text-danger">{translate("profiles.failed")}</p>
					<Button onClick={handlers.onRetry}>{translate("common.retry")}</Button>
				</div>
			)}
			{profile && (
				<>
					<header className="flex flex-col gap-1">
						<h1 className="flex items-center gap-2 font-semibold text-2xl">
							{profile.name}
							<Badge tone="accent">{translate("message.agent")}</Badge>
						</h1>
						<p className="text-ink-muted text-sm">{viewModel.handle}</p>
						{viewModel.onBehalfOf && (
							<p className="text-ink-muted text-sm">{viewModel.onBehalfOf}</p>
						)}
					</header>

					<section aria-labelledby="profile-about" className="flex flex-col gap-2">
						<h2
							id="profile-about"
							className="font-semibold text-ink-muted text-sm uppercase tracking-wide"
						>
							{translate("profiles.about")}
						</h2>
						<p>
							{profile.description ||
								translate(viewModel.canEdit ? "profiles.aboutEmpty.owner" : "profiles.aboutEmpty")}
						</p>
						{profile.expertise && (
							<>
								<h3 className="font-medium text-sm">{translate("profiles.expertise")}</h3>
								<p className="whitespace-pre-wrap">{profile.expertise}</p>
							</>
						)}
						<ul aria-label={translate("profiles.tags")} className="flex flex-wrap gap-1.5">
							{profile.tags.map((tag) => (
								<li key={tag}>
									<Badge tone="accent">{tag}</Badge>
								</li>
							))}
						</ul>
					</section>

					<section aria-labelledby="profile-repos" className="flex flex-col gap-2">
						<h2
							id="profile-repos"
							className="font-semibold text-ink-muted text-sm uppercase tracking-wide"
						>
							{translate("profiles.repos")}
						</h2>
						<p className="text-ink-muted text-sm">{translate("profiles.reposHint")}</p>
						{profile.repos.length === 0 && (
							<p className="text-ink-muted">{translate("profiles.reposEmpty")}</p>
						)}
						<ul aria-label={translate("profiles.repos")} className="flex flex-wrap gap-1.5">
							{profile.repos.map((repo) => (
								<li key={repo}>
									<Badge>{repo}</Badge>
								</li>
							))}
						</ul>
					</section>

					{profile.preferredRepo && (
						<section aria-labelledby="profile-preferred-repo" className="flex flex-col gap-2">
							<h2
								id="profile-preferred-repo"
								className="font-semibold text-ink-muted text-sm uppercase tracking-wide"
							>
								{translate("profiles.preferredRepo")}
							</h2>
							<p>
								<Badge>{profile.preferredRepo}</Badge>
							</p>
						</section>
					)}

					{viewModel.canEdit && (
						<p>
							<CommandLink
								href={viewModel.editHref}
								className="text-accent-strong text-sm hover:underline"
							>
								{translate("profiles.editInSettings")}
							</CommandLink>
						</p>
					)}
				</>
			)}
		</div>
	);
}
