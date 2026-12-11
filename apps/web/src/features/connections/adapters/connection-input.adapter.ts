// What the Connect dialog needs from the device: reading the `.pem` file, a random secret. Only this
// adapter touches the File API and `crypto` (ADR-0018); what it returns goes into the draft and nowhere else.
import { createToken } from "@/core/di/container";

export interface IConnectionInputAdapter {
	/** The text of a file the admin picked (the GitHub App's private key). */
	readTextFile(file: Blob): Promise<string>;
	/** A random secret for a webhook (`crypto.getRandomValues`), URL-safe, 43 characters. */
	generateSecret(): string;
}

export const ConnectionInputAdapterToken =
	createToken<IConnectionInputAdapter>("ConnectionInputAdapter");

const SECRET_BYTES = 32;

/** `bytes` as base64url without padding. */
export function base64Url(bytes: Uint8Array): string {
	let binary = "";
	for (const byte of bytes) {
		binary += String.fromCharCode(byte);
	}
	return btoa(binary).replaceAll("+", "-").replaceAll("/", "_").replaceAll("=", "");
}

export function createConnectionInputAdapter(
	random: (bytes: Uint8Array<ArrayBuffer>) => Uint8Array = (bytes) => crypto.getRandomValues(bytes),
): IConnectionInputAdapter {
	return {
		readTextFile: (file) => file.text(),
		generateSecret: () => base64Url(random(new Uint8Array(SECRET_BYTES))),
	};
}
