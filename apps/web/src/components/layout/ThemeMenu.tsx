import { MonitorIcon, MoonIcon, SunIcon } from "lucide-react";
import { Button } from "#/components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuRadioGroup,
	DropdownMenuRadioItem,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { useTheme } from "#/hooks/useTheme";
import { readTheme } from "#/lib/theme";

const icons = { light: SunIcon, dark: MoonIcon, system: MonitorIcon };

export function ThemeMenu() {
	const { theme, chooseTheme } = useTheme();
	const Icon = icons[theme ?? "system"];

	return (
		<DropdownMenu>
			<DropdownMenuTrigger
				render={<Button variant="ghost" size="icon-sm" aria-label="Theme" />}
			>
				<Icon />
			</DropdownMenuTrigger>
			<DropdownMenuContent align="end" className="w-36">
				<DropdownMenuRadioGroup
					value={theme ?? "system"}
					onValueChange={(value: string) => chooseTheme(readTheme(value))}
				>
					<DropdownMenuRadioItem value="light">Light</DropdownMenuRadioItem>
					<DropdownMenuRadioItem value="dark">Dark</DropdownMenuRadioItem>
					<DropdownMenuRadioItem value="system">System</DropdownMenuRadioItem>
				</DropdownMenuRadioGroup>
			</DropdownMenuContent>
		</DropdownMenu>
	);
}
