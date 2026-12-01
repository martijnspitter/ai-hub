import { useSelector } from "react-redux";
import { type Notice, selectNotices } from "@/core/store/notices.slice";

export function useNoticesRepository(): readonly Notice[] {
	return useSelector(selectNotices);
}
