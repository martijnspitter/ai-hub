// Public surface of the command-centre feature: the keyboard system's overlays (the command centre on ⌘K and the
// keyboard help on ?) and the key listener that runs the registry's actions. The app shell renders `KeyboardSystemView`.
export { commandCentreActions } from "./actions/command-centre.action";
export { registerCommandCentreFeature } from "./command-centre.feature";
export {
	type CommandCentreRootState,
	commandCentreReducer,
} from "./store/command-centre.slice";
export { CommandViewLinkView } from "./views/command-view-link.view";
export { KeyboardSystemView } from "./views/keyboard-system.view";
