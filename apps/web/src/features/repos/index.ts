// Public surface of the repos feature (#522, #604, #617): the org's repo list (Settings → Hub → Repos), the repos the hub knows, as two views of the command centre (a
// channel's repo, and the repo of the thread a composer starts), and the small views that open them: the channel
// header's repo tag, the composer's options menu and the line above the editor. The actions that open the pickers and run
// their choice live with the channel and the composer.
export { reposFeature } from "./repos.feature";
export { useOrgReposRepository } from "./repositories/use-repos.repository";
export { ReposServiceToken } from "./services/repos.service";
export type { OrgRepo } from "./types/repos.types";
export { ChannelRepoTagView } from "./views/channel-repo-tag.view";
export { ComposerRepoLineView } from "./views/composer-repo-line.view";
export { ComposerRepoMenuView } from "./views/composer-repo-menu.view";
export { ReposSettingsView } from "./views/repos-settings.view";
