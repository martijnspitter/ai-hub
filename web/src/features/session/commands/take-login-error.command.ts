import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { noticeRaised } from "@/core/store/notices.slice";
import type { ILoginAdapter } from "../adapters/login.adapter";

/**
 * Local command: shows why the last Google sign-in failed, if the hub sent the browser back with a problem code, as a
 * notice (translated like any problem code). Resolves to the code, or null.
 */
export const TakeLoginErrorCommand = defineCommand<void, string | null>(
	"take_login_error",
	"local",
);

export function createTakeLoginErrorHandler(
	adapter: ILoginAdapter,
): CommandHandler<ReturnType<typeof TakeLoginErrorCommand>> {
	return (_command, { dispatch }) => {
		const code = adapter.takeLoginError();
		if (code) {
			// The redirect carries only the code; known codes have translated copy, the title is the fallback.
			dispatch(noticeRaised({ code, title: code }));
		}
		return code;
	};
}
