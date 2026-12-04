import { CommandCentreView } from "./command-centre.view";
import { KeyboardView } from "./keyboard.view";
import { KeyboardHelpView } from "./keyboard-help.view";

/** The keyboard system's parts of the app frame: the keys, the command centre and the keyboard help. */
export function KeyboardSystemView() {
	return (
		<>
			<KeyboardView />
			<CommandCentreView />
			<KeyboardHelpView />
		</>
	);
}
