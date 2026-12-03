import { Navigate, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { WelcomeBanner } from "#/components/shared/WelcomeBanner";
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
		<div className="flex flex-col gap-6">
			<WelcomeBanner />
			<section className="mx-auto flex w-full max-w-sm flex-col gap-4 rounded-lg border border-border bg-card p-4 sm:p-6">
				<h1 className="text-xl font-bold">Log in</h1>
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
		</div>
	);
}
