import { useSelector } from "react-redux";
import {
	type SwarmsRootState,
	selectSwarmChanges,
	selectSwarmChannel,
	selectSwarmList,
	selectSwarmSettings,
	selectSwarmSettingsDraft,
} from "../store/swarms.slice";
import type {
	SwarmChannel,
	SwarmList,
	SwarmSettings,
	SwarmSettingsDraft,
} from "../types/swarms.types";

/** A swarm channel as last read; null until read. */
export function useSwarmChannelRepository(swarmId: string): SwarmChannel | null {
	return useSelector((state: SwarmsRootState) => selectSwarmChannel(state, swarmId));
}

/** How many events changed a swarm channel: when it changes, the open channel is read again. */
export function useSwarmChangesRepository(): number {
	return useSelector(selectSwarmChanges);
}

/** How your agent's swarms run, as last read; null until read. */
export function useSwarmSettingsRepository(): SwarmSettings | null {
	return useSelector(selectSwarmSettings);
}

/** What is typed into the settings form of this view scope; null before anything was typed. */
export function useSwarmSettingsDraftRepository(scope: string): SwarmSettingsDraft | null {
	return useSelector((state: SwarmsRootState) => selectSwarmSettingsDraft(state, scope));
}

/** Your agent's swarms, live and archived, as last read; null until read. */
export function useSwarmListRepository(): SwarmList | null {
	return useSelector(selectSwarmList);
}
