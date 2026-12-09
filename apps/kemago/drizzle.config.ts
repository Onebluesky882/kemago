import { defineConfig } from "drizzle-kit";

export default defineConfig({
	schema: "./src/local-db/db/schema.ts",
	out: "./src/local-db/db/drizzle-sql",
	dialect: "sqlite",
	driver: "expo",
});
