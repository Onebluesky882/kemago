import {
	View,
	Pressable,
	ActivityIndicator,
	KeyboardAvoidingView,
	Platform,
	Alert,
	ScrollView,
	TextInput,
} from "react-native";
import { authClient } from "@/lib/auth-client";
import { useState } from "react";
import { AppText } from "@/components/ui/AppText";
import { useRouter } from "expo-router";

export default function Signup() {
	const [name, setName] = useState("");
	const [email, setEmail] = useState("");
	const [password, setPassword] = useState("");
	const [confirmPassword, setConfirmPassword] = useState("");
	const [isLoading, setIsLoading] = useState(false);
	const router = useRouter();

	const handleSignup = async () => {
		if (!name.trim() || !email.trim() || !password || !confirmPassword) {
			Alert.alert("ข้อมูลไม่ครบ", "กรุณากรอกข้อมูลให้ครบทุกช่อง");
			return;
		}

		if (password.length < 8) {
			Alert.alert("รหัสผ่านไม่ถูกต้อง", "รหัสผ่านต้องมีอย่างน้อย 8 ตัวอักษร");
			return;
		}

		if (password !== confirmPassword) {
			Alert.alert("รหัสผ่านไม่ตรงกัน", "กรุณาตรวจสอบรหัสผ่านอีกครั้ง");
			return;
		}

		setIsLoading(true);

		try {
			const { error } = await authClient.signUp.email({
				name: name.trim(),
				email: email.trim(),
				password,
			});

			if (error) {
				Alert.alert("สมัครสมาชิกไม่สำเร็จ", error.message ?? "กรุณาตรวจสอบข้อมูลอีกครั้ง");
				return;
			}
			router.push("/(router)/profile");
			// setName("");
			// setEmail("");
			// setPassword("");
			// setConfirmPassword("");
		} catch {
			Alert.alert("เกิดข้อผิดพลาด", "ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์ได้");
		} finally {
			setIsLoading(false);
		}
	};

	return (
		<KeyboardAvoidingView
			className="flex-1 bg-white"
			behavior={Platform.OS === "ios" ? "padding" : undefined}
		>
			<ScrollView
				contentContainerClassName="flex-grow justify-center px-6 py-10"
				keyboardShouldPersistTaps="handled"
			>
				<View className="mb-10">
					<AppText className="mb-3 text-4xl font-bold text-neutral-900">Kemago</AppText>

					<AppText className="text-base text-neutral-500">สร้างบัญชีเพื่อเริ่มต้นใช้งาน</AppText>
				</View>

				<View className="mb-5">
					<AppText className="mb-2 font-semibold text-neutral-800">ชื่อที่แสดง</AppText>

					<TextInput
						style={{
							includeFontPadding: false,
							paddingVertical: 12,
							paddingHorizontal: 12,
						}}
						className="rounded-2xl border border-neutral-200 bg-neutral-50  text-base text-neutral-900"
						placeholder="ชื่อของคุณ"
						placeholderTextColor="#A3A3A3"
						value={name}
						onChangeText={setName}
						autoCapitalize="words"
						editable={!isLoading}
					/>
				</View>

				<View className="mb-5">
					<AppText className="mb-2 font-semibold text-neutral-800">Email</AppText>

					<TextInput
						style={{
							includeFontPadding: false,
							paddingVertical: 12,
							paddingHorizontal: 12,
						}}
						className="rounded-2xl border border-neutral-200 bg-neutral-50 px-4 py-4 text-base text-neutral-900"
						placeholder="you@example.com"
						placeholderTextColor="#A3A3A3"
						value={email}
						onChangeText={setEmail}
						keyboardType="email-address"
						autoCapitalize="none"
						autoComplete="email"
						autoCorrect={false}
						editable={!isLoading}
					/>
				</View>

				<View className="mb-5">
					<AppText className="mb-2 font-semibold text-neutral-800">Password</AppText>

					<TextInput
						style={{
							includeFontPadding: false,
							paddingVertical: 12,
							paddingHorizontal: 12,
						}}
						className="rounded-2xl border border-neutral-200 bg-neutral-50 px-4 py-4 text-base text-neutral-900"
						placeholder="อย่างน้อย 8 ตัวอักษร"
						placeholderTextColor="#A3A3A3"
						value={password}
						onChangeText={setPassword}
						secureTextEntry
						autoCapitalize="none"
						autoComplete="new-password"
						editable={!isLoading}
					/>
				</View>

				<View className="mb-6">
					<AppText className="mb-2 font-semibold text-neutral-800">Confirm Password</AppText>

					<TextInput
						style={{
							includeFontPadding: false,
							paddingVertical: 12,
							paddingHorizontal: 12,
						}}
						className="rounded-2xl border border-neutral-200 bg-neutral-50 px-4 py-4 text-base text-neutral-900"
						placeholder="ยืนยันรหัสผ่าน"
						placeholderTextColor="#A3A3A3"
						value={confirmPassword}
						onChangeText={setConfirmPassword}
						secureTextEntry
						autoCapitalize="none"
						autoComplete="new-password"
						editable={!isLoading}
						onSubmitEditing={handleSignup}
						returnKeyType="go"
					/>
				</View>

				<Pressable
					className={`items-center rounded-2xl bg-yellow-400 py-4 ${
						isLoading ? "opacity-60" : "active:opacity-80"
					}`}
					onPress={handleSignup}
					disabled={isLoading}
				>
					{isLoading ? (
						<ActivityIndicator color="#171717" />
					) : (
						<AppText className="text-base font-bold text-neutral-900">สมัครสมาชิก</AppText>
					)}
				</Pressable>
			</ScrollView>

			{isLoading && (
				<View className="absolute inset-0 z-50 items-center justify-center bg-black/20">
					<ActivityIndicator size="large" color="#F97316" />
				</View>
			)}
		</KeyboardAvoidingView>
	);
}
