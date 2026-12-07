import { createAction, createSlice } from "@reduxjs/toolkit";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import type {
	NotificationPermissionState,
	PushBrowserState,
	PushConfig,
	PushState,
} from "../types/notifications.types";

/** The hub's push config and this browser's state were read. */
export const pushStateRead = createAction<PushConfig & PushBrowserState>("push/pushStateRead");

/** This browser subscribed, unsubscribed or was refused: its permission and the subscription id (null when none). */
export const pushSubscriptionChanged = createAction<{
	readonly permission: NotificationPermissionState;
	readonly subscriptionId: string | null;
}>("push/pushSubscriptionChanged");

/** This browser's subscription was dropped (turned off). */
export const pushSubscriptionRemoved = createAction("push/pushSubscriptionRemoved");

interface PushSliceState extends PushState {
	/** Whom the subscription is for: who the web acts as. */
	readonly userId: string | null;
}

const initialState: PushSliceState = {
	userId: null,
	loaded: false,
	enabled: false,
	publicKey: "",
	supported: false,
	permission: "default",
	subscriptionId: null,
};

// Not an event projection: whether push is on and whether this browser subscribed are read from the hub and the browser
// (`get_push_config`), and changed by this browser's own commands.
const pushSlice = createSlice({
	name: "push",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				state.userId = action.payload.me.acting_as.id;
			})
			.addCase(pushStateRead, (state, action) => {
				state.loaded = true;
				state.enabled = action.payload.enabled;
				state.publicKey = action.payload.publicKey;
				state.supported = action.payload.supported;
				state.permission = action.payload.permission;
				state.subscriptionId = action.payload.subscriptionId;
			})
			.addCase(pushSubscriptionChanged, (state, action) => {
				state.permission = action.payload.permission;
				state.subscriptionId = action.payload.subscriptionId;
			})
			.addCase(pushSubscriptionRemoved, (state) => {
				state.subscriptionId = null;
			})
			.addCase(signedOut, () => initialState);
	},
});

export const pushReducer = pushSlice.reducer;

export interface PushRootState {
	readonly push: ReturnType<typeof pushReducer>;
}

export const selectPush = (state: PushRootState) => state.push;
