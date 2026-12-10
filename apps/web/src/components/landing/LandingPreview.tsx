import { sampleList } from "./landing-content";
import { SampleItemRow } from "./SampleItemRow";

export function LandingPreview() {
	return (
		<figure
			aria-label="An example list"
			className="flex min-w-0 flex-col gap-3 rounded-lg bg-muted/50 p-4"
		>
			<figcaption className="font-bold">{sampleList.title}</figcaption>
			<ul className="flex flex-col gap-2">
				{sampleList.toBuy.map((item) => (
					<SampleItemRow key={item.id} item={item} />
				))}
			</ul>
			<p className="text-sm font-medium text-muted-foreground">Purchased</p>
			<ul className="flex flex-col gap-2">
				{sampleList.purchased.map((item) => (
					<SampleItemRow key={item.id} item={item} />
				))}
			</ul>
		</figure>
	);
}
