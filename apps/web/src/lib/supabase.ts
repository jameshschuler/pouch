import { createClient, type Session } from "@supabase/supabase-js";

export const supabase = createClient(
	import.meta.env.VITE_SUPABASE_URL,
	import.meta.env.VITE_SUPABASE_PUBLISHABLE_KEY,
);

let pending: Promise<Session> | null = null;

// The server shares one client across every visitor, so a session made there would belong to all of them.
export function ensureSession(): Promise<Session> {
	if (typeof window === "undefined") {
		return Promise.reject(new Error("ensureSession only runs in the browser"));
	}
	pending ??= storedOrAnonymousSession().finally(() => {
		pending = null;
	});
	return pending;
}

export async function startFresh(): Promise<void> {
	const { error } = await supabase.auth.signOut({ scope: "local" });
	if (error) {
		throw error;
	}
	await ensureSession();
}

async function storedOrAnonymousSession(): Promise<Session> {
	const { data } = await supabase.auth.getSession();
	if (data.session) {
		return data.session;
	}
	const { data: signIn, error } = await supabase.auth.signInAnonymously();
	if (error) {
		throw error;
	}
	if (!signIn.session) {
		throw new Error("Anonymous sign-in returned no session");
	}
	return signIn.session;
}
