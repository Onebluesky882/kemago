import { View, Pressable, Modal, Linking, Alert } from "react-native";
import { useCameraPermissions } from "expo-camera";
import { AppText } from "@/components/ui/AppText";
import { Ionicons } from "@expo/vector-icons";
import { useEffect, useState } from "react";
import { CameraEngine } from "./CameraEngine";

const CameraPreview = () => {
	const [cameraVisible, setCameraVisible] = useState(false);

	const [cameraPermission, requestCameraPermission] =
		useCameraPermissions();

	useEffect(() => {
		if (
			cameraPermission &&
			!cameraPermission.granted &&
			!cameraPermission.canAskAgain
		) {
			Alert.alert(
				"Camera Permission Required",
				"Camera access is disabled. Please enable camera permission in your iPhone Settings.",
				[
					{
						text: "Cancel",
						style: "cancel",
					},
					{
						text: "Open Settings",
						onPress: () => Linking.openSettings(),
					},
				],
			);
		}
	}, [cameraPermission]);

	if (!cameraPermission) {
		return null;
	}

	if (!cameraPermission.granted) {
		return (
			<View>
				<AppText>No access to camera</AppText>

				<Pressable
					onPress={() => {
						if (cameraPermission.canAskAgain) {
							requestCameraPermission();
						} else {
							Linking.openSettings();
						}
					}}
				>
					<AppText>
						{cameraPermission.canAskAgain
							? "Allow Camera Access"
							: "Open iPhone Settings"}
					</AppText>
				</Pressable>
			</View>
		);
	}

	return (
		<View>
			<Pressable
				onPress={() => setCameraVisible(true)}
				className="flex-row items-center gap-2 rounded-lg bg-orange-100 p-3"
			>
				<Ionicons name="camera-outline" size={28} color="black" />
				<AppText>Upload Story</AppText>
			</Pressable>

			<Modal
				visible={cameraVisible}
				animationType="slide"
				presentationStyle="fullScreen"
				onRequestClose={() => setCameraVisible(false)}
			>
				<View className="flex-1 bg-black">
					<Pressable
						onPress={() => setCameraVisible(false)}
						className="absolute right-5 top-16 z-50"
					>
						<Ionicons name="close" size={32} color="white" />
					</Pressable>

					<CameraEngine />
				</View>
			</Modal>
		</View>
	);
};

export default CameraPreview;