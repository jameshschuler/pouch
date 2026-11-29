import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("./supabase", () => ({
	ensureSession: vi.fn().mockResolvedValue({ access_token: "token-123" }),
}));

const { api, ApiError, shouldRetry } = await import("./api");

const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
	vi.stubEnv("VITE_API_URL", "http://localhost:8080");
	vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
	vi.unstubAllEnvs();
	vi.unstubAllGlobals();
	fetchMock.mockReset();
});

describe("api", () => {
	it("sends the session token and returns the JSON body", async () => {
		fetchMock.mockResolvedValue(Response.json({ id: "abc", anonymous: true }));

		await expect(api("/me")).resolves.toEqual({ id: "abc", anonymous: true });

		const [url, init] = fetchMock.mock.calls[0];
		expect(url).toBe("http://localhost:8080/api/v1/me");
		expect(new Headers(init?.headers).get("Authorization")).toBe(
			"Bearer token-123",
		);
	});

	it("throws ApiError with the server's message", async () => {
		fetchMock.mockResolvedValue(
			Response.json({ error: "unauthorized" }, { status: 401 }),
		);

		const error = await api("/me").catch((e: unknown) => e);

		expect(error).toBeInstanceOf(ApiError);
		expect(error).toMatchObject({ status: 401, message: "unauthorized" });
	});

	it("falls back to the status text when the error body isn't JSON", async () => {
		fetchMock.mockResolvedValue(
			new Response("upstream down", { status: 502, statusText: "Bad Gateway" }),
		);

		await expect(api("/me")).rejects.toMatchObject({
			status: 502,
			message: "Bad Gateway",
		});
	});

	it("keeps headers passed as a Headers object", async () => {
		fetchMock.mockResolvedValue(Response.json({}));

		await api("/me", { headers: new Headers({ "If-Match": "v2" }) });

		const headers = new Headers(fetchMock.mock.calls[0][1]?.headers);
		expect(headers.get("If-Match")).toBe("v2");
		expect(headers.get("Content-Type")).toBe("application/json");
	});

	it("returns undefined for 204 No Content", async () => {
		fetchMock.mockResolvedValue(new Response(null, { status: 204 }));

		await expect(
			api("/lists/1", { method: "DELETE" }),
		).resolves.toBeUndefined();
	});
});

describe("shouldRetry", () => {
	it.each([
		["a client error", new ApiError(401, "unauthorized"), 0, false],
		["a server error", new ApiError(502, "could not verify session"), 0, true],
		["a network error", new TypeError("Failed to fetch"), 2, true],
		["the last allowed attempt", new TypeError("Failed to fetch"), 3, false],
	])("on %s returns %s", (_name, error, failureCount, want) => {
		expect(shouldRetry(failureCount, error)).toBe(want);
	});
});
