import { LandingActions } from "./LandingActions";
import { LandingPreview } from "./LandingPreview";
import { LandingSteps } from "./LandingSteps";

export function LandingPage() {
	return (
		<div data-landing className="flex flex-col gap-12 sm:gap-16">
			<section className="grid items-center gap-8 pt-4 lg:grid-cols-2 lg:pt-12">
				<div className="flex flex-col gap-4">
					<h1 className="text-3xl font-extrabold tracking-tight text-balance sm:text-4xl">
						One link for every gift idea
					</h1>
					<p className="max-w-prose text-lg text-pretty text-muted-foreground">
						Make a wishlist for a birthday, Christmas or a baby shower, and
						share it with one link. Family sees what's already been purchased,
						so nothing gets bought twice.
					</p>
					<LandingActions />
				</div>
				<LandingPreview />
			</section>
			<LandingSteps />
			<section className="flex flex-col items-start gap-3 rounded-lg bg-muted/50 p-4 sm:flex-row sm:items-center sm:justify-between">
				<p className="font-semibold">Free, and no sign-up to start.</p>
				<LandingActions />
			</section>
		</div>
	);
}
