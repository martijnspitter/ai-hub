import { defineReadCommand } from "@/core/commands/read-command";
import type { IAsksAdapter } from "../adapters/asks.adapter";
import { askRead } from "../store/ask-reads.slice";

/** operationId `get_ask`: reads one ask by id for the context an ask card shows (#621); it keeps nothing live. */
export const GetAskCommand = defineReadCommand({
	type: "get_ask",
	read: (a: IAsksAdapter, payload: { readonly askId: string }) => a.getAskDetails(payload.askId),
	store: (details, payload) => askRead({ askId: payload.askId, details }),
});
