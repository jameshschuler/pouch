import { AuthApiError, type Session } from "@supabase/supabase-js";
import { beforeEach, describe, expect, it, vi } from "vitest";

const auth = vi.hoisted(() => ({
	updateUser: vi.fn(),
	signInWithOtp: vi.fn(),
	verifyOtp: vi.fn(),
}));
const ensureSession = vi.hoisted(() => vi.fn());
const api = vi.hoisted(() => vi.fn());

vi.mock("./supabase", () => ({ supabase: { auth }, ensureSession }));
vi.mock("./api", () => ({ api }));

const {
	isEmailTaken,
	ListsNotMovedError,
	loginErrorMessage,
	moveLists,
	otpType,
	sendLoginCode,
	verifyLoginCode,
} = await import("./login");

const anonymousSession = { access_token: "anon-token" } as Session;

beforeEach(() => {
	vi.resetAllMocks();
	ensureSession.mockResolvedValue(anonymousSession);
});

function authError(code: string): AuthApiError {
	return new AuthApiError("from supabase", 422, code);
}

describe("isEmailTaken", () => {
	it.each([
		[authError("email_exists"), true],
		[authError("user_already_exists"), true],
		[authError("email_address_invalid"), false],
		[new Error("email_exists"), false],
		[null, false],
	])("reads %o as taken: %s", (error, taken) => {
		expect(isEmailTaken(error)).toBe(taken);
	});
});

describe("otpType", () => {
	it("checks a new email as an email change", () => {
		expect(otpType("new-email")).toBe("email_change");
	});

	it("checks an existing account as an email login", () => {
		expect(otpType("existing-account")).toBe("email");
	});
});

describe("loginErrorMessage", () => {
	it.each([
		[authError("otp_expired"), "code", "That code is wrong or has expired."],
		[
			authError("over_email_send_rate_limit"),
			"email",
			"Too many tries. Wait a few minutes and try again.",
		],
		[
			authError("over_request_rate_limit"),
			"code",
			"Too many tries. Wait a few minutes and try again.",
		],
		[authError("email_address_invalid"), "email", "Check the email address."],
		[
			authError("email_address_not_authorized"),
			"email",
			"Login emails aren't set up yet.",
		],
		[
			authError("unexpected_failure"),
			"email",
			"Couldn't send the code. Try again.",
		],
		[new TypeError("Failed to fetch"), "code", "Couldn't log in. Try again."],
		[
			new ListsNotMovedError("anonymous session is not valid"),
			"code",
			"Logged in, but couldn't move your lists from this device: anonymous session is not valid",
		],
	] as const)("explains %o on the %s step", (error, step, message) => {
		expect(loginErrorMessage(error, step)).toBe(message);
	});
});

describe("sendLoginCode", () => {
	it("adds a new email to the anonymous account", async () => {
		auth.updateUser.mockResolvedValue({ error: null });

		await expect(sendLoginCode("ada@example.com")).resolves.toEqual({
			email: "ada@example.com",
			path: "new-email",
		});
		expect(auth.signInWithOtp).not.toHaveBeenCalled();
	});

	it("sends a login code when the email already has an account", async () => {
		auth.updateUser.mockResolvedValue({ error: authError("email_exists") });
		auth.signInWithOtp.mockResolvedValue({ error: null });

		await expect(sendLoginCode("ada@example.com")).resolves.toEqual({
			email: "ada@example.com",
			path: "existing-account",
		});
		expect(auth.signInWithOtp).toHaveBeenCalledWith({
			email: "ada@example.com",
			options: { shouldCreateUser: false },
		});
	});

	it("throws other errors without trying the existing account", async () => {
		const error = authError("over_email_send_rate_limit");
		auth.updateUser.mockResolvedValue({ error });

		await expect(sendLoginCode("ada@example.com")).rejects.toBe(error);
		expect(auth.signInWithOtp).not.toHaveBeenCalled();
	});

	it("throws when the existing account's code can't be sent", async () => {
		const error = authError("over_email_send_rate_limit");
		auth.updateUser.mockResolvedValue({ error: authError("email_exists") });
		auth.signInWithOtp.mockResolvedValue({ error });

		await expect(sendLoginCode("ada@example.com")).rejects.toBe(error);
	});
});

describe("verifyLoginCode", () => {
	it("checks a new email's code and has no lists to move", async () => {
		auth.verifyOtp.mockResolvedValue({ error: null });

		await expect(
			verifyLoginCode(
				{ email: "ada@example.com", path: "new-email" },
				"123456",
			),
		).resolves.toBeNull();
		expect(auth.verifyOtp).toHaveBeenCalledWith({
			email: "ada@example.com",
			token: "123456",
			type: "email_change",
		});
	});

	it("returns the anonymous token read before logging into an existing account", async () => {
		auth.verifyOtp.mockResolvedValue({ error: null });

		await expect(
			verifyLoginCode(
				{ email: "ada@example.com", path: "existing-account" },
				"123456",
			),
		).resolves.toBe("anon-token");
		expect(ensureSession.mock.invocationCallOrder[0]).toBeLessThan(
			auth.verifyOtp.mock.invocationCallOrder[0],
		);
	});

	it("throws a wrong code", async () => {
		const error = authError("otp_expired");
		auth.verifyOtp.mockResolvedValue({ error });

		await expect(
			verifyLoginCode(
				{ email: "ada@example.com", path: "new-email" },
				"000000",
			),
		).rejects.toBe(error);
	});
});

describe("moveLists", () => {
	it("sends the anonymous token to the merge endpoint", async () => {
		api.mockResolvedValue(undefined);

		await moveLists("anon-token");

		expect(api).toHaveBeenCalledWith("/me/merge", {
			method: "POST",
			body: JSON.stringify({ anonymousToken: "anon-token" }),
		});
	});

	it("explains that the lists weren't moved", async () => {
		api.mockRejectedValue(new Error("anonymous session is not valid"));

		await expect(moveLists("anon-token")).rejects.toThrow(
			"Logged in, but couldn't move your lists from this device: anonymous session is not valid",
		);
	});
});
