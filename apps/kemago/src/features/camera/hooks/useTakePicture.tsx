import { CameraPictureOptions, CameraView } from "expo-camera";
import { useRef, useState } from "react";

export const useTakePicture = () => {
	const cameraRef = useRef<CameraView>(null);

	const [photoUri, setPhotoUri] = useState<string | null>(null);
	const [isCameraReady, setIsCameraReady] = useState(false);

	const takePicture = async () => {
		if (!cameraRef.current || !isCameraReady) return;

		try {
			const options: CameraPictureOptions = {
				quality: 0.9,
			};

			const data = await cameraRef.current.takePictureAsync(options);

			if (data) {
				setPhotoUri(data.uri);
			}
		} catch (error) {
			console.error("Error taking picture:", error);
		}
	};

	return {
		cameraRef,
		photoUri,
		setPhotoUri,
		isCameraReady,
		setIsCameraReady,
		takePicture,
	};
};