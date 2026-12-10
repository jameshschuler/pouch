import { landingSteps } from "./landing-content";

export function LandingSteps() {
	return (
		<section aria-labelledby="how-it-works" className="flex flex-col gap-4">
			<h2 id="how-it-works" className="text-lg font-bold">
				How it works
			</h2>
			<ol className="grid gap-3 sm:grid-cols-2">
				{landingSteps.map((step, index) => (
					<li
						key={step.title}
						className="flex gap-3 rounded-lg border border-border bg-card p-4"
					>
						<span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-muted text-sm font-bold text-foreground tabular-nums">
							{index + 1}
						</span>
						<div className="flex min-w-0 flex-col gap-1">
							<h3 className="font-semibold">{step.title}</h3>
							<p className="text-muted-foreground">{step.description}</p>
						</div>
					</li>
				))}
			</ol>
		</section>
	);
}
