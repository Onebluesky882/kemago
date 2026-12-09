import { useMigrations } from "drizzle-orm/expo-sqlite/migrator";

import migrations from "./drizzle-sql/migrations";

import { db } from "./index";

export function useDatabaseMigrations() {
	return useMigrations(db, migrations);
}
