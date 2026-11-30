import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "./http-errors";
import { publicApi } from "./public-api";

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

describe("publicApi", () => {
	it("calls the API without a session", async () => {
		fetchMock.mockResolvedValue(Response.json({ title: "Bedtime books" }));

		await expect(publicApi("/shared-lists/k3x9QaB2cD")).resolves.toEqual({
			title: "Bedtime books",
		});

		const [url, init] = fetchMock.mock.calls[0];
		expect(url).toBe("http://localhost:8080/api/v1/shared-lists/k3x9QaB2cD");
		expect(new Headers(init?.headers).has("Authorization")).toBe(false);
	});

	it("throws ApiError with the server's message", async () => {
		fetchMock.mockResolvedValue(
			Response.json({ error: "list not found" }, { status: 404 }),
		);

		const error = await publicApi("/shared-lists/nope").catch(
			(e: unknown) => e,
		);

		expect(error).toBeInstanceOf(ApiError);
		expect(error).toMatchObject({ status: 404, message: "list not found" });
	});
});
