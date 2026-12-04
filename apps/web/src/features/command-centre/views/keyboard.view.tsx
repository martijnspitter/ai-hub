import { KeySequenceListener } from "@/shared/ui/key-sequence-listener";
import { useKeyboard } from "../use-cases/use-keyboard.use-case";

/** Listens for the keybindings of every registered action while the app is on screen. Renders nothing. */
export function KeyboardView() {
	const { handlers } = useKeyboard();
	return <KeySequenceListener onSequence={handlers.onSequence} />;
}
