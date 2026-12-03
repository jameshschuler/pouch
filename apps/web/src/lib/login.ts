import { type EmailOtpType, isAuthError } from "@supabase/supabase-js";
import { api } from "./api";
import { ensureSession, supabase } from "./supabase";

// A new email is added to the anonymous account; an email that already has an account signs into it.
export type LoginPath = "new-email" | "existing-account";

export interface SentCode {
	email: string;
	path: LoginPath;
}

export const resendDelayMs = 60_000;

export class ListsNotMovedError extends Error {
	constructor(reason: string) {
		super(`Logged in, but couldn't move this phone's lists: ${reason}`);
	}
}

export function isEmailTaken(error: unknown): boolean {
	return (
		isAuthError(error) &&
		(error.code === "email_exists" || error.code === "user_already_exists")
	);
}

export function otpType(path: LoginPath): EmailOtpType {
	return path === "new-email" ? "email_change" : "email";
}

export async function sendLoginCode(email: string): Promise<SentCode> {
	await ensureSession();
	const { error } = await supabase.auth.updateUser({ email });
	if (!error) {
		return { email, path: "new-email" };
	}
	if (!isEmailTaken(error)) {
		throw error;
	}
	const { error: otpError } = await supabase.auth.signInWithOtp({
		email,
		options: { shouldCreateUser: false },
	});
	if (otpError) {
		throw otpError;
	}
	return { email, path: "existing-account" };
}

// Returns the anonymous session's token when its lists need moving into the account. It's read
// right before the code is checked, which replaces the session, so it's as fresh as it can be.
export async function verifyLoginCode(
	sent: SentCode,
	code: string,
): Promise<string | null> {
	const anonymous =
		sent.path === "existing-account" ? await ensureSession() : null;
	const { error } = await supabase.auth.verifyOtp({
		email: sent.email,
		token: code,
		type: otpType(sent.path),
	});
	if (error) {
		throw error;
	}
	return anonymous?.access_token ?? null;
}

export async function moveLists(anonymousToken: string): Promise<void> {
	await api<void>("/me/merge", {
		method: "POST",
		body: JSON.stringify({ anonymousToken }),
	}).catch((error: Error) => {
		throw new ListsNotMovedError(error.message);
	});
}

export function loginErrorMessage(
	error: unknown,
	step: "email" | "code",
): string {
	if (error instanceof ListsNotMovedError) {
		return error.message;
	}
	switch (isAuthError(error) ? error.code : undefined) {
		case "otp_expired":
			return "That code is wrong or has expired.";
		case "over_email_send_rate_limit":
		case "over_request_rate_limit":
			return "Too many tries. Wait a few minutes and try again.";
		case "email_address_invalid":
		case "validation_failed":
			return "Check the email address.";
		case "email_address_not_authorized":
			return "Login emails aren't set up yet.";
	}
	return step === "email"
		? "Couldn't send the code. Try again."
		: "Couldn't log in. Try again.";
}
