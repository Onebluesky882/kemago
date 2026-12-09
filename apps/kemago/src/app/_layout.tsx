import { useFonts } from "expo-font";
import "../global.css";
import { Slot } from "expo-router";
import "@/lib/notification";
import { useDatabaseMigrations } from "@/local-db/db/migrate";
import { ActivityIndicator } from "react-native";

export default function Layout() {
	const { success, error } = useDatabaseMigrations();
	const [loaded] = useFonts({
		SukhumvitBold: require("../../assets/fonts/Sukhumvit-Bold.ttf"),
		SukhumvitLight: require("../../assets/fonts/Sukhumvit-Light.ttf"),
		SukhumvitMedium: require("../../assets/fonts/Sukhumvit-Medium.ttf"),
		SukhumvitSemiBold: require("../../assets/fonts/Sukhumvit-SemiBold.ttf"),
		SukhumvitText: require("../../assets/fonts/Sukhumvit-Text.ttf"),
		SukhumvitThin: require("../../assets/fonts/Sukhumvit-Thin.ttf"),
	});
	if (!loaded) {
		return null;
	}

	// local-db
	if (error) throw error;
	if (!success) {
		return <ActivityIndicator />;
	}

	return <Slot />;
}
