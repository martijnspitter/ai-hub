import { createContext, type ReactNode, useContext } from "react";
import type { Container, Token } from "./container";

const ContainerContext = createContext<Container | null>(null);

export function ContainerProvider({
	container,
	children,
}: {
	container: Container;
	children: ReactNode;
}) {
	return <ContainerContext value={container}>{children}</ContainerContext>;
}

/** Resolves a registration from the app container. Used by use cases and repositories. */
export function useInjected<T>(token: Token<T>): T {
	const container = useContext(ContainerContext);
	if (!container) {
		throw new Error("useInjected: render inside <ContainerProvider>");
	}
	return container.resolve(token);
}
