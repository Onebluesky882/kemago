import * as Notifications from "expo-notifications";

Notifications.setNotificationHandler({
	handleNotification: async () => ({
		shouldShowBanner: true,
		shouldShowList: true,
		shouldPlaySound: true,
		shouldSetBadge: true,
	}),
});

export async function sendNotification(title: string, body: string) {
	try {
		const { status: existingStatus } = await Notifications.getPermissionsAsync();

		let finalStatus = existingStatus;

		if (existingStatus !== "granted") {
			const { status } = await Notifications.requestPermissionsAsync();
			finalStatus = status;
			if (finalStatus !== "granted") {
				console.log("Notification permission not granted");
				return;
			}
		}

		await Notifications.scheduleNotificationAsync({
			content: {
				title,
				body,
				sound: "default",
			},
			trigger: null,
		});
	} catch (error) {
		console.error("test. Notification Error:", error);
	}
}
