import { describe, expect, it } from "vitest";
import { createInMemoryProofAdapter } from "../in-memory-proof.adapter";

describe("the proof stand-in", () => {
	it("keeps the test untouched until a message is sent", async () => {
		const adapter = createInMemoryProofAdapter("ready");
		expect((await adapter.getProof()).test).toMatchObject({ stage: "not_started", done: false });
		expect((await adapter.getProof()).test.stage).toBe("not_started");
	});

	it("moves a sent message one stage per read, then answers with the seconds it took, and says All set", async () => {
		let time = 1_000_000;
		const adapter = createInMemoryProofAdapter("ready", () => time);
		await adapter.sendTestMessage("Hello", "k1");
		const stages: string[] = [];
		for (let read = 0; read < 4; read += 1) {
			time += 1_500;
			stages.push((await adapter.getProof()).test.stage);
		}
		expect(stages).toEqual(["picked_up", "working", "answered", "answered"]);
		const proof = await adapter.getProof();
		expect(proof.test).toMatchObject({ done: true, answeredInSeconds: 5 });
		expect(proof.allSet).toMatchObject({
			hubVersion: "0.4.0",
			runnerName: "adam-laptop",
			harness: "pi",
		});
	});

	it("stalls in the first stage when the agent is offline, and stays there", async () => {
		const adapter = createInMemoryProofAdapter("offline");
		await adapter.sendTestMessage("Hello", "k1");
		for (let read = 0; read < 3; read += 1) {
			expect((await adapter.getProof()).test).toMatchObject({
				stage: "waiting_for_machine",
				stall: { reason: "machine_offline" },
			});
		}
	});

	it("answers without All set while the agent is not healthy", async () => {
		const adapter = createInMemoryProofAdapter("broken");
		await adapter.sendTestMessage("Hello", "k1");
		for (let read = 0; read < 3; read += 1) {
			await adapter.getProof();
		}
		expect(await adapter.getProof()).toMatchObject({ test: { done: true }, allSet: null });
	});

	it("starts a person at each scenario's point of the setup", async () => {
		const fresh = await createInMemoryProofAdapter("fresh").getProof();
		expect(fresh).toMatchObject({ machine: { done: false }, agent: { runner: null } });
		const done = await createInMemoryProofAdapter("done").getProof();
		expect(done).toMatchObject({ test: { done: true }, allSet: { harness: "pi" } });
	});
});
