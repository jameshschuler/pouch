import { useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { useSendLoginCode } from "#/hooks/useSendLoginCode";
import { loginErrorMessage, type SentCode } from "#/lib/login";

export function LoginEmailForm({
	onSent,
}: {
	onSent: (sent: SentCode) => void;
}) {
	const [email, setEmail] = useState("");
	const sendCode = useSendLoginCode();
	const trimmedEmail = email.trim();

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (trimmedEmail === "" || sendCode.isPending) {
			return;
		}
		sendCode.mutate(trimmedEmail, { onSuccess: onSent });
	}

	return (
		<form onSubmit={handleSubmit} className="flex flex-col gap-4">
			<div className="flex flex-col gap-2">
				<Label htmlFor="login-email">Email</Label>
				<Input
					id="login-email"
					type="email"
					value={email}
					onChange={(event) => setEmail(event.target.value)}
					autoComplete="email"
					required
				/>
			</div>
			{sendCode.error && (
				<p role="alert" className="text-base text-destructive">
					{loginErrorMessage(sendCode.error, "email")}
				</p>
			)}
			<Button
				type="submit"
				disabled={trimmedEmail === "" || sendCode.isPending}
				className="sm:self-end"
			>
				{sendCode.isPending ? "Sending…" : "Send code"}
			</Button>
		</form>
	);
}
