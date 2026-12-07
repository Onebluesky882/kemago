import { useState } from "react";
import { View, Pressable ,Image } from "react-native";
import { CameraView, useCameraPermissions } from "expo-camera";
import { Ionicons } from "@expo/vector-icons";
import { AppText } from "@/components/ui/AppText";
import { useTakePicture } from "../hooks/useTakePicture";

export const CameraEngine = () => {
	const [permission, requestPermission] = useCameraPermissions();
	const [facing, setFacing] = useState<"front" | "back">("back");
	const [flash, setFlash] = useState(false);
  	const {
		cameraRef,
		photoUri,
    setPhotoUri,
		isCameraReady,
		setIsCameraReady,
		takePicture,
	} = useTakePicture();

	if (!permission) return null;

	if (!permission.granted) {
		return (
			<View className="flex-1 items-center justify-center bg-black">
				<Pressable onPress={requestPermission}>
					<Ionicons name="camera-outline" size={40} color="white" />
				</Pressable>
			</View>
		);
	}

	return (
		<View className="flex-1 bg-black">

			{/* Camera Preview */}
      {photoUri ? (
         	<Image
					source={{ uri: photoUri }}
					className="flex-1"
					resizeMode="contain"
				/>
      ) : (
				<CameraView
					ref={cameraRef}
					style={{ flex: 1 }}
					facing={facing}
					enableTorch={flash}
					onCameraReady={() => setIsCameraReady(true)}
				/>
        )}

			{/* Camera Controls */}
			<View
				className="absolute inset-0 justify-between p-6"
				pointerEvents="box-none"
			>
				{/* Top Controls */}
				<View className="mt-10 flex-row items-center gap-5   ">
					<Pressable onPress={() => setFlash(!flash)}>
						<Ionicons
							name={flash ? "flash" : "flash-off"}
							size={28}
							color="white"
						/>
					</Pressable>

					<Pressable
						onPress={() =>
							setFacing(facing === "back" ? "front" : "back")
						}
					>
						<Ionicons
							name="camera-reverse-outline"
							size={30}
							color="white"
						/>
					</Pressable>
				</View>

				{/* Bottom Controls */}
				<View className="mb-8 flex-row items-center justify-center gap-10">

					{photoUri ? (
						<>
							<Pressable onPress={() => setPhotoUri(null)}>
								<Ionicons name="refresh" size={32} color="white" />
								<AppText className="text-white">Retake</AppText>
							</Pressable>
							<Pressable>
								<Ionicons name="checkmark-circle" size={36} color="white" />
								<AppText className="text-white">Use Photo</AppText>
							</Pressable>
						</>
					) : (
						<Pressable
							onPress={takePicture}
							disabled={!isCameraReady}
							className="h-20 w-20 items-center justify-center rounded-full border-4 border-white"
						>
							<View className="h-16 w-16 rounded-full bg-white" />
						</Pressable>
					)}
				</View>
			</View>
		</View>
	);
};