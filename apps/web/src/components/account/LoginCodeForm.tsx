import { useEffect, useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { useMoveLists } from "#/hooks/useMoveLists";
import { useSendLoginCode } from "#/hooks/useSendLoginCode";
import { useVerifyLoginCode } from "#/hooks/useVerifyLoginCode";
import { loginErrorMessage, resendDelayMs, type SentCode } from "#/lib/login";
import { ListsNotMoved } from "./ListsNotMoved";

interface LoginCodeFormProps {
	sent: SentCode;
	onResent: (sent: SentCode) => void;
	onChangeEmail: () => void;
	onLoggedIn: () => void;
}

export function LoginCodeForm({
	sent,
	onResent,
	onChangeEmail,
	onLoggedIn,
}: LoginCodeFormProps) {
	const [code, setCode] = useState("");
	const [canResend, setCanResend] = useState(false);
	const [notMoved, setNotMoved] = useState<{
		anonymousToken: string;
		error: Error;
	} | null>(null);
	const verifyCode = useVerifyLoginCode();
	const resend = useSendLoginCode();
	const move = useMoveLists();
	const trimmedCode = code.trim();

	useEffect(() => {
		const timer = setTimeout(() => setCanResend(true), resendDelayMs);
		return () => clearTimeout(timer);
	}, []);

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (trimmedCode === "" || verifyCode.isPending || move.isPending) {
			return;
		}
		verifyCode.mutate(
			{ sent, code: trimmedCode },
			{
				onSuccess: (anonymousToken) =>
					anonymousToken ? moveInto(anonymousToken) : onLoggedIn(),
			},
		);
	}

	function moveInto(anonymousToken: string) {
		move.mutate(anonymousToken, {
			onSuccess: onLoggedIn,
			onError: (error) => setNotMoved({ anonymousToken, error }),
		});
	}

	if (notMoved) {
		return (
			<ListsNotMoved
				error={notMoved.error}
				pending={move.isPending}
				onRetry={() => moveInto(notMoved.anonymousToken)}
				onSkip={onLoggedIn}
			/>
		);
	}

	const pending = verifyCode.isPending || move.isPending;
	const error = verifyCode.error ?? resend.error;

	return (
		<form onSubmit={handleSubmit} className="flex flex-col gap-4">
			<p className="text-base text-muted-foreground break-words">
				We sent a code to {sent.email}.
			</p>
			<div className="flex flex-col gap-2">
				<Label htmlFor="login-code">Code</Label>
				<Input
					id="login-code"
					value={code}
					onChange={(event) => setCode(event.target.value)}
					inputMode="numeric"
					autoComplete="one-time-code"
					maxLength={10}
					required
				/>
			</div>
			{error && (
				<p role="alert" className="text-base text-destructive">
					{loginErrorMessage(error, verifyCode.error ? "code" : "email")}
				</p>
			)}
			<Button
				type="submit"
				disabled={trimmedCode === "" || pending}
				className="sm:self-end"
			>
				{pending ? "Logging in…" : "Log in"}
			</Button>
			<div className="flex flex-wrap justify-between gap-2">
				<Button type="button" variant="ghost" size="sm" onClick={onChangeEmail}>
					Use a different email
				</Button>
				<Button
					type="button"
					variant="ghost"
					size="sm"
					disabled={!canResend || resend.isPending}
					onClick={() => resend.mutate(sent.email, { onSuccess: onResent })}
				>
					{resend.isPending ? "Sending…" : "Send again"}
				</Button>
			</div>
		</form>
	);
}
