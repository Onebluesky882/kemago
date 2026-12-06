import { router } from "expo-router";
import { Modal, Pressable, View, StyleSheet } from "react-native";
import type LottieView from "lottie-react-native";
import { useRef } from "react";
import { AppText } from "@/components/ui/AppText";
type AuthRequiredModalProps = {
	visible: boolean;
	onClose: () => void;
};

const AuthRequiredModal = ({ visible, onClose }: AuthRequiredModalProps) => {
	const handleLogin = () => {
		onClose();
		router.push("/(auth)/login");
	};

	const handleCancel = () => {
		onClose();
		router.push("/");
	};
	const animationRef = useRef<LottieView>(null);
	return (
		<Modal
			visible={visible}
			transparent
			animationType="fade"
			statusBarTranslucent
			onRequestClose={onClose}
		>
			<View className="flex-1 items-center justify-center bg-black/50 px-6">
				<View className="w-full max-w-sm rounded-3xl bg-white p-6 ">
					{/* Icon */}

					{/* Description */}
					<AppText className="mb-6 text-[14px] apptext-center apptext-sm leading-6 apptext-neutral-500 dark:apptext-neutral-400">
						กรุณาเข้าสู่ระบบหรือสมัครสมาชิก เพื่อใช้งานฟีเจอร์นี้
					</AppText>

					{/* Login Button */}
					<Pressable
						onPress={handleLogin}
						className="mb-3 items-center rounded-xl bg-orange-500 py-4 active:opacity-80"
					>
						<AppText weight="semibold" className=" text-background text-[18px]">
							เข้าสู่ระบบ
						</AppText>
					</Pressable>

					{/* Cancel Button */}
					<Pressable
						onPress={handleCancel}
						className="items-center rounded-xl bg-neutral-100 py-4 dark:bg-neutral-800"
					>
						<AppText className="text-foreground">ยังไม่สนใจ</AppText>
					</Pressable>
				</View>
			</View>
		</Modal>
	);
};

export default AuthRequiredModal;
const styles = StyleSheet.create({
	container: {
		flex: 1,
		alignItems: "center",
		justifyContent: "center",
	},
	lottie: {
		width: 200,
		height: 200,
	},
});
