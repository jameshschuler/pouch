import { Button } from "#/components/ui/button";
import { loginErrorMessage } from "#/lib/login";

interface ListsNotMovedProps {
	error: Error;
	pending: boolean;
	onRetry: () => void;
	onSkip: () => void;
}

export function ListsNotMoved({
	error,
	pending,
	onRetry,
	onSkip,
}: ListsNotMovedProps) {
	return (
		<div className="flex flex-col gap-4">
			<p role="alert" className="text-base text-destructive">
				{loginErrorMessage(error, "code")}
			</p>
			<div className="flex flex-wrap justify-end gap-2">
				<Button variant="ghost" onClick={onSkip}>
					Skip
				</Button>
				<Button disabled={pending} onClick={onRetry}>
					{pending ? "Moving lists…" : "Try again"}
				</Button>
			</div>
		</div>
	);
}
