import { readResponse } from "./http-errors";
import { ensureSession } from "./supabase";

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
	const session = await ensureSession();
	const headers = new Headers(init.headers);
	if (!headers.has("Content-Type")) {
		headers.set("Content-Type", "application/json");
	}
	headers.set("Authorization", `Bearer ${session.access_token}`);
	const response = await fetch(
		`${import.meta.env.VITE_API_URL}/api/v1${path}`,
		{ ...init, headers },
	);
	return readResponse<T>(response);
}
