import { Navigate, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useAuthUser } from "#/hooks/useAuthUser";
import type { SentCode } from "#/lib/login";
import { LoginCodeForm } from "./LoginCodeForm";
import { LoginEmailForm } from "./LoginEmailForm";

export function LoginPage() {
	const user = useAuthUser();
	const navigate = useNavigate();
	const [sent, setSent] = useState<SentCode | null>(null);
	const [sends, setSends] = useState(0);

	if (!sent && user && !user.is_anonymous) {
		return <Navigate to="/" />;
	}

	function handleSent(next: SentCode) {
		setSent(next);
		setSends((count) => count + 1);
	}

	return (
		<section className="mx-auto flex w-full max-w-sm flex-col gap-6 rounded-lg border border-border bg-card p-4 sm:mt-8 sm:p-6">
			<div className="flex flex-col gap-1">
				<h1 className="text-xl font-bold">Welcome to Pouch</h1>
				<p className="text-muted-foreground">
					Log in to get your lists on any device.
				</p>
			</div>
			{sent ? (
				<LoginCodeForm
					key={sends}
					sent={sent}
					onResent={handleSent}
					onChangeEmail={() => setSent(null)}
					onLoggedIn={() => navigate({ to: "/" })}
				/>
			) : (
				<LoginEmailForm onSent={handleSent} />
			)}
		</section>
	);
}
