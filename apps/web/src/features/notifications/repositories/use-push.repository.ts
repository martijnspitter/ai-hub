import { shallowEqual, useSelector } from "react-redux";
import { selectPush } from "../store/push.slice";

/** The hub's push config and this browser's state, and who the subscription is for. */
export function usePushRepository() {
	return useSelector(selectPush, shallowEqual);
}
