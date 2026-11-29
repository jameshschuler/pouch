import { createFileRoute } from "@tanstack/react-router";
import { SessionStatus } from "#/components/session/SessionStatus";

export const Route = createFileRoute("/")({ component: Home });

function Home() {
	return (
		<main className="mx-auto flex max-w-2xl flex-col gap-3 p-6">
			<h1 className="text-xl font-medium">Pouch</h1>
			<SessionStatus />
		</main>
	);
}
