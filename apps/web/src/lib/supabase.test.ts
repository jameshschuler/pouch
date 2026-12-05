import type { Session } from "@supabase/supabase-js";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const auth = vi.hoisted(() => ({
	getSession: vi.fn(),
	signInAnonymously: vi.fn(),
	signOut: vi.fn(),
}));

vi.mock("@supabase/supabase-js", () => ({
	createClient: () => ({ auth }),
}));

const { ensureSession, startFresh } = await import("./supabase");

const session = { access_token: "token-123" } as Session;

beforeEach(() => {
	vi.resetAllMocks();
	vi.stubGlobal("window", {});
	auth.getSession.mockResolvedValue({ data: { session: null } });
});

afterEach(() => {
	vi.unstubAllGlobals();
});

describe("ensureSession", () => {
	it("returns the stored session without signing in", async () => {
		auth.getSession.mockResolvedValue({ data: { session } });

		await expect(ensureSession()).resolves.toBe(session);
		expect(auth.signInAnonymously).not.toHaveBeenCalled();
	});

	it("signs in anonymously when there is no session", async () => {
		auth.signInAnonymously.mockResolvedValue({
			data: { session },
			error: null,
		});

		await expect(ensureSession()).resolves.toBe(session);
	});

	it("signs in only once for concurrent callers", async () => {
		auth.signInAnonymously.mockResolvedValue({
			data: { session },
			error: null,
		});

		const results = await Promise.all([ensureSession(), ensureSession()]);

		expect(results).toEqual([session, session]);
		expect(auth.getSession).toHaveBeenCalledTimes(1);
		expect(auth.signInAnonymously).toHaveBeenCalledTimes(1);
	});

	it("refuses to run on the server", async () => {
		vi.unstubAllGlobals();

		await expect(ensureSession()).rejects.toThrow(
			"ensureSession only runs in the browser",
		);
		expect(auth.getSession).not.toHaveBeenCalled();
	});

	it("throws when anonymous sign-in fails", async () => {
		const error = new Error("Anonymous sign-ins are disabled");
		auth.signInAnonymously.mockResolvedValue({
			data: { session: null },
			error,
		});

		await expect(ensureSession()).rejects.toBe(error);
	});

	it("tries again after a failed sign-in", async () => {
		auth.signInAnonymously
			.mockResolvedValueOnce({
				data: { session: null },
				error: new Error("offline"),
			})
			.mockResolvedValueOnce({ data: { session }, error: null });

		await expect(ensureSession()).rejects.toThrow("offline");
		await expect(ensureSession()).resolves.toBe(session);
	});

	it("throws when sign-in returns no session", async () => {
		auth.signInAnonymously.mockResolvedValue({
			data: { session: null },
			error: null,
		});

		await expect(ensureSession()).rejects.toThrow(
			"Anonymous sign-in returned no session",
		);
	});
});

describe("startFresh", () => {
	it("signs out this browser and starts an anonymous session", async () => {
		auth.signOut.mockResolvedValue({ error: null });
		auth.signInAnonymously.mockResolvedValue({
			data: { session },
			error: null,
		});

		await startFresh();

		expect(auth.signOut).toHaveBeenCalledWith({ scope: "local" });
		expect(auth.signInAnonymously).toHaveBeenCalledTimes(1);
	});

	it("stops when signing out fails", async () => {
		auth.signOut.mockResolvedValue({ error: new Error("network down") });

		await expect(startFresh()).rejects.toThrow("network down");
		expect(auth.signInAnonymously).not.toHaveBeenCalled();
	});
});
