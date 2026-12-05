// Public surface of the settings feature (#283): Settings as their own place, with their own sidebar.
export { settingsActions } from "./actions/settings.action";
export { registerSettingsFeature } from "./settings.feature";
export { type SettingsRootState, settingsReducer } from "./store/settings.slice";
export { SettingsSectionView } from "./views/settings-section.view";
export { SettingsSidebarView } from "./views/settings-sidebar.view";
