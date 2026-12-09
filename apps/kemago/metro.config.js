const { getDefaultConfig } = require("expo/metro-config");
const { withUniwindConfig } = require("uniwind/metro"); // make sure this import exists
const path = require("node:path");
/** @type {import('expo/metro-config').MetroConfig} */
const config = getDefaultConfig(__dirname);

config.transformer.babelTransformerPath = require.resolve("react-native-svg-transformer/expo");

config.resolver.assetExts = config.resolver.assetExts.filter(
	(ext) => !["svg", "sql"].includes(ext),
);

config.resolver.sourceExts = [
	...config.resolver.sourceExts.filter((ext) => ext !== "sql"),
	"sql",
	"lottie",
];

// Support .lottie assets
config.resolver.assetExts = [...config.resolver.assetExts, "lottie"];

// Add custom aliases
config.resolver.extraNodeModules = {
	...config.resolver.extraNodeModules,
	"@assets": path.resolve(__dirname, "assets"),
};

// Apply uniwind modifications before exporting
const uniwindConfig = withUniwindConfig(config, {
	// relative path to your global.css file
	cssEntryFile: "./src/global.css",
	// optional: path to typings
	dtsFile: "./src/uniwind-types.d.ts",
});

module.exports = uniwindConfig;
