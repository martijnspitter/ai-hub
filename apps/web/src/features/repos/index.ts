// Public surface of the repos feature (#522): the repos the hub knows, as two views of the command centre (a channel's
// repo, and the repo of the thread a composer starts). The actions that open them and run their choice live with the
// channel and the composer.
export {
	channelRepoCommandView,
	composerRepoCommandView,
	registerReposFeature,
} from "./repos.feature";
export { type ReposRootState, reposReducer } from "./store/repos.slice";
