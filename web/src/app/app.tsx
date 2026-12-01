import { RouterProvider } from "@tanstack/react-router";
import { Provider } from "react-redux";
import type { Container } from "@/core/di/container";
import { ContainerProvider } from "@/core/di/use-injected";
import type { AppRouter } from "./router";
import type { AppStore } from "./store";

export function App({
	store,
	container,
	router,
}: {
	store: AppStore;
	container: Container;
	router: AppRouter;
}) {
	return (
		<Provider store={store}>
			<ContainerProvider container={container}>
				<RouterProvider router={router} />
			</ContainerProvider>
		</Provider>
	);
}
