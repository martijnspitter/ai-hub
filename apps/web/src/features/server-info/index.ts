// Public surface of the server-info feature. Other features and the app shell import only from here.
export { registerServerInfoFeature } from "./server-info.feature";
export { type ServerInfoRootState, serverInfoReducer } from "./store/server-info.slice";
export { ServerInfoView } from "./views/server-info.view";
export { VersionNoticeView } from "./views/version-notice.view";
