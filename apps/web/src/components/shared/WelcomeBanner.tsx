const steps = [
	{
		title: "Make a list",
		description: "Search for books, or paste a link to anything else.",
	},
	{
		title: "Share one link",
		description: "Family open it without an account.",
	},
	{
		title: "No doubles",
		description: "Givers mark what they've bought.",
	},
];

export function WelcomeBanner({ children }: { children?: React.ReactNode }) {
	return (
		<section className="flex flex-col gap-4 rounded-lg bg-accent p-4 sm:p-6">
			<div className="flex flex-col gap-1">
				<h2 className="text-xl font-bold">Welcome to Pouch</h2>
				<p className="text-muted-foreground">
					Wishlists for birthdays, holidays and baby showers.
				</p>
			</div>
			<ol className="grid gap-3 sm:grid-cols-3">
				{steps.map((step, index) => (
					<li key={step.title} className="flex gap-3 rounded-lg bg-card p-4">
						<span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary text-sm font-bold text-primary-foreground tabular-nums">
							{index + 1}
						</span>
						<div className="flex min-w-0 flex-col gap-0.5">
							<span className="font-semibold">{step.title}</span>
							<span className="text-muted-foreground">{step.description}</span>
						</div>
					</li>
				))}
			</ol>
			{children}
		</section>
	);
}
