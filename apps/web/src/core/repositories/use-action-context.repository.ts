import { useSelector } from "react-redux";
import type { ActionContext } from "../actions/action";
import { selectActionContext } from "../store/action-context.slice";

/** What the views on screen published: the contexts that are active and the values actions need. */
export function useActionContextRepository(): ActionContext {
	return useSelector(selectActionContext);
}
