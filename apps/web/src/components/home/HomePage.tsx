import { LandingPage } from "#/components/landing/LandingPage";
import { YourLists } from "#/components/lists/YourLists";
import { useAuthUser } from "#/hooks/useAuthUser";

export function HomePage() {
	const user = useAuthUser();

	if (user) {
		return <YourLists />;
	}
	return <LandingPage />;
}
