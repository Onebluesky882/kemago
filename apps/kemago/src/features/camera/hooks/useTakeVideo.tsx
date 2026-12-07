import { CameraView } from "expo-camera";
import { useRef, useState } from "react";

const MAX_DURATION = 60;

export const useTakeVideo = () => {
	const cameraRef = useRef<CameraView>(null);
	const timerRef = useRef<ReturnType<typeof setInterval> | null>(null);

	const [isRecording, setIsRecording] = useState(false);
	const [countdown, setCountdown] = useState(MAX_DURATION);
	const [videoUri, setVideoUri] = useState<string | null>(null);

	const clearTimer = () => {
		if (timerRef.current) {
			clearInterval(timerRef.current);
			timerRef.current = null;
		}
	};

	const startRecording = async () => {
		if (!cameraRef.current || isRecording) return;

		setVideoUri(null);
		setCountdown(MAX_DURATION);
		setIsRecording(true);

		timerRef.current = setInterval(() => {
			setCountdown((prev) => {
				if (prev <= 1) {
					clearTimer();
					cameraRef.current?.stopRecording();
					return 0;
				}

				return prev - 1;
			});
		}, 1000);

		try {
			const video = await cameraRef.current.recordAsync({
				maxDuration: MAX_DURATION,
			});

			if (video) {
				setVideoUri(video.uri);
			}
		} catch (error) {
			console.error("Video Recording Error:", error);
		} finally {
			clearTimer();
			setIsRecording(false);
		}
	};

	const stopRecording = () => {
		if (!isRecording) return;

		clearTimer();
		cameraRef.current?.stopRecording();
	};

	return {
		cameraRef,
		isRecording,
		countdown,
		videoUri,
		startRecording,
		stopRecording,
	};
};