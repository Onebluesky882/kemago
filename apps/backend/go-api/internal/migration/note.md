## schema_migrations  
# ดู Migration ทั้งหมด 
```sql 
SELECT *

FROM schema_migrations

ORDER BY version ASC;
```

# clear history migrations : 

```sql 
TRUNCATE TABLE schema_migrations;  
 

func UpdateCategories(ctx context.Context, tx *bun.Tx) error {

	// Add Column: color
	_, err := tx.ExecContext(ctx, `
		ALTER TABLE categories
		ADD COLUMN IF NOT EXISTS color VARCHAR(255)
		NOT NULL DEFAULT '#FF6B00'
	`)
	if err != nil {
		return err
	}

	// Drop Column: description
	_, err = tx.ExecContext(ctx, `
		ALTER TABLE categories
		DROP COLUMN IF EXISTS description
	`)
	if err != nil {
		return err
	}

	return nil
}



func DropCategories(ctx context.Context, tx *bun.Tx) error {
	// Drop the categories table
	_, err := tx.ExecContext(ctx, `
		DROP TABLE IF EXISTS categories
	`)
	if err != nil {
		return err
	}

	return nil
}
