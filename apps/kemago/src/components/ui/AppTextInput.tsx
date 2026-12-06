import { TextInput, type TextInputProps } from "react-native";

type FontWeight = "light" | "thin" | "text" | "medium" | "semibold" | "bold";

type AppTextInputProps = TextInputProps & {
	weight?: FontWeight;
};

const fontFamilies: Record<FontWeight, string> = {
	light: "SukhumvitLight",
	bold: "SukhumvitBold",
	medium: "SukhumvitMedium",
	semibold: "SukhumvitSemiBold",
	text: "SukhumvitText",
	thin: "SukhumvitThin",
};

export function AppTextInput({ weight = "text", style, ...props }: AppTextInputProps) {
	return (
		<TextInput
			{...props}
			style={[
				{
					fontFamily: fontFamilies[weight],
					includeFontPadding: false,
				},
				style,
			]}
		/>
	);
}
